package p132

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p131"
	"math"
	"unsafe"
)

func Fn70(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, b, h, r, y, ab, z, A, ac, d, c, B, C, D, E, F int32
	var G, H, n, s, I, o, J, ad, ae, K, i, j, L, af, k, N int32
	var e, t, ag, ah, u, O, P, Q, R, p, ai, v, S, aj, l, T int32
	var f, w, ak, al, x, U, V, W, X, q, am, an, g int32
	var Y, Z int64
	aa = m.G0
	b = aa - 16
	m.G0 = b
	if 36 < uint32(l2) {
		goto e
	}
	if l2 == 1 {
		goto e
	}
	h = l0
m:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = r + -9
	if 23 < uint32(y) {
		goto f
	}
	if int32(1)<<(uint(y)%32)&8388639 == 0 {
		goto f
	}
	h = h + 1
	goto m
a:
	m.G0 = b + 16
	return g
f:
	switch r + -43 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	d = h
	c = r
	B = 0
p:
	if c&255 != 48 {
		goto q
	}
	C = 16
	if l2|C != C {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((D+-65)&255) < 26 {
		goto r
	}
	E = 0
s:
	if (E|D)&255 != 120 {
		goto t
	}
	F = d + 2
	G = 16
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32((H+-48)&255) < 10 {
		i = F
		j = G
		goto b
	}
	if uint32((H&-33+-65)&255) < 6 {
		i = F
		j = G
		goto b
	}
t:
	if l2 != 0 {
		goto g
	}
	K = 8
u:
	i = d
	j = K
b:
	if B == 0 {
		goto v
	}
	L = b + 8
	af = m.G0
	k = af - 16
	m.G0 = k
	N = j & 63
	e = i
	t = 0
w:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Fn68(m, k+12, ag, N)
	a = m.M
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	if ah != 0 {
		goto x
	}
	Y = base.I64_extend_i32_s(t) * base.I64_extend_i32_u(N)
	u = base.I32_wrap_i64(Y)
	if base.I32_wrap_i64(int64(uint64(Y)>>32)) == u>>31 {
		goto y
	}
	if l1 == 0 {
		goto h
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + O
	p = O
c:
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(p)
	m.G0 = k + 16
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if ai != 0 {
		goto z
	}
A:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = an
	goto a
e:
	if l1 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
B:
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	g = ab
	goto a
i:
	A = h + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	d = A
	c = ac
	B = z
	goto p
n:
	z = 0
	goto i
o:
	z = 1
	goto i
v:
	S = b + 8
	aj = m.G0
	l = aj - 16
	m.G0 = l
	T = j & 63
	f = i
	w = 0
C:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Fn68(m, l+12, ak, T)
	a = m.M
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l)+12)))
	if al != 0 {
		goto D
	}
	Z = base.I64_extend_i32_s(w) * base.I64_extend_i32_u(T)
	x = base.I32_wrap_i64(Z)
	if base.I32_wrap_i64(int64(uint64(Z)>>32)) == x>>31 {
		goto E
	}
	if l1 == 0 {
		goto j
	}
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + U
	q = U
d:
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(q)
	m.G0 = l + 16
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if am == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
	g = 2147483647
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
	g = -2147483648
	goto a
F:
	v = 0
	if l1 == v {
		g = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	g = v
	goto a
q:
	n = b + 4
	if l2 != 0 {
		goto G
	}
	s = 10
H:
	I = c + -48
	if uint32(I&255) <= 9 {
		o = I
		goto k
	}
	if uint32((c+-65)&255) < 26 {
		goto I
	}
	if 26 <= uint32((c+-97)&255) {
		goto J
	}
	o = c + -87
k:
	J = 255
	if uint32(o&J) < uint32(s&J) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
l:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if ae != 0 {
		goto F
	}
	K = s
	goto u
g:
	i = d
	j = l2
	goto b
r:
	E = 32
	goto s
G:
	s = l2
	goto H
I:
	o = c + -55
	goto k
J:
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	goto l
K:
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(o)
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ad)
	goto l
h:
	p = 1
	goto c
L:
	if l1 == 0 {
		goto h
	}
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + R
	p = R
	goto c
x:
	if l1 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
M:
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	p = 0
	goto c
y:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	Q = u - P
	if base.B2i32(0 < P)^base.B2i32(Q < u) != 0 {
		goto L
	}
	e = e + 1
	t = Q
	goto w
j:
	q = 1
	goto d
N:
	if l1 == 0 {
		goto j
	}
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + X
	q = X
	goto d
D:
	if l1 == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
O:
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	q = 0
	goto d
E:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	W = x + V
	if base.B2i32(V < 0)^base.B2i32(W < x) != 0 {
		goto N
	}
	f = f + 1
	w = W
	goto C
}
func Fn194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, b, j, k, d, l, n, g, h, c, o, e, f, u, v int32
	var p, q, i, w, x, y, z, A int32
	var B, C, r, D int64
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if k != -1 {
		d = k
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l1
	d = l1
e:
	if d < 1 {
		q = l2
		goto f
	}
	l = 3
	n = l2
	g = l1<<(uint(l)%32) - d<<(uint(l)%32)
	h = d + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151995
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o + -1
	B = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B + 1
	C = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151996
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151997
	if e < 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if u <= e {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f+12+e))))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h + -2
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C | base.I64_extend_i32_s(v<<(uint(g&24)%32))
	p = h + -1
	if 2 <= p {
		n = l3
		g = g + 8
		h = p
		goto g
	}
	q = l3
f:
	switch l1 + -2 {
	case 0:
		r = 65535
		goto d
	default:
	case 2:
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	m.G0 = b + 32
	return q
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
	D = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D & r
	goto j
i:
	r = 4294967295
	goto d
c:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151998
	i = Fn22911(m, 82496872)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151999
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn198(m, i, l0, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152000
	Fn22925(m, i)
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
func Fn256(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, b, j, k, l, x, y, n, z, A, B, C, D, c, d int32
	var e, E, g, f, o, F, h, G, H, I, J, K, L, p, N, i int32
	var q, r, s, O, t, u, P, Q int32
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k != 0 {
		t = j
		u = k
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 173908
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Fn25510(m, 82571160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = Fn22907(m, x, l)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	c = l0
	d = n
	e = l
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		s = d
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173909
	Fn1608(m, f, 0, d, e-o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L == 0 {
		goto i
	}
	i = 1
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		c = r
		d = q
		e = e - i
		goto f
	}
	s = q
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = O
	u = s
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return u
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
j:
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173910
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173911
	h = e + -1
	if h < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G <= h {
		goto d
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(d-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4+h<<2))) = g
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p == 0 {
		i = 0
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	i = N
	goto c
}
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, b, l, n, o, p, q, r, c, s, d, e, f, t, u int32
	var v, w, x, y, g, h, z, A, B, C, D, E, F, G int32
	var i int64
	var H, I float64
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 514751830425605
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	o = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119851
	if l2 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119852
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	Fn905(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119853
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119854
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	H = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	I = Fn688(m, l1, c, H, float64(1))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119855
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if l3 == d {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l3)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119856
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	t = Fn741(m, l1, f, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(l3-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119857
	g = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	z = Fn741(m, l1, h, g)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[2]))
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = base.I32_div_s(l3-D, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
		*(*int32)(unsafe.Add(a, uint32(l3)+28)) = z
		F = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = F
		m.G0 = b + 48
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
func Fn1194(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, c, v, g, w, x, y, h, e, i, j int32
	var d, k, z, l, A, B, C, f, D, E, F, G, H, I, n, o int32
	var J, K, L int32
	var p int64
	_, _ = E, H
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154203
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if t&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154204
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154205
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154206
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= 0 {
		goto b
	}
	g = (c + 15) & -4
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154207
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x <= 2 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y < w {
		o = 0
		goto e
	}
	h = 1
	e = 0
	i = h
	j = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154208
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154209
	k = e | 2
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z <= k {
		goto b
	}
	l = (d + 15) & -4
	A = *(*int32)(unsafe.Add(a, uint32(l+k<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154210
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B <= e {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+e<<2)))
	p = base.I64_extend_i32_s(A-C) * base.I64_extend_i32_s(j)
	f = base.I32_wrap_i64(p)
	if base.I32_wrap_i64(int64(uint64(p)>>32)) == f>>31 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154211
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = Fn24794(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154212
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = Fn24794(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	n = 1
	if i&n != 0 {
		e = n
		i = 0
		j = f
		goto f
	}
	o = f
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
	m.G0 = b + 32
	return o
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
}
func Fn1234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, b, n, i, j, d, c, o, p, q, r, s, t, u, e int32
	var v, f, w, x, y, z, A, g, B, k, C, D, E, F, G int32
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120953
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l2 == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120954
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i <= 1 {
		goto c
	}
	j = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120955
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if i == 2 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120956
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	o = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if o&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120957
	if d == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 738 {
		e = d
		goto f
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = t
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120958
	if c == 0 {
		goto g
	}
	f = e
h:
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 738 {
		g = c
		goto i
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	g = z
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120959
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120960
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if g == k {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120961
	D = Fn2054(m, B-C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	m.G0 = b + 32
	return D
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
c:
	Fn22930(m)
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120959
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120960
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120958
	if c != 0 {
		f = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120959
	goto a
}
func Fn1334(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, l, n, o, p, q, c, r, s, t, e, u, v int32
	var f, w, x, y, z, A, d, B, C, D, g, E, F, h, G, H int32
	var I, J, K int32
	_ = i
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113220
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	Fn1335(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113221
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l0
	c = Fn22911(m, 82544760)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113222
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 518174919360512
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	e = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	f = 2048
	w = base.I32_div_s(c-v, f)
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = x
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(l0-z, f)
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113223
	d = Fn22911(m, 82544760)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113224
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 518174919360512
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
		g = 0
		E = *(*int32)(unsafe.Add(a, _consts[2]))
		F = *(*int32)(unsafe.Add(a, _consts[3]))
		h = 2048
		G = base.I32_div_s(d-F, h)
		*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
		H = *(*int32)(unsafe.Add(a, _consts[2]))
		I = *(*int32)(unsafe.Add(a, _consts[3]))
		J = base.I32_div_s(l0-I, h)
		*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
		K = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = K
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn1345(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, e, l, n, o, p, q, c, f, r, g, d int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q int32
	var R float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 486374981500931
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == h {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113245
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == e {
		goto a
	}
	Fn1346(m, c, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113247
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	Fn1346(m, d, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = E
	R = *(*float64)(unsafe.Add(a, uint32(l1)+64))
	*(*float64)(unsafe.Add(a, uint32(l0)+64)) = R
	F = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+76)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = P
	m.G0 = b + 32
	return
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
	return
}
func Fn1731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, b, l, c, i, t, n, d, o, p, e, h, u, v, w int32
	var x, q, g, j, y, z, r, f, A, B int32
	k = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 536870912001
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	i = -1
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = t + i
	if l2 < n {
		goto e
	}
	d = n
f:
	if 65535 < l1 {
		goto g
	}
	if d < 0 {
		f = i
		goto a
	}
	g = d
	j = (c+13)&-2 + d<<1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= g {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if z == l1&65535 {
		goto i
	}
	r = -1
	if g < 1 {
		f = r
		goto a
	}
	g = g + r
	j = j + -2
	goto h
b:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = l2
	goto f
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 48
	return f
j:
	f = e + -1
	goto a
g:
	if d < 1 {
		f = i
		goto a
	}
	o = 1023
	p = -2
	e = d
	h = d<<1 + (c+13)&p + p
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= e {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if l1&o|56320 != v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w < e {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if int32(uint32(l1+983040)>>10)&o|55296 == x {
		goto j
	}
l:
	q = -1
	if base.B2i32(e < 2) == 0 {
		e = e + q
		h = h + -2
		goto k
	}
	f = q
	goto a
i:
	f = g
	goto a
c:
	return 0
}
func Fn1735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, q, r, s, t, h, u, v, i, c, w, x, y int32
	var e, z, j, k, A, B, C, D, E, f, F, l, n, G, H, d int32
	var I, J int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l1 == g {
		d = g
		goto c
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-1519) < 4294967294 {
		d = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10816
	h = Fn1704(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10818
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	v = Fn25567(m)
	a = m.M
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if v == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10819
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-1519) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10820
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = l1
f:
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10822
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if c == 0 {
		goto b
	}
	A = Fn1714(m, c, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 32
	return d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10823
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-1519) < 4294967294 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10824
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = l1
h:
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10826
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if c == 0 {
		goto b
	}
	G = Fn1736(m, c, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	goto c
e:
	e = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10820
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	j = e
	goto f
g:
	f = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10824
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	l = f
	goto h
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, t, b, u, c, v, l, e, n, d, g, w, h, f, x, y int32
	var z, A, i, o, p, q, r, j, B, C, D, s, E, F, G, H int32
	var I, J, K int32
	k = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 19
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	c = Fn22907(m, 82491784, l3<<1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l3 < 1 {
		j = k
		goto c
	}
	l = (c + 13) & -2
	e = l2
	n = l3
	d = 0
	g = (l1+15)&-4 + l2<<2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21
	if e < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= e {
		goto a
	}
	h = d + 1
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if f < 65536 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x <= d {
		goto a
	}
	y = int32(uint32(f+983040)>>10)&1023 | 55296
	*(*uint16)(unsafe.Add(a, uint32(l+d<<1))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= h {
		goto a
	}
	i = d + 2
	o = f&1023 | -9216
	p = h
g:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(l+p<<(uint(q)%32)))) = uint16(o)
	r = n + -1
	if r != 0 {
		e = e + q
		n = r
		d = i
		g = g + 4
		goto d
	}
	j = i
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B <= j {
		s = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	C = Fn3637(m, c, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	s = C
h:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(l0-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 32
	return
b:
	return
a:
	Fn22930(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(d < A) == 0 {
		goto a
	}
	i = h
	o = f
	p = d
	goto g
}
func Fn1815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, b, t, u, c, l, v, f, g, w, x, h, y, n, d int32
	var e, i, o, p, j, z, A, B, q, k, C, D, E int32
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 59438
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	Fn1816(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59440
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 62
	if g == v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w <= l {
		k = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59442
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	x = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 62
	if h == x {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = y - l
	if n < l3 {
		goto e
	}
	d = l3
f:
	if d < 1 {
		k = d
		goto c
	}
	e = l2
	i = (l1+13)&-2 + l2<<1
	o = d
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59445
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto a
	}
	z = Fn1702(m, j, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 59446
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59447
	if e < 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B <= e {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(z)
	q = o + -1
	if q != 0 {
		e = e + 1
		i = i + 2
		o = q
		goto g
	}
	k = d
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = C
	m.G0 = b + 48
	return k
b:
	return 0
d:
	Fn22930(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	d = n
	goto f
}
func Fn1918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, z, b, o, e, A, p, c, f, q, B, r, g, h, i, d int32
	var s, C, t, u, j, k, v, D, E, F, w, x, y, G, H, I int32
	var l int32
	n = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13217
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l0 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13218
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l1 < A {
		goto h
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13219
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == p {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13220
	if f < -1 {
		goto a
	}
	q = (c + 15) & -4
	B = base.I32_div_s(f, int32(2))
	r = B + -1
	g = r
	h = 0
	i = r
i:
	d = base.I32_div_s(i, int32(2))
	s = d << 1
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= s {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(q+s<<2)))
	if t == l1 {
		goto c
	}
	if t <= l1 {
		goto j
	}
	u = d + -1
	if h < d {
		j = u
		k = h
		goto d
	}
	if 2 <= i {
		w = u
		goto e
	}
k:
	l = 0
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return l
a:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = w << 1
	if f <= x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13221
	y = x | 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= y {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+y<<2)))
	l = H + l1
	goto f
c:
	w = d
	goto e
b:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13222
	if l1 < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D <= l1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+l1<<2)))
	l = E + l1
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13220
	v = j + k
	if -1 <= v {
		g = j
		h = k
		i = v
		goto i
	}
	goto a
j:
	if g <= d {
		goto c
	}
	j = g
	k = d + 1
	goto d
g:
	return 0
}
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, s, b, j, t, c, u, k, d, v, l, w, n, o, g, e int32
	var h, x, y, z, A, p, q, r, B, f, C, D int32
	i = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81
	t = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if c == t {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 82
	k = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if d == k {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v < u+l2 {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	l = 1
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w < l {
		f = l
		goto b
	}
	n = 13
	o = -2
	g = (d+n)&o + l2<<1
	e = 0
	h = (c + n) & o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x <= e {
		goto c
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l2 < 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z <= l2+e {
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if y&65535 == A {
		goto f
	}
	f = 0
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 48
	return f
c:
	Fn22930(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = q
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	p = 2
	q = 1
	r = e + q
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r < B {
		g = g + p
		e = r
		h = h + p
		goto e
	}
	goto g
d:
	return 0
}
func Fn2516(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, g, q, e, h, r, d, s, i, t, u, v int32
	var j, w, k, x, f, y, z, A, B, C, c, D, E, F, G, H int32
	var I, J int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l0 == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3202
	Fn2514(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3203
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = g | 1
	Fn2517(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3204
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = Fn2187(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e == 0 {
		goto e
	}
	d = Fn3383(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3207
	if d == i {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967285 < uint32(v+-857) {
		k = d
		goto f
	}
	j = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = x
	m.G0 = b + 32
	return k
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3208
	c = Fn22911(m, 82603216)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3209
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1610(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3210
	Fn22925(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3211
	f = Fn22911(m, 82573472)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3212
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn1605(m, f, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3213
	Fn22925(m, f)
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
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, p, d, q, r, s, f, t, u int32
	var v, h, w, x, y, c, z, g, A, B, C, D, E, F, G, H int32
	_, _, _ = i, n, u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 51429
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = Fn4162(m, l1, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if uint32(l2+-1) <= 18 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51433
	e = Fn22911(m, 82573472)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51434
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	d = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51435
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51436
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	f = Fn1572(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51438
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	u = Fn1626(m, f, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51439
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1573(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1605(m, e, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51441
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, e)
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51430
	c = Fn22911(m, 82631776)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = 0
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51432
	E = Fn3126(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 32
	return E
}
func Fn3377(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var p, q, b, h, d, r, i, s, c, t, u, v, e, w, f, x int32
	var j, y, g, z, A, B, k, C, D, E, F int32
	var l, n, o int64
	_, _ = p, A
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if l < -2147483648 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if 2147483647 < n {
		goto b
	}
	if l1 < l {
		goto b
	}
	if l1 <= n {
		goto d
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55261
	d = Fn22911(m, 82620576)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	i = Fn1583(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55263
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55264
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55265
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	e = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	f = Fn1572(m, e, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55269
	if f == j {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	g = Fn1572(m, f, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55271
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto c
	}
	A = Fn1751(m, g, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55272
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	k = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55273
	Fn1605(m, d, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55274
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	m.G0 = b + 32
	return base.I32_wrap_i64(l1)
a:
	return 0
}
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, b, u, v, w, x, e, y, f, z, k, l, A, B, n int32
	var C, D, o, E, p, F, G, g, q, H, I, r, J, s, h, K int32
	var c, L, i, d, N, O, P, Q, R, S int32
	j = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if l1 == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2725
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+76))
	e = m.T0[x].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2726
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2727
	k = (z + -1) & e
	l = Fn3464(m, l0, l1, k, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		i = l
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2728
	n = Fn3465(m, l0, l1, k, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o <= E {
		c = n
		goto c
	}
	s = 2729
	h = n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn3467(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		d = c
		goto d
	}
f:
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
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = base.I32_div_s(d-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = S
	m.G0 = b + 32
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	d = i
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2730
	p = Fn3466(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		i = p
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2731
	g = 0
	q = Fn3465(m, l0, g, g, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r <= J {
		c = q
		goto c
	}
	s = 2732
	h = q
	goto g
a:
	return 0
}
func Fn3584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, o, p, c, q, r, s, t, u int32
	var v, w, x, y, f, z, A, B, C, D, E, F, g, G, e, H int32
	var I, J, K int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 < h {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13368
	if l0 == 0 {
		goto b
	}
	d = Fn4123(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13369
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13370
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+224))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13371
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13372
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+108))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		g = l
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13373
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	f = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13375
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if d == 0 {
		goto b
	}
	Fn4141(m, d, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13372
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+108))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto e
	}
	g = 1
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 32
	return g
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13376
	e = Fn22911(m, 82571680)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13377
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1610(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13378
	Fn22925(m, e)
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
func Fn3819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, h, q, r, s, e, t, u, v, i, w, x int32
	var y, d, g, f, z, j, c, A, B, C, k, D, E, F, G, H int32
	var I, J, K int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 49757
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == l {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49759
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = Fn3577(m, e, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49760
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == i {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49761
	f = Fn22907(m, 82491272, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if g < 1 {
		goto d
	}
	j = 12
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49763
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A <= c {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+j+c))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49764
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C <= c {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(f+j+c))) = uint8(B)
	k = c + 1
	if g != k {
		c = k
		goto e
	}
d:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	m.G0 = b + 32
	return
c:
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
a:
	return
}
func Fn3897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, e, t, f, d, u, v, w, x, y int32
	var g, c, h, z, i, A, k, B, C, l, D, j, E, F, G, H int32
	var I int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9237
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9238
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
d:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if base.B2i32(uint32(s+-317) < 418) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = l1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9239
	d = Fn1944(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == v {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9241
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	w = Fn1947(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != y {
		goto h
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9245
	h = base.I32_div_s(g, int32(32))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9246
	if g < -31 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= h {
		goto c
	}
	i = (c+15)&-4 + h<<2
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	k = int32(1) << (uint(g) % 32)
	if A&k != 0 {
		l = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9247
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B <= h {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(int64(C) | int64(k))
	l = 1
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = D
	m.G0 = b + 32
	return l
e:
	e = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9238
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = e
	goto f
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9242
	j = Fn22911(m, 82584184)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9243
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9244
	Fn22925(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4156(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, g, q, r, d, s, t, u, v, h int32
	var w, x, e, y, z, A, f, B, C, i, D, E, F, G, H, j int32
	var I, J, K, L, N, O int32
	_, _, _, _, _, _ = q, u, w, E, G, I
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16376
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16377
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16378
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	q = Fn1723(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16380
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = Fn1708(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn1586(m, c, 95)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16382
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	w = Fn1723(m, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16384
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	y = Fn1708(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16386
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	B = Fn1708(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if B == i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16387
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	E = Fn1723(m, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16389
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	I = Fn1723(m, c, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16390
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = Fn1573(m, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = N
		m.G0 = b + 32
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16388
	G = Fn1586(m, c, 95)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4291(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, t, b, u, c, v, i, d, w, j, f, k, x, l, n, y int32
	var o, z, A, B, C, D, E, F, G, g, p, H, q, r, I, s int32
	var J, K, L, N, O, P, Q, R, h, S, T int32
	e = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == e {
		i = e
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = v
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		j = e
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	j = w
e:
	switch i - j + 2 {
	case 0:
		goto f
	default:
		h = l0
	case 4:
		goto g
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = S
	m.G0 = b + 32
	return h
c:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	g = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p == g {
		q = g
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)+24))
	q = H
h:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r == 0 {
		s = g
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+24))
	s = I
i:
	if q-s < 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86624
	J = Fn4301(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = base.I32_div_s(l0-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 86625
	Q = Fn4300(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Q
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86617
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k == f {
		l = f
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+24))
	l = x
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n == 0 {
		o = f
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+24))
	o = y
l:
	if -1 < l-o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86619
	z = Fn4300(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
m:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 86620
	F = Fn4301(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		h = F
		goto b
	}
a:
	return 0
}
func Fn4409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, c, f, j, w, k, l, g, h, n, i, x, o, y int32
	var z, p, q, r, s, A, t, B, C, D, E, d, e, F int32
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 != l1 {
		goto d
	}
	d = c
	e = 1
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	m.G0 = b + 32
	return e
e:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l1 == 0 {
		d = c
		e = 0
		goto a
	}
	f = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = w << 3
	l = j + k
	g = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(g+-6367) < 658 {
		d = c
		e = f
		goto a
	}
	if uint32(g+-7027) < 1262 {
		d = c
		e = f
		goto a
	}
	if uint32(g+-4351) < 2014 {
		d = c
		e = f
		goto a
	}
	if uint32(g+-8291) < 4294960502 {
		d = c
		e = f
		goto a
	}
	if uint32(g+-1507) < 2 {
		d = c
		e = f
		goto a
	}
	if uint32(g+-1513) < 2456 {
		d = c
		e = f
		goto a
	}
	if uint32(g+-3971) < 376 {
		d = c
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10624
	h = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(h+-6367) < 658 {
		goto b
	}
	if uint32(h+-7027) < 1262 {
		goto b
	}
	if uint32(h+-4351) < 2014 {
		goto b
	}
	if uint32(h+-8291) < 4294960502 {
		goto b
	}
	if uint32(h+-1507) < 2 {
		goto b
	}
	if uint32(h+-1513) < 2456 {
		goto b
	}
	if uint32(h+-3971) < 376 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10626
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	p = l1
	q = n
	r = j
	s = k
f:
	A = *(*int32)(unsafe.Add(a, uint32(r+s)+116))
	t = m.T0[A].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10627
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	C = Fn3990(m, q, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = E
	e = C
	goto a
b:
	i = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10626
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if i == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	p = i
	q = o
	r = z
	s = y << 3
	goto f
c:
	return 0
}
func Fn4944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, s, t, u, v, c, h, j, w int32
	var e, x, f, y, z, g, A, B, C, D, E, i, F, G, d, H int32
	var I int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l2 == k {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(q+-1) < 2) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39181
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-1) < 2 {
		c = l2
		goto f
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39182
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if h <= l1 {
		d = -1
		goto b
	}
	j = l1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39183
	if c == 0 {
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39184
	e = Fn1730(m, c, w, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= e {
		goto h
	}
	d = -1
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	m.G0 = b + 32
	return d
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39189
	F = Fn4670(m, l0, l1, l2, l3)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		d = F
		goto b
	}
a:
	return 0
h:
	f = e + 1
	if h <= f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39186
	y = Fn1702(m, c, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if base.B2i32(y&64512 == 56320) == 0 {
		goto e
	}
	i = e + 2
i:
	if i < h {
		j = i
		goto g
	}
	d = -1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39188
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+116))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, f, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if -1 < D {
		d = e
		goto b
	}
	i = f
	goto i
}
func Fn4945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, t, u, v, w, c, h, i, x int32
	var j, y, d, z, g, A, B, e, C, D, E, F, G, k, H, I int32
	var J, f, K int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l3 == l {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(r+-1) < 2) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39190
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1) < 2 {
		c = l3
		goto g
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39191
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l4 == 0 {
		goto b
	}
	if l2 < l1 {
		goto e
	}
	h = 0
	if h < l1 {
		goto h
	}
	i = h
i:
	x = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	j = l2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39192
	if c == 0 {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39193
	d = Fn1731(m, c, y, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d < i {
		goto e
	}
	g = d + 1
	if x <= g {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39195
	A = Fn1702(m, c, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A&64512 == 56320 {
		goto f
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39197
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+116))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, g, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= -1 {
		goto f
	}
	f = d
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = K
	m.G0 = b + 32
	return f
e:
	f = -1
	goto c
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39198
	H = Fn4671(m, l0, l1, l2, l3, l4)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		f = H
		goto c
	}
a:
	return 0
h:
	i = l1
	goto i
f:
	k = -1
	if l1 < d {
		j = d + k
		goto j
	}
	f = k
	goto c
}
func Fn4994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, s, t, u, v, c, h, w, i int32
	var x, d, y, z, A, f, j, B, C, D, E, F, g, G, H, e int32
	var I, J int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l2 == k {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(q+-1) < 2) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39150
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-1) < 2 {
		c = l2
		goto f
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39151
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if h <= l1 {
		e = -1
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	i = l1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39152
	if c == 0 {
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39153
	d = Fn1730(m, c, x, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 <= d {
		goto h
	}
	e = -1
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 32
	return e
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39158
	G = Fn4670(m, l0, l1, l2, l3)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		e = G
		goto b
	}
a:
	return 0
h:
	if d <= w {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39155
	z = Fn1702(m, c, d+-1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if base.B2i32(z&64512 == 55296) == 0 {
		goto e
	}
	g = d + 1
i:
	if g < h {
		i = g
		goto g
	}
	e = -1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39157
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	j = d + 1
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+116))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, j, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if -1 < E {
		e = d
		goto b
	}
	g = j
	goto i
}
func Fn5219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, b, s, f, j, g, t, u, h, v, w, x, y, z, A int32
	var k, l, c, B, C, D, n, E, F, G, i, H, I, o, e, J int32
	var K, L, N, O, P, p, d, Q, R int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if l2 < l1 {
		d = -1
		goto b
	}
	f = l2
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4202
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == j {
		goto c
	}
	t = Fn1702(m, g, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4203
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4204
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	h = -1
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = y - (f + A)
	l = k>>31&k + f
	if l < l1 {
		d = h
		goto b
	}
	c = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4205
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+104))
	n = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l3, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4206
	F = Fn5216(m, l0, l3, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4208
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto c
	}
	H = Fn5218(m, i, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = c - H
	if l1 <= o {
		c = o
		goto f
	}
	d = h
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = Q
	m.G0 = b + 32
	return d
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
d:
	d = p
	goto b
a:
	return 0
h:
	if c < 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4210
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+116))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, J+c, l3, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if !(O <= -1) {
		d = c
		goto b
	}
	p = -1
	if l1 < c {
		f = c + p
		goto e
	}
	goto d
	goto d
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, t, u, v, w, c, h, j, x int32
	var d, y, i, z, A, B, f, k, C, D, E, F, G, g, H, I int32
	var e, J, K int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l2 == l {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(r+-1) < 2) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39208
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1) < 2 {
		c = l2
		goto f
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39209
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if h <= l1 {
		e = -1
		goto b
	}
	j = l1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39210
	if c == 0 {
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39211
	d = Fn1730(m, c, x, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 <= d {
		goto h
	}
	e = -1
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
	m.G0 = b + 32
	return e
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39215
	H = Fn4670(m, l0, l1, l2, l3)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		e = H
		goto b
	}
a:
	return 0
h:
	i = d + 1
	if h <= i {
		g = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39212
	z = Fn1702(m, c, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if z == B {
		goto i
	}
	g = d + 2
e:
	if g < h {
		j = g
		goto g
	}
	e = -1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39214
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	k = d + 2
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+116))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, k, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if -1 < F {
		e = d
		goto b
	}
	g = k
	goto e
}
func Fn5539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, l, b, n, c, j, o, p, q, r, s, t, k, u, v, d int32
	var w, x, y, z, A, f, B, C, D, g, E, F, G, H, I, J int32
	var K, h, e, L, N int32
	i = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7086696038402
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1651
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	if j&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = j | 1
	Fn5547(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
f:
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	if c == p {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	if c == q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	if c == r {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	if c == s {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	if c == t {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1652
	k = Fn22911(m, 83083264)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(v)
	h = k
h:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	e = h
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = L
	m.G0 = b + 32
	return e
e:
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1657
	g = Fn22911(m, 83083008)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1658
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	F = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if F&1 != 0 {
		goto i
	}
	Fn13083(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	h = g
	goto h
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1655
	f = Fn22911(m, 83178576)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1656
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	C = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if C&1 != 0 {
		e = f
		goto b
	}
	Fn15156(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = f
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1653
	d = Fn22911(m, 82839008)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(d-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	e = d
	goto b
}
func Fn5963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, r, s, e, t, u, v, w, x, y, f int32
	var c, z, g, h, A, B, i, C, j, D, E, k, F, G, H, l int32
	var I, J int32
	_, _ = u, F
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l2 == n {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96821
	d = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96822
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96823
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	e = Fn1572(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96825
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	u = Fn1572(m, e, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96826
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	w = Fn1573(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96827
	c = Fn5521(m, l0, 1, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96828
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		l = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96829
	h = Fn5530(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96830
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	i = Fn12457(m, h, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96831
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	if j&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = j | 1
	Fn5894(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96832
	E = 0
	k = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	F = Fn5516(m, l0, l1, c, i, k, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = H
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 32
	return l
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
	y = *(*int32)(unsafe.Add(a, _consts[25]))
	f = y
	goto d
a:
	return 0
}
func Fn6091(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, f, n, o, p, g, q, r, s, c, t, u, v int32
	var w, x, y, z, d, e, A, B, C, h, D, E, F, G, H, I int32
	var J, K, L, i, N, O, P int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 72039
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = f | 1
	Fn6135(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72040
	o = Fn25522(m, 82774936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72041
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72042
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	u = Fn15630(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72043
	e = Fn22911(m, 83202184)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72044
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	B = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn15622(m, e, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72045
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	G = Fn15631(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72046
	i = Fn15228(m, g, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72047
	Fn9042(m, l0, i)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = P
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, d, s, t, f, c, u, v, w, e, x, y, z int32
	var A, h, B, i, j, C, D, E, F, G, k, l, n, H, o, I int32
	var J, K, L int32
	var g int64
	_, _ = p, D
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 678548998193158
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	d = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157988
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157990
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157991
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157992
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(v < w) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157993
	e = Fn3478(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157996
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if 4294967293 < uint32(A+-5029) {
		i = e
		goto e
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
	i = h
e:
	j = Fn6198(m, i, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157998
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if d == 0 {
		goto b
	}
	D = Fn3413(m, d, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157992
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F < G {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158000
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if l1 == H {
		goto b
	}
	I = Fn6751(m, l1, d, o, 0, n, l, k)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = K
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
}
func Fn6422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, v, w, x, y, z, A, e, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O int32
	_, _, _, _, _, _, _, _ = f, l, t, v, y, D, F, I
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73089
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73091
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73092
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73093
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[33]))
	d = Fn15667(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73094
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73095
	s = *(*int32)(unsafe.Add(a, _consts[34]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73096
	v = Fn1723(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73097
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = *(*int32)(unsafe.Add(a, _consts[35]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73098
	A = *(*int32)(unsafe.Add(a, _consts[36]))
	e = Fn15667(m, l2, A, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73099
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	C = *(*int32)(unsafe.Add(a, _consts[37]))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73100
	F = Fn1723(m, c, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73101
	H = *(*int32)(unsafe.Add(a, _consts[38]))
	I = Fn1723(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73102
	K = Fn1573(m, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = N
		m.G0 = b + 32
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
func Fn6439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, c, r, d, f, s, t, g, u, h int32
	var v, w, x, i, y, e, z, A, B, j, C, D, E, F, G int32
	_ = k
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 73139
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73140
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
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if q&-2 != 1454 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73141
	f = Fn5530(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73142
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73143
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	g = Fn15667(m, l3, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73144
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn12457(m, f, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73145
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 106054
	i = Fn9665(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 106055
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	e = Fn6049(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[1])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73147
	if e == A {
		goto b
	}
	j = Fn6061(m, e, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73148
	D = Fn6068(m, d, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	m.G0 = b + 48
	return D
d:
	c = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73140
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	d = c
	goto e
a:
	return 0
}
func Fn6684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, q, b, r, d, s, t, u, e, v, w, x, j, f, y, g int32
	var k, z, l, A, n, c, B, h, o, p, C, D, E, F, G, H int32
	i = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 378953554460676
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88233
	d = Fn17649(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88234
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	t = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if t&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88235
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	v = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88237
	x = 0
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == x {
		goto b
	}
	f = Fn18232(m, e, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88239
	g = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	k = Fn9364(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88241
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if f == 0 {
		goto b
	}
	l = Fn18232(m, f, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88243
	if d == n {
		goto b
	}
	c = Fn17680(m, d, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88244
	o = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88245
	p = Fn17999(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88246
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	D = *(*int32)(unsafe.Add(a, _consts[43]))
	E = Fn18273(m, c, l0, o, l1, D, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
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
func Fn6768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, b, k, c, l, n, o, p, d, q, r, s, t, g, u int32
	var v int32
	var e, h, i, w, x, y, z, A, B, C, D float64
	_, _ = n, r
	f = 0
	j = m.G0
	b = j - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190851
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == f {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	h = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	if base.F64_eq(i, float64(2.2250738585072014e-308)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190852
	c = Fn22911(m, 82797704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190854
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 48
	w = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	x = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 819660148703232
	Fn13485(m, c, y, z)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_add(e, i)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_add(e, x)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(h, w)
	g = c
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 64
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190855
	d = Fn22911(m, 82797704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190857
	A = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	B = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	C = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	D = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819591429226496
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 48
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 819660148703232
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	Fn13485(m, d, C, D)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4503599627370496
		*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_add(e, B)
		*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(h, A)
		g = d
		goto d
	}
a:
	return 0
}
func Fn6992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, b, t, u, v, c, d, w, x, h, y, z, A, i, B int32
	var j, e, C, f, k, l, D, n, E, o, p, F, G, q, H, I int32
	var r int64
	_ = x
	g = 0
	s = m.G0
	b = s - 64
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 872179008798725
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = Fn12477(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		q = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203072
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203073
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 871878361088000
	y = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if y&1 != 0 {
		i = h
		goto d
	}
	Fn18312(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = A
d:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203075
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if d == B {
		goto b
	}
	e = Fn17680(m, d, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203076
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203078
	k = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if e == 0 {
		goto b
	}
	l = Fn17976(m, e, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 203079
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	E = 0
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	if l1 == E {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203080
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	F = Fn12500(m, l1, l, p, n, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = F
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	m.G0 = b + 64
	return q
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
func Fn7368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, e, q, r, s, c, t, d, u, g, v int32
	var w, h, x, y, i, z, A int32
	var j int64
	var B, C, D, k, E, F, G, H, I, J float64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 825711757623300
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = Fn7364(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192253
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+228))
	c = m.T0[s].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192254
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn7363(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192255
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192256
	B = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.F64_ne(B, float64(2.2250738585072014e-308)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192257
	g = Fn22911(m, 82797704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192258
	C = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(d)+8))
	k = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192259
	E = *(*float64)(unsafe.Add(a, uint32(c)+32))
	F = *(*float64)(unsafe.Add(a, uint32(c)+40))
	Fn6766(m, g, f, base.F64_add(C, D), base.F64_add(k, E), base.F64_add(k, F))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = g
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = z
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192260
	h = Fn22911(m, 82797704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192261
	G = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192262
	J = *(*float64)(unsafe.Add(a, uint32(c)+32))
	Fn6762(m, h, f, base.F64_add(G, H), base.F64_add(I, J))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = h
	goto d
}
func Fn7380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, e, q, r, s, c, t, d, u, g, v int32
	var w, h, x, y, i, z, A int32
	var j int64
	var B, C, D, k, E, F, G, H, I, J float64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 824912893706244
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = Fn7378(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192067
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+228))
	c = m.T0[s].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192068
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn7377(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192069
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192070
	B = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.F64_ne(B, float64(2.2250738585072014e-308)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192071
	g = Fn22911(m, 82797704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192072
	C = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(d)+8))
	k = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192073
	E = *(*float64)(unsafe.Add(a, uint32(c)+32))
	F = *(*float64)(unsafe.Add(a, uint32(c)+40))
	Fn6766(m, g, f, base.F64_add(C, D), base.F64_add(k, E), base.F64_add(k, F))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = g
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = z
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192074
	h = Fn22911(m, 82797704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192075
	G = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 192076
	J = *(*float64)(unsafe.Add(a, uint32(c)+32))
	Fn6762(m, h, f, base.F64_add(G, H), base.F64_add(I, J))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = h
	goto d
}
func Fn7520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, d, q, r, s, c, t, g, e, u, v, w int32
	var x, h, y, z, A, B, C, i, l, j, k, D, E, F, G, H int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 904369788682243
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210567
	d = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+228))
	c = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210568
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if g == u {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if g != v {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210570
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if c == 0 {
		goto b
	}
	w = Fn6758(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210577
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == l {
		goto b
	}
	k = Fn7493(m, j, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210579
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	E = Fn12188(m, k, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210575
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if c == 0 {
		goto b
	}
	B = Fn6760(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = B
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 210571
	h = Fn22911(m, 82587408)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210572
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1610(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210573
	Fn22925(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, n, b, o, f, c, p, q, r, d, s, t, u, g, l, v int32
	var e, w, x, y, h, z, A, B, i, C, D, E, F, G, H, I int32
	var j, J, K float64
	k = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 882959376711682
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == k {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205581
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205582
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		goto c
	}
	j = float64(0)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205586
	d = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205588
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if base.B2i32(uint32(g+-5771) < 2064)&base.B2i32(uint32(g+-7641) < 4294965510)&base.B2i32(uint32(g+-7833) < 4294967128) != 0 {
		e = d
		goto e
	}
	l = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	e = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205589
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+228))
	h = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == l1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205582
	K = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < B {
		j = base.F64_add(j, base.F64_add(J, K))
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 205583
	i = Fn22911(m, 82573472)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1610(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205585
	Fn22925(m, i)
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
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 205591
	F = Fn12063(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	m.G0 = b + 32
	return F
}
func Fn7959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, b, p, j, c, q, r, f, s, t, u, v, w, x, k int32
	var d, y, z, g, A, B, C, D, E, F, h, G, H, e, I, J int32
	var l, n float64
	_, _ = u, C
	i = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l1 == i {
		e = i
		goto b
	}
	j = 0
	if l2 == j {
		e = j
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	if base.F64_ge(l, n) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99073
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99074
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99075
	f = Fn1572(m, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99077
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	u = Fn1572(m, f, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99078
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99079
	h = w
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	G = Fn8458(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 32
	return e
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
d:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 99080
	if base.F64_eq(base.F64_abs(base.F64_sub(n, l)), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99081
	d = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99082
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99083
	g = Fn1572(m, d, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99085
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	C = Fn1572(m, g, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99086
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = Fn1573(m, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 99087
		h = E
		goto e
	}
a:
	return 0
}
func Fn8261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, b, j, k, f, e, p, g, q, r, s, t, h, d, u int32
	var v, w, x, i, y, c, z, A, B, C, D, E, l, F int32
	_, _ = s, A
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l2|l1 < n {
		l = j
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137155
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == k {
		goto b
	}
	e = f
d:
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l2 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137156
	g = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137157
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1584(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137158
	s = Fn3413(m, e, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137155
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		e = h
		goto d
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
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137159
	d = Fn3618(m, e, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137160
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137161
	goto b
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if base.B2i32(x&-2 == 842) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137161
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = d
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l1 < z {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137162
	A = Fn1586(m, c, 32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137161
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C <= l1 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137163
	Fn2228(m, c, l1, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = E
	goto c
g:
	i = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137161
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	c = i
	goto h
}
func Fn8265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, h, d, s, t, i, u, e, v, w int32
	var f, x, y, z, j, A, k, B, C, g, D, E, F, G, H int32
	var l int64
	_, _, _, _ = n, y, B, E
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 568005129928708
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = Fn22911(m, 82646704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132250
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn3419(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132251
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l0 == 0 {
		goto b
	}
	h = l1 + -1
	d = l0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132252
	s = Fn1709(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l1 < 3 {
		goto c
	}
	if s <= l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132253
	i = Fn1706(m, d, 0, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132254
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132255
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132256
	f = Fn1572(m, e, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132258
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	y = Fn1586(m, f, 45)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132259
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn1573(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132261
	if c == k {
		goto b
	}
	B = Fn3413(m, c, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn1703(m, d, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132251
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g != 0 {
		d = g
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
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132264
	if c == 0 {
		goto b
	}
	E = Fn3413(m, c, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 32
	return c
}
func Fn8361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, r, h, s, i, t, u, j, v, c, w, x, y int32
	var d, z, e, A, k, B, f, C, g, D, l, E, F, G, H, I int32
	var J, K int32
	var n int64
	_ = F
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 270372486250500
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if l2 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62952
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	r = *(*int32)(unsafe.Add(a, _consts[49]))
	h = Fn15667(m, l2, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62953
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn5512(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62954
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	j = Fn15667(m, l2, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62955
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62956
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62957
	y = *(*int32)(unsafe.Add(a, _consts[51]))
	d = Fn1572(m, c, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62959
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62961
	if e == k {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[52]))
	f = Fn1572(m, e, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62963
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62965
	if g == l {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[53]))
	F = Fn1572(m, g, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 62966
	H = Fn1573(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
	m.G0 = b + 32
	return H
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
}
func Fn8647(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, f, n, o, p, g, q, r, s, c, t, u, v int32
	var w, x, y, z, d, e, A, B, C, h, D, E, F, G, H, I int32
	var J, K, L, i, N, O, P int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64879
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, _consts[54]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = f | 1
	Fn8648(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64880
	o = Fn25522(m, 82878416)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64881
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64882
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	u = Fn15630(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64883
	e = Fn22911(m, 83202184)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64884
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	B = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn15622(m, e, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64885
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	G = Fn15631(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64886
	i = Fn15228(m, g, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64887
	Fn9042(m, l0, i)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = P
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, l, b, n, o, p, q, r, s, c, t, h, u, d, v, i int32
	var w, j, x, e, y, k, z, A, B, C, D, E, F, G, f, H int32
	var I int32
	g = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84661
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == g {
		c = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1429) < 50 {
		c = l1
		goto b
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84662
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84663
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	h = Fn15667(m, l3, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn21098(m, h, -1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84665
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	j = Fn15667(m, l3, w, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	e = Fn21098(m, j, -1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == -1 {
		goto d
	}
	if e == -1 {
		goto d
	}
	if d < 1 {
		goto e
	}
	if e < 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84667
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if c == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84668
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	z = Fn8460(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	m.G0 = b + 32
	return f
a:
	return 0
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84670
	E = *(*int32)(unsafe.Add(a, _consts[57]))
	F = Fn8458(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84669
	B = *(*int32)(unsafe.Add(a, _consts[58]))
	C = Fn8458(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
	goto f
}
func Fn9080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, c, s, h, t, e, i, d, u, j, v int32
	var w, k, f, x, y, z, A, B, C, D, E, l, F, g, G, H int32
	var I, J int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67980
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67981
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = Fn20800(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67982
	c = Fn20799(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67983
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = Fn9079(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67985
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	i = 0
	d = Fn394(m, e, h, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67987
	if d == j {
		goto b
	}
	v = Fn403(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		l = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67988
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67989
	f = Fn22911(m, 83203520)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67990
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn15664(m, f, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67991
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(B+z<<3)+112))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = D
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	m.G0 = b + 32
	return l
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 67992
	g = Fn22911(m, 82573472)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67993
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn1610(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 67994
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
	return 0
}
func Fn9453(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, d, P int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 170443
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170444
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+68))
	c = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170445
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170446
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	n = Fn1952(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170447
	p = *(*int32)(unsafe.Add(a, _consts[59]))
	q = Fn2169(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170448
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	t = Fn1952(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170449
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	w = Fn2169(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170450
	y = *(*int32)(unsafe.Add(a, _consts[61]))
	z = Fn1952(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170451
	B = *(*int32)(unsafe.Add(a, _consts[61]))
	C = Fn2169(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170452
	E = *(*int32)(unsafe.Add(a, _consts[62]))
	F = Fn1714(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170453
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	I = Fn1952(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto h
	}
	d = 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = P
	m.G0 = b + 32
	return d
b:
	d = 1
	goto e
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 170454
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	L = Fn2169(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = base.B2i32(L != 0)
	goto e
}
func Fn10005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, p, d, q, e, r, s, t, f, u int32
	var g, v, w, x, h, y, i, z, A, B, C int32
	var D, E, F, G, H, I, J, K float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 753058090844163
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175337
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+152))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175339
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+152))
	h = m.T0[x].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175340
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175341
	if h == 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175342
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175343
	F = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = Fn2114(m, D, E)
	a = m.M
	H = Fn2114(m, G, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175344
	I = *(*float64)(unsafe.Add(a, uint32(d)+16))
	J = *(*float64)(unsafe.Add(a, uint32(h)+16))
	K = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	i = Fn22911(m, 83101624)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175345
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn13485(m, i, H, base.F64_add(I, base.F64_add(K, J)))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = B
	m.G0 = b + 32
	return i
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
}
func Fn10276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, k, d, l, n, e, o, p, f, q, c, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K int32
	var g int64
	_, _, _, _, _ = u, w, z, C, F
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 345027607789572
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 80334
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[63]))
	d = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 80335
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	n = *(*int32)(unsafe.Add(a, _consts[64]))
	e = Fn15667(m, l2, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 80336
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	f = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 80337
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 80338
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 80339
	t = *(*int32)(unsafe.Add(a, _consts[66]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 80340
	w = Fn1723(m, c, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 80341
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	y = *(*int32)(unsafe.Add(a, _consts[38]))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 80342
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	B = *(*int32)(unsafe.Add(a, _consts[67]))
	C = Fn1723(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 80343
	E = *(*int32)(unsafe.Add(a, _consts[68]))
	F = Fn1723(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 80344
	H = Fn1573(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
	m.G0 = b + 32
	return H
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
}
func Fn10738(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, g, c, v, w, j, e, x, f, k, l, n, o, y int32
	var p, q, r, z, d, A, s, B, C, D, E, F, G, H, h, i int32
	var I, J int32
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		goto e
	}
	h = g
	i = 0
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	m.G0 = b + 32
	return i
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
b:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if v == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130835
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= 0 {
		goto b
	}
	j = (c + 15) & -4
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130836
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x <= 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130837
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130838
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130839
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = Fn12397(m, l, n, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130840
	r = Fn12397(m, p, q, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130841
	d = Fn22911(m, 82999752)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130842
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(d-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	h = F
	i = d
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130843
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32((c+15)&-4)))
	h = g
	i = H
	goto c
a:
	return 0
}
func Fn10849(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) {
	a := m.M
	var i, j, b, k, l, n, o, f, p, c, q, r, s, t, e, u int32
	var d, v, w, x, y, g, z, A, B, C, D, E, F, G int32
	var h int64
	var H float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 557353611034628
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129770
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+184))
	f = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129771
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn10743(m, l0, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129772
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129773
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+152))
	e = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129774
	d = Fn22911(m, 83039216)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129775
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129776
	H = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(l3, base.F64_mul(H, float64(-0.5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(l2, float64(5))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129777
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	g = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 129778
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+148))
	m.T0[D].(func(*base.Module, int32, int32))(m, c, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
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
func Fn10855(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, j, k, l, u, n, v, f, w, o, d, x, y, z int32
	var A, B, C, c, D, g, E, e, p, F, G, H, h, I, J, i int32
	var K, L, N, O, P, q, r int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if k != 0 {
		q = j
		r = k
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130799
	l = Fn11047(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130800
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	n = Fn11679(m, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130802
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	w = 0
	o = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if f == w {
		goto c
	}
	d = Fn11762(m, f, n, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130803
	if d != 0 {
		goto f
	}
	c = 0
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if D != 0 {
		i = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130804
	g = Fn11047(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130805
	if c == 0 {
		goto c
	}
	e = c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130806
	p = Fn11798(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	G = Fn11741(m, g, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		i = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130808
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn11789(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130805
	if h != 0 {
		e = h
		goto g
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
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return r
a:
	return 0
e:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = base.I32_div_s(l0-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = P
	r = i
	goto b
f:
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-5067) < 2 {
		c = d
		goto d
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto d
}
func Fn11104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, q, r, s, g, c, t, u, h, d, v, i int32
	var w, x, y, j, z, k, A, B, C, D, e, E, l, F, G, H int32
	var I, J, K, L int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 102504
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	q = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if q&1 != 0 {
		goto c
	}
	Fn18259(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102506
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if f == s {
		goto b
	}
	c = Fn10747(m, f, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102507
	u = 0
	h = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102508
	d = Fn17681(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102510
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+100))
	j = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102511
	k = Fn18269(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 102512
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102513
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+192))
	e = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102515
	if e == l {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+192))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = K
		m.G0 = b + 32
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
}
func Fn11473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, n, b, o, p, q, r, s, t, e, u, v, w, x, y, c int32
	var i, z, A, d, j, f, g, B, k, l, C, D, E, F, G int32
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128494
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l2 == h {
		e = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 == 460 {
		e = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128495
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l3 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-1) < 2 {
		c = l3
		goto e
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128496
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto f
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128497
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128498
	z = Fn1709(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if z != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128499
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == j {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128501
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	l = f
h:
	Fn10901(m, l, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128506
	D = Fn8460(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	m.G0 = b + 32
	return D
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128496
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128497
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128503
	if d == 0 {
		goto b
	}
	g = Fn10750(m, d, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128505
	if g == k {
		goto b
	}
	l = g
	goto h
}
func Fn11607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, c, q, r, s, e, t, g int32
	var d, u, v, w, h, x, y, z, A, B, C, D, E, F, G, H int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128040
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == f {
		c = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-6021) < 8 {
		c = l2
		goto c
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128041
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128043
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
d:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if base.B2i32(uint32(s+-7049) < 2) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128043
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	g = l3
f:
	d = Fn10682(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128044
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128045
	v = Fn10685(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128046
	h = Fn10686(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128047
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128048
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+164))
	m.T0[A].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128045
	C = Fn10685(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128049
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	E = Fn8460(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 32
	return E
e:
	e = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128043
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	g = e
	goto f
}
func Fn11610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, p, c, q, r, s, e, t, g int32
	var d, u, v, w, h, x, y, z, A, B, C, D, E, F, G, H int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128136
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l2 == f {
		c = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-6021) < 8 {
		c = l2
		goto c
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128137
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128139
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
d:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if base.B2i32(uint32(s+-7049) < 2) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128139
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	g = l3
f:
	d = Fn10682(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128140
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128141
	v = Fn10685(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128142
	h = Fn10686(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128143
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128144
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+164))
	m.T0[A].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128141
	C = Fn10685(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128145
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	E = Fn8460(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 32
	return E
e:
	e = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128139
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	g = e
	goto f
}
func Fn11634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, k, b, l, e, n, h, o, p, q, f, r, s, t, u, v int32
	var c, w, x, y, z, A, d, i, B, C, D, E, F, G, H, I int32
	var J, K, j, L, N int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127695
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127696
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = Fn10774(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127697
	h = Fn11775(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127699
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if e == 0 {
		goto b
	}
	p = Fn2927(m, e, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if p != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127700
	f = 0
	if l2 == f {
		c = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-6021) < 8 {
		c = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127701
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		d = f
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 3960 {
		d = l3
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = Fn11777(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127704
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if c == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+192))
	m.T0[E].(func(*base.Module, int32, int32))(m, c, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 127705
	G = Fn8460(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = G
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = L
	m.G0 = b + 32
	return j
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 127706
	I = *(*int32)(unsafe.Add(a, _consts[72]))
	J = Fn8458(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = J
	goto f
}
func Fn11874(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, u, f, c, v, w, x, e, y, z, i int32
	var A, B, j, k, C, l, D, g, h, n, E, F, o, G, H, I int32
	var J, K, L, N int32
	var p int64
	_, _ = q, H
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 190949951012868
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	d = Fn22911(m, 83034216)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44460
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11875(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44462
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44463
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44464
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(w < x) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44465
	e = Fn3478(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44466
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44468
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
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
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = L
	m.G0 = b + 32
	return d
e:
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(i+A<<3)+16))
	if uint32(B+-1559) < 4294967284 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44468
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	g = e
	h = j
	n = i
g:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(n+E<<3)+104))
	o = m.T0[F].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44470
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if h == 0 {
		goto b
	}
	H = Fn3413(m, h, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44464
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if J < K {
		goto d
	}
	goto c
f:
	k = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44468
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if k == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	g = k
	h = l
	n = D
	goto g
}
func Fn11931(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, d, w, x, g, h, c, y, e, z, A, B, C int32
	var D, E, i, j, f, F, n, G, o, H, k, I, J, K, p, q int32
	var r, L, s, N, O, P, l, Q, R int32
	_, _ = t, O
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 12998
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	d = Fn22911(m, 83033704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12999
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn11866(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13000
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = g
	c = 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if y <= c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13001
	e = Fn3618(m, h, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13002
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto f
	}
	i = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13004
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	f = Fn3618(m, j, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13007
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	o = G << 3
	H = *(*int32)(unsafe.Add(a, uint32(n+o)+16))
	if 4294967283 < uint32(H+-1559) {
		p = f
		q = n
		r = o
		goto g
	}
	k = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	p = k
	q = K
	r = J << 3
g:
	L = *(*int32)(unsafe.Add(a, uint32(q+r)+104))
	s = m.T0[L].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13008
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	O = Fn11869(m, d, i, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13000
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l != 0 {
		h = l
		c = c + 1
		goto d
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
a:
	return 0
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = R
	m.G0 = b + 32
	return d
f:
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-1) < 2 {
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
func Fn12092(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 379267087073280
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[73]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = c | 1
	Fn12093(m)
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
func Fn12093(m *base.Module) {
	a := m.M
	var k, l, b, n, c, o, p, f, q, r, d, s, e, t, g, u int32
	var v, h, i, j, w, x, y, z int32
	_, _ = k, y
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 88312
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 83042416)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88313
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn12092(m, c, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 88314
	q = *(*int32)(unsafe.Add(a, _consts[75]))
	r = *(*int32)(unsafe.Add(a, _consts[76]))
	d = Fn5117(m, q, r, 1, 3, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88315
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn5127(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88316
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = Fn5133(m, d, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88317
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	h = 0
	i = -1
	j = Fn5102(m, v, h, g, h, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88318
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn5103(m, d, e)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = 0
		*(*int32)(unsafe.Add(a, _consts[78])) = j
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = z
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, i, g, d, v, j, w, x, y, k, z int32
	var A, B, l, h, e, C, n, D, E, F, o, G, p, f, H, I int32
	var J, K, L, N, c, O, P int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, _consts[79]))
	if l2 != t {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93581
	u = 0
	i = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == u {
		goto b
	}
	d = Fn3826(m, g, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93582
	if d == j {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967281 < uint32(y+-2183) {
		c = d
		goto c
	}
	k = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, _consts[71]))
	if l2 != A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93584
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == B {
		goto b
	}
	e = Fn3826(m, h, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93585
	if e == n {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967281 < uint32(F+-2183) {
		c = e
		goto c
	}
	o = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o != 0 {
		c = o
		goto c
	}
e:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93586
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93587
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = Fn17681(m, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93589
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+100))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = L
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	m.G0 = b + 32
	return c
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
func Fn12792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, d, c, s, t, u, i, v, j, w int32
	var k, e, f, x, y, z, g, A, B, C, D, h, E, F, G, H int32
	_, _ = l, y
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185104
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if p&1 != 0 {
		goto c
	}
	Fn12793(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185106
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == r {
		goto b
	}
	c = Fn15345(m, d, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185107
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185108
	t = Fn15346(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185109
	i = Fn15347(m, c, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185110
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn21098(m, i, -1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185111
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if l4 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185112
	e = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn22911(m, 83066240)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_s(j)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if e == 0 {
		goto b
	}
	y = Fn3413(m, e, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185115
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn15347(m, c, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185117
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	B = Fn1709(m, g)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = D
		m.G0 = b + 32
		return B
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185118
	h = Fn22911(m, 82587408)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185119
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1610(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185120
	Fn22925(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13201(m *base.Module, l0 int32) {
	a := m.M
	var k, o, b, p, e, q, d, r, s, t, u, v, c, l, w, x int32
	var y, z, A, B, C, n, D, f, E, F, G, H, I, J int32
	var g, h, i, j, K, L, N, O float64
	var P, Q int64
	k = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103696
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	e = Fn12956(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103697
	if d == 0 {
		c = k
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-5919) {
		c = d
		goto e
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
e:
	g = *(*float64)(unsafe.Add(a, uint32(e)+16))
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103698
	if c == l {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(e)+32))
	j = *(*float64)(unsafe.Add(a, uint32(e)+24))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if w == 0 {
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.F64_ne(h, K) != 0 {
		goto b
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_ne(g, L) != 0 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_ne(j, N) != 0 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)+64))
	if base.F64_eq(i, O) != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103699
	P = Fn19240(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn25064(m, P, h, g, j, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = j
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = h
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(z)
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 32
	return
a:
	return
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103701
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-5919) {
		f = d
		goto g
	}
	n = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	f = n
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if E == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103702
	Q = Fn19240(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn25065(m, Q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(H)
	goto d
}
func Fn13236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, c, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, d, R int32
	_, _, _, _ = G, I, K, N
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		d = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 107064
	h = Fn1709(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 7 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107065
	j = Fn1702(m, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 35 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107066
	l = Fn1702(m, l1, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107067
	o = Fn1702(m, l1, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l != o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107068
	q = Fn1702(m, l1, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107069
	s = Fn1702(m, l1, 4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if q != s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107070
	u = Fn1702(m, l1, 5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107071
	w = Fn1702(m, l1, 6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if u != w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107072
	y = Fn1702(m, l1, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107073
	A = Fn1702(m, l1, 3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107074
	C = Fn1702(m, l1, 5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107075
	c = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107076
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107077
	G = Fn1586(m, c, 35)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107078
	I = Fn1586(m, c, y)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107079
	K = Fn1586(m, c, A)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107080
	N = Fn1586(m, c, C)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 107081
	P = Fn1573(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = R
	m.G0 = b + 32
	return d
b:
	d = l1
	goto c
a:
	return 0
}
func Fn13354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, c, p, q, r, s, t, u, v int32
	var w, x, e, y, z, A, B, C, f, D, E, F, G, g, H, I int32
	var J, K, L, N, O, P, Q int32
	var h int64
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 109448651603973
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn17795(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25484
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	n = Fn25510(m, 83097432)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn22907(m, n, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25486
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+184))
	e = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25487
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+188))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+144))
	g = m.T0[G].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25489
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+100))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25490
	O = Fn12901(m, d, e, f, g, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = Q
	m.G0 = b + 48
	return O
}
func Fn13531(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, d, r, e, s, t, f, u, g int32
	var v, w, h, x, i, y, z, j, A, B, C, D, E, F, G int32
	var H, I, J, K float64
	_ = B
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179613
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	H = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	J = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	K = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179614
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179615
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	d = Fn1572(m, c, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179617
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1982(m, d, H)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[85]))
	f = Fn1572(m, e, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1982(m, f, I)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179623
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[86]))
	h = Fn1572(m, g, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179625
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1982(m, h, J)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[87]))
	j = Fn1572(m, i, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	B = Fn1982(m, j, K)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179630
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = F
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
func Fn13674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var r, K, c, L, j, f, N, O, P, g, Q, s, R, t, a, u int32
	var d, v, w, x, k, l, n, y, o, S, T, U, z, A, B, V int32
	var h, W, X, Y, p, Z, aa, ab, ac int32
	var C, D, e, E, ad, i, F, G, q, H, I, J float64
	r = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = r
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 445899209703426
	L = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, _consts[1])) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = L
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = j
	if j == r {
		goto b
	}
	f = Fn3477(m, j)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 103820
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 103821
	O = *(*int32)(unsafe.Add(b, uint32(f)+8))
	P = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if O < P {
		goto e
	}
	C = float64(0)
	I = C
	J = C
f:
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 103827
	p = Fn22911(m, 83101624)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 103828
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = p
	Fn13485(m, p, J, I)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[1])) = ab
	m.G0 = c + 32
	return p
b:
	Fn22909(m)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	D = float64(0)
	e = D
	E = D
g:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 103822
	g = Fn3478(m, f)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 103825
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = g
	if g == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[7]))
	R = *(*int32)(unsafe.Add(b, uint32(g)))
	t = R << 3
	a = *(*int32)(unsafe.Add(b, uint32(s+t)+16))
	u = -28
	d = -2
	v = -4
	w = -42
	x = -12
	k = -14
	l = -22
	n = -10
	y = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(u))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(v)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(d)))&base.B2i32(uint32(a&-9+-5717) < uint32(d))&(base.B2i32(uint32(a+-5771) < uint32(w))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(x)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(k)))&(base.B2i32(uint32(a+-6901) < uint32(l))&base.B2i32(uint32(a+-6915) < uint32(n)))&(base.B2i32(uint32(a+-6925) < uint32(d))&base.B2i32(uint32(a+-6955) < uint32(u)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(d)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(n)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(y)))&(base.B2i32(uint32(a+-7377) < uint32(x))&base.B2i32(uint32(a+-7391) < uint32(v)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(n)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(l)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(w)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7741) < uint32(l)))&(base.B2i32(uint32(a+-7797) < uint32(y))&base.B2i32(uint32(a+-7813) < uint32(k)))&(base.B2i32(uint32(a+-7817) < uint32(d))&base.B2i32(uint32(a+-7833) < uint32(k)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		z = g
		A = s
		B = t
		goto h
	}
	o = Fn25607(m)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(o)))
	U = *(*int32)(unsafe.Add(b, _consts[7]))
	z = o
	A = U
	B = T << 3
h:
	V = *(*int32)(unsafe.Add(b, uint32(A+B)+152))
	h = m.T0[V].(func(*base.Module, int32, int32) int32)(m, z, l1)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 103826
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = h
	if h == 0 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(b, uint32(h)+8))
	i = *(*float64)(unsafe.Add(b, uint32(h)+16))
	if base.F64_ne(e, e) != 0 {
		G = e
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto c
	}
	q = i
i:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 103821
	H = base.F64_add(E, ad)
	X = *(*int32)(unsafe.Add(b, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if X < Y {
		e = q
		E = H
		goto g
	}
	I = q
	J = H
	goto f
d:
	q = G
	goto i
c:
	if base.F64_ge(e, i) != 0 {
		goto j
	}
	F = i
k:
	G = F
	goto d
j:
	F = e
	goto k
}
func Fn13736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, y, h, z, d, A, B, C, e, D, E, F, k, l int32
	var G, n, f, H, I, J, i, K, L, N, O int32
	var o, p, c, q, P, g, r, s, j, t, u, v float64
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 45617
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	h = Fn13735(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45619
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45620
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45621
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B < C {
		goto e
	}
	o = float64(0)
	u = o
	v = o
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 45627
	i = Fn22911(m, 83101624)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45628
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn13485(m, i, u, v)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = N
		m.G0 = b + 32
		return i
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
e:
	p = float64(0)
	c = p
	q = p
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45622
	e = Fn3478(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45625
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(k+-1928) < 4294967224 {
		goto h
	}
	if 67 < uint32(k+-1858) {
		n = e
		goto i
	}
h:
	l = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = l
i:
	f = Fn13616(m, n, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45626
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(f)+16))
	g = *(*float64)(unsafe.Add(a, uint32(f)+8))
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
	j = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45621
	t = base.F64_add(q, P)
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I < J {
		c = j
		q = t
		goto g
	}
	u = j
	v = t
	goto f
d:
	j = s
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
func Fn13881(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var j, l, b, n, e, o, d, p, c, q, r, s, f, g, h, t int32
	var u, v, w, k, x, i, y, z, A, B, C, D, E int32
	var F, G float64
	j = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 92394
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == j {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = Fn22907(m, 82492040, o<<1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92396
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn3477(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92397
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92398
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(r < s) == 0 {
		goto c
	}
	f = (d + 19) & -8
	g = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92399
	h = Fn3478(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92400
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92401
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
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = C
	m.G0 = b + 32
	return d
f:
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-4655) < 4294967294 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92401
	i = h
h:
	F = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92402
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y <= g {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_add(l1, F)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92403
	G = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z <= g+1 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(f+8))) = base.F64_add(l2, G)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92398
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < B {
		f = f + 16
		g = g + 2
		goto e
	}
	goto c
g:
	k = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92401
	if k == 0 {
		goto b
	}
	i = k
	goto h
}
func Fn14057(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, c, u, v, w, x, y, z, g, A, B int32
	var C, d, D, h, i, E, F, j, k, l, G, H, I, e, n, o int32
	var J, K int32
	var f int64
	_, _ = p, F
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 436965677727750
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = Fn25510(m, 82575928)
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101740
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = Fn3469(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101741
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	B = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if B&1 != 0 {
		goto b
	}
	Fn13669(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101742
	d = Fn22911(m, 83110488)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101743
	h = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = Fn13438(m, 14)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101744
	F = 0
	j = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = Fn13358(m, i, h, k, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101745
	H = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if H&1 != 0 {
		goto c
	}
	Fn12398(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101746
	e = 0
	n = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	o = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn13658(m, d, g, l, o, e, e, n, e)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = K
		m.G0 = b + 48
		return d
	}
a:
	return 0
}
func Fn14062(m *base.Module, l0 int32) {
	a := m.M
	var q, r, b, i, g, h, c, j, s, t, u, v, d, w, k, l int32
	var x, y, z, A, e, B, n, C, D, E, F, f, G, o, H, I int32
	var J, K, L, p, N int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g == q {
		p = i
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210095
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	j = Fn12394(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210097
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+192))
	d = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210099
	if h == k {
		goto b
	}
	l = Fn12321(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210101
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+192))
	e = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210102
	n = Fn12180(m, float64(0))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210104
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+192))
	f = m.T0[F].(func(*base.Module, int32, int32) int32)(m, e, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210106
	if f == o {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+120))
	m.T0[J].(func(*base.Module, int32, int32))(m, f, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	p = L
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = p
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
func Fn14200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, w, b, x, h, i, d, y, z, A, e, B, C, D, E, n int32
	var F, o, f, G, H, I, j, J, K, L, N int32
	var p, c, q, O, g, r, s, k, t, u, v float64
	l = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 530243777462274
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123459
	i = *(*int32)(unsafe.Add(a, uint32(h)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	d = Fn3477(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123460
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123461
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z < A {
		goto e
	}
	u = float64(10)
	v = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 123467
	j = Fn22911(m, 83101624)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123468
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn13485(m, j, u, v)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = L
	m.G0 = b + 32
	return j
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
e:
	p = float64(0)
	c = p
	q = p
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123462
	e = Fn3478(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123465
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if E&-2 == 1896 {
		o = e
		goto h
	}
	n = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
h:
	f = Fn13616(m, o, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(f)+16))
	g = *(*float64)(unsafe.Add(a, uint32(f)+8))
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
	k = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123461
	t = base.F64_add(q, O)
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H < I {
		c = k
		q = t
		goto g
	}
	u = base.F64_add(k, float64(10))
	v = t
	goto f
d:
	k = s
	goto i
c:
	if base.F64_ge(c, g) != 0 {
		goto j
	}
	r = g
k:
	s = r
	goto d
j:
	r = c
	goto k
}
func Fn14214(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, d, r, e, s, t, f, u, g int32
	var v, w, h, x, i, y, z, j, A, B, C, D, E, F, G int32
	var H, I, J, K float64
	_ = B
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182827
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	H = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	J = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	K = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182828
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182829
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	d = Fn1572(m, c, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182831
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1982(m, d, H)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182833
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[96]))
	f = Fn1572(m, e, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182835
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1982(m, f, I)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182837
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[97]))
	h = Fn1572(m, g, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182839
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1982(m, h, J)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182841
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[98]))
	j = Fn1572(m, i, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182843
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	B = Fn1982(m, j, K)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182844
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = F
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
func Fn14278(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var g, p, b, q, d, r, s, t, c, u, v, w, x, y, z, A int32
	var B, C, e, D, h, E, F, i, G, H, j, k, f, I, J, K int32
	var L, N, O int32
	var l, P, n, o float64
	g = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 435007172640770
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+224))
	c = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101284
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101285
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+108))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	o = float64(0)
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = N
	m.G0 = b + 32
	return base.F64_mul(base.F64_mul(l1, float64(10)), o)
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
	return float64(0)
c:
	l = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101286
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+104))
	e = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101288
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(h+E<<3)+16))
	if 4294967293 < uint32(F+-5023) {
		j = e
		k = h
		goto f
	}
	i = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	j = i
	k = H
f:
	f = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101289
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101285
	n = base.F64_add(l, P)
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(k+I<<3)+108))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		l = n
		goto e
	}
	o = n
	goto d
}
func Fn14634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, d, q, r, s, t, u, v, w, f, c, x, y int32
	var z, g, A, B, e, C, D, E, F, i, G, j, h, H, k, I int32
	var J, K, L, N int32
	var l int64
	_, _, _ = n, r, A
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 42167988912132
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	d = Fn22911(m, 83155408)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9819
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 180693569110016
	t = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn14610(m, d, l1, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9821
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == v {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9822
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9823
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y < z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9825
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	A = Fn3413(m, g, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = L
	m.G0 = b + 48
	return
a:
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
c:
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9826
	e = Fn3478(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9829
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967293 < uint32(F+-3087) {
		j = e
		goto g
	}
	i = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
g:
	h = Fn14623(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9830
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	k = Fn14623(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9832
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if h == 0 {
		goto b
	}
	J = Fn1714(m, h, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn14915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, p, q, f, r, c, s, e, t, u, v, w int32
	var g, x, y, d, z, A, B, C, h, D, E, F, G int32
	var i int64
	var j, H, I float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 530321086873604
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123476
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+184))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123477
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn14913(m, l0, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123478
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn22911(m, 83168800)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123479
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+184))
	g = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123480
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn14914(m, e, l0, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123481
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83039216)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123482
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123483
	j = float64(5)
	H = *(*float64)(unsafe.Add(a, uint32(c)+24))
	I = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_sub(j, I)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_sub(j, H)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123484
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+192))
	h = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123485
	Fn14916(m, e, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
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
func Fn14917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, g, c, p, e, q, h, f, r, i, s, t, u int32
	var j, v, w, x, y, d, z, k, A, B, C, D, E, F, G, H int32
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 665578196959235
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	g = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if l2 == l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154968
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	c = Fn17681(m, l2, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154970
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 695711687507969
	if f == q {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154972
	i = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	j = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 154973
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154974
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	d = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154975
	k = Fn18269(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154977
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+192))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 48
	return E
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
b:
	return 0
}
func Fn15326(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, c, o, e, p, q, i, r, s, t, f, u, v int32
	var w, x, y, z, g, d, A, B, C, D, E, j, F, h, G, H int32
	var I, J, K int32
	_, _, _ = k, D, H
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9833
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 83188576)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9834
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn22911(m, 83188832)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9835
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn15327(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9836
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	f = Fn22911(m, 82673568)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9837
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn4057(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9838
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9839
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9840
	C = *(*int32)(unsafe.Add(a, _consts[100]))
	D = Fn1572(m, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9841
	j = Fn1573(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9842
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9844
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[101]))
	H = Fn4068(m, h, G, j)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = J
		m.G0 = b + 32
		return c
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
func Fn15328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, b, q, g, h, r, c, s, t, d, u, e, i, v, w int32
	var x, y, z, j, f, A, B, C, D, E, k, F, l, G, H, I int32
	var J int32
	var n int64
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 42288247996421
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == o {
		goto b
	}
	h = Fn4071(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9848
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	c = Fn4085(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9849
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9850
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(t != 0) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9852
	d = Fn4097(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9853
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9854
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	i = 0
	if e == i {
		j = i
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-1) < 2 {
		j = e
		goto c
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9855
	if f == 0 {
		k = i
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-1775) < 2 {
		k = f
		goto d
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = D
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9857
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l1 == F {
		goto b
	}
	Fn19759(m, l1, j, k, l, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9850
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H != 0 {
		goto f
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 48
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
func Fn15342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, b, l, n, c, o, p, q, d, r, s, t, u, v, w int32
	var x, y, e, h, z, A, B, f, C, D, i, E, F, G, g, H int32
	var I, J int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l2 != 0 {
		c = l2
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[103]))
	c = n
c:
	if l1 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if q&-2 == 2270 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22076
	d = Fn22911(m, 82573992)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22077
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1634(m, d, l1, 1024)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = d
b:
	h = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22079
	f = Fn22911(m, 83436392)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22080
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn21071(m, f, c, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 22081
	g = Fn22911(m, 83191336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22082
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn21080(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22078
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(v+t<<3)+16))
	if w&-2 == 2270 {
		e = l1
		goto b
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto b
	}
a:
	return
}
func Fn15655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, h, l, c, n, o, f, p, q, d, r, s, t, e int32
	var u, v, w, x, g, y, z, A, B, C, i, D, E, F int32
	_, _ = v, B
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l1 < j {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l <= l1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81493
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81494
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= l1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	m.G0 = b + 32
	return o
e:
	B = Fn1626(m, g, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn1573(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81505
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1605(m, f, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81506
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 81495
	f = Fn22911(m, 82571680)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81496
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81497
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81498
	t = *(*int32)(unsafe.Add(a, _consts[104]))
	e = Fn1572(m, d, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81499
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81500
	v = Fn1626(m, e, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81501
	x = *(*int32)(unsafe.Add(a, _consts[105]))
	g = Fn1572(m, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81503
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto e
	}
	goto b
a:
	return 0
}
func Fn15710(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, i, j, k, l, c, n, o, p, q, r, s, g, t int32
	var u, v, w, x, y, z, d, A, B, C, D, e, E, F, G, H int32
	_, _ = p, v
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 682079461310466
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158810
	j = Fn21045(m, l0, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 92 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158811
	Fn21047(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158812
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158813
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158814
	p = Fn1586(m, c, 92)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158815
	r = Fn21045(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158819
	g = Fn21045(m, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158820
	Fn21047(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158821
	v = Fn1586(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 125 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158822
	x = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = z
	m.G0 = b + 32
	return x
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158816
	e = Fn22911(m, 83205520)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158817
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	F = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn1605(m, e, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158818
	Fn22925(m, e)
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
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158823
	d = Fn22911(m, 82587408)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158824
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158825
	Fn22925(m, d)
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
func Fn15711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, b, k, l, n, o, c, p, q, r, s, g, h, t, u int32
	var v, w, i, x, y, z, d, A, B, C, D, e, E, F, G, H int32
	_, _ = r, u
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 682152475754498
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158827
	l = Fn21045(m, l0, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 92 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158828
	Fn21047(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158829
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158830
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158831
	r = Fn1586(m, c, 92)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l1 < 1 {
		goto d
	}
	g = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158832
	h = Fn21045(m, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158836
	u = Fn1586(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158837
	Fn21047(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = g + -1
	if i != 0 {
		g = i
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158838
	x = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = z
	m.G0 = b + 32
	return x
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158833
	e = Fn22911(m, 83205520)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158834
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	F = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn1605(m, e, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158835
	Fn22925(m, e)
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
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 158839
	d = Fn22911(m, 82587408)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158840
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 158841
	Fn22925(m, d)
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
func Fn16063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, c, p, q, r, f, s, t, u, v int32
	var h, w, g, x, e, y, z, A, B, C, D, E, F, G, H, I int32
	var J int32
	var i int64
	_, _ = j, D
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 527138516107268
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d = Fn22911(m, 82646704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122735
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122737
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	if l1 == 0 {
		goto b
	}
	c = Fn3477(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 122738
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122739
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122740
	f = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122742
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 4984 {
		g = f
		goto f
	}
	h = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	g = h
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+65)))
	if x == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 122743
	e = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122744
	y = Fn5543(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	if y != A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122746
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l0 == 0 {
		goto b
	}
	B = Fn3475(m, l0, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 122747
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122748
	D = Fn3625(m, d, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122749
	Fn3622(m, d, 0, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122739
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G < H {
		goto e
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 32
	return d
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
func Fn16373(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, i, p, q, r, s, f, t, u, e, v, w, j int32
	var g, x, y, h, c, z, A, B, C, d, D, E, F, G, H, I int32
	var J, K, k, L, N int32
	_, _ = F, H
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47975
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	if i&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = i | 1
	Fn16368(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47976
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47977
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	r = Fn2171(m, l0, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47978
	f = r + 3
	t = Fn1709(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= f {
		h = f
		goto c
	}
	e = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47979
	v = Fn1702(m, l0, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v + -35
	if 28 < uint32(j) {
		goto f
	}
	if int32(1)<<(uint(j)%32)&268439553 != 0 {
		h = e
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47978
	g = e + 1
	x = Fn1709(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g < x {
		e = g
		goto e
	}
	h = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47980
	c = Fn1703(m, l0, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47981
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47982
	A = *(*int32)(unsafe.Add(a, _consts[110]))
	B = Fn1952(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		k = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47983
	d = Fn22911(m, 82569200)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47984
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47985
	F = Fn1586(m, d, 47)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47986
	H = Fn1572(m, d, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47987
	J = Fn1573(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = J
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = L
	m.G0 = b + 32
	return k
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
}
func Fn16424(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, c, r, f, s, g, t, u, v, h, w, x, y int32
	var d, z, i, A, B, j, C, D, E, e, F, k, G, l, n, H int32
	var I, J int32
	_, _ = o, v
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104677
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	c = Fn22911(m, 83043768)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104678
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn12127(m, c, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104679
	g = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn12130(m, c, g, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104680
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+184))
	d = m.T0[y].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104682
	i = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn12130(m, c, h, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104683
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	j = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+140))
	e = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104685
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn12130(m, c, j, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104686
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn12130(m, c, n, l)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = I
		m.G0 = b + 32
		return c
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
}
func Fn16739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, d, r, e, c, s, t, u, v, h int32
	var w, i, j, x, f, y, z, A, B, C, D, E, F, G, H, g int32
	var I, J int32
	_ = k
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 59555
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59556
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
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if q&-2 != 1436 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = l1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59557
	c = Fn16611(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59558
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+140))
	h = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59559
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 248103080820736
	f = Fn16613(m, e, h, j, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = A
	if f == z {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59560
	B = Fn8458(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	m.G0 = b + 48
	return g
e:
	d = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59556
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto d
	}
	e = d
	goto f
a:
	return 0
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 59562
	F = *(*int32)(unsafe.Add(a, _consts[117]))
	G = Fn8458(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 59561
	D = Fn8460(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = D
	goto b
}
func Fn17178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, d, t, u, v, w, i, x, f, y, j, g, z int32
	var e, A, B, C, h, D, E, k, l, n, o, p, F, G, H, I int32
	var c float64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 640693156446211
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == q {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+100))
	m.T0[v].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 149174
	i = Fn17176(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149175
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149176
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = Fn7887(m, l1, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149178
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	j = 2
	g = Fn7860(m, f, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149180
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+136))
	h = m.T0[C].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	c = Fn15477(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto c
	}
	n = base.I32_trunc_sat_f64_s(c)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149183
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn7812(m, l1, n+2, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149185
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if g == 0 {
		goto b
	}
	Fn7844(m, g, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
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
c:
	if base.F64_gt(c, float64(0)) != 0 {
		goto e
	}
	k = -2147483648
f:
	if base.F64_ne(c, c) != 0 {
		goto g
	}
	l = k
h:
	n = l
	goto d
e:
	k = 2147483647
	goto f
g:
	l = 0
	goto h
}
func Fn17223(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var l, n, b, o, d, p, q, r, s, c, t, u, v, w, x, y int32
	var z, A, B, e, C, D, E, F, g, G, h, f, H, I, J, K int32
	var L, N, O, P int32
	var i, Q, j, k float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 150980
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	d = Fn17254(m, l0, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150982
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+224))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 150983
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150984
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+108))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	k = float64(0)
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	m.G0 = b + 32
	return k
a:
	return float64(0)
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
c:
	i = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150985
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	e = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150988
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967241 < uint32(F+-6603) {
		h = e
		goto f
	}
	g = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
f:
	f = Fn16958(m, h, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150989
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 150984
	j = base.F64_add(i, Q)
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+108))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		i = j
		goto e
	}
	k = j
	goto d
}
func Fn17356(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var p, q, b, r, e, s, t, u, v, c, w, x, y, z, A, B int32
	var C, D, E, f, F, G, H, I, j, J, k, h, K, L, N, O int32
	var P, Q, R, S int32
	var d, g, l, n, i, o float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130205
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	e = Fn16992(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130207
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+224))
	c = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130208
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130209
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+108))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	o = float64(0)
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = R
	m.G0 = b + 32
	return o
a:
	return float64(0)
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
	d = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130210
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	f = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130213
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if 4294967293 < uint32(I+-6227) {
		k = f
		goto h
	}
	j = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
h:
	h = Fn17014(m, k, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130214
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(h)+16))
	if base.F64_ne(d, d) != 0 {
		n = d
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
	i = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130209
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+108))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		d = i
		goto g
	}
	o = i
	goto f
d:
	i = n
	goto i
c:
	if base.F64_ge(d, g) != 0 {
		goto j
	}
	l = g
k:
	n = l
	goto d
j:
	l = d
	goto k
}
func Fn17363(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, d, g, e, q, r, f, s, t, h, u, v, w int32
	var i, j, c, x, y, k, z, A, B, C, l, D, E, F, G, H int32
	var I, J, K int32
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 650910883643395
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151553
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151554
	q = Fn25510(m, 83283184)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = Fn22907(m, q, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(f-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(h)
	i = (f + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151555
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if g == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151556
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 83291232)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	k = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 151558
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	l = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 670818057060353
	D = Fn17365(m, c, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = J
	m.G0 = b + 48
	return c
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
}
func Fn17705(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, r, e, s, t, u, f, v, c, w, x, y, z int32
	var A, B, C, D, j, d, E, F, G, H, k, I, g, h, J, K int32
	var L, i, N, O, P, l, Q int32
	var n int64
	_, _ = o, N
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188003603447812
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, _consts[118]))
	e = Fn17676(m, l0, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43774
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	t = Fn25522(m, 83320432)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = Fn3850(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43776
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn3591(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43777
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43778
	x = Fn3592(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43779
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	z = *(*int32)(unsafe.Add(a, _consts[119]))
	A = Fn1736(m, z, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[120]))
	if A != 0 {
		goto e
	}
	j = C
f:
	i = j
g:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	P = *(*int32)(unsafe.Add(a, _consts[121]))
	m.G0 = b + 32
	if i != 0 {
		goto h
	}
	l = P
i:
	return l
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
j:
	i = g
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43780
	d = Fn3593(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43781
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43783
	goto b
e:
	j = D
	goto f
k:
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if base.B2i32(H&-2 == 632) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43783
	g = d
m:
	h = Fn2002(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43785
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	K = Fn1736(m, h, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	goto j
l:
	k = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43783
	if k == 0 {
		goto b
	}
	g = k
	goto m
h:
	l = i
	goto i
}
func Fn18222(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, s, t, u, d, h, i, e, f, j int32
	var v, w, x, y, z, A, k, B, C, D, E, g, l, F, G, H int32
	var I, J, K, L int32
	_, _, _, _, _, _ = n, t, w, z, D, G
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 143227
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143228
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143229
	s = *(*int32)(unsafe.Add(a, _consts[122]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143230
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h < 1 {
		goto c
	}
	i = h
	e = (d + 15) & -4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143231
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143233
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	j = Fn2002(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143234
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	w = Fn1723(m, c, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = *(*int32)(unsafe.Add(a, _consts[123]))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = i + -1
	if k != 0 {
		i = k
		e = e + 4
		goto d
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143236
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	C = *(*int32)(unsafe.Add(a, _consts[124]))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143238
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	l = Fn2002(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143239
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	G = Fn1723(m, c, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143240
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	I = Fn1573(m, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = K
		m.G0 = b + 32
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
}
func Fn18272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, b, n, o, p, i, q, r, j, c, s, t, u, d, v int32
	var w, x, y, f, z, e, A, B, C, D, k, E, F, G, g, H int32
	var I int32
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 46601
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = Fn18263(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46602
	i = *(*int32)(unsafe.Add(a, _consts[39]))
	if i&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = i | 1
	Fn17679(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46603
	r = 0
	j = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if l2 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46604
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = Fn17680(m, l2, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46605
	t = Fn18263(m, c, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46606
	d = Fn17681(m, c, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46608
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+108))
	f = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46609
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	e = Fn17681(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+108))
	k = m.T0[D].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46613
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if f == 0 {
		goto b
	}
	F = Fn18012(m, f, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	g = 0
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	m.G0 = b + 32
	return g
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
c:
	g = 1
	goto d
}
func Fn18340(m *base.Module) {
	a := m.M
	var j, k, b, l, d, n, o, i, p, q, r, e, s, t, u, v int32
	var w, x, f, y, z, A, B, C, D, c, E, F, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, g, T, U, V int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91649
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = Fn22911(m, 83301752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91650
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[49]))
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = base.I32_div_s(d-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[126])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91651
	e = Fn22911(m, 83301752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91652
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(e-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[128])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91653
	f = Fn22911(m, 83301752)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[129]))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[130])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91655
	c = Fn22911(m, 83301752)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91656
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, _consts[131]))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, _consts[132])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91657
	K = Fn25510(m, 83301752)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn22907(m, K, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[126]))
		Q = *(*int32)(unsafe.Add(a, _consts[2]))
		R = *(*int32)(unsafe.Add(a, _consts[3]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(O)
		g = (h + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(g))) = P
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
		*(*int32)(unsafe.Add(a, _consts[133])) = h
		T = *(*int32)(unsafe.Add(a, _consts[128]))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
		U = *(*int32)(unsafe.Add(a, _consts[130]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18655(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, f, r, g, k, s, c, t, u, v, h, w int32
	var i, x, y, j, z, d, A, B, C, D, E, F, G, H, I int32
	var l, n float64
	_, _ = B, D
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 812826855735299
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == o {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	f = Fn6893(m, e, l, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189252
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189254
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	k = Fn1568(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 189255
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189256
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189257
	v = *(*int32)(unsafe.Add(a, _consts[134]))
	h = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189259
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn1982(m, h, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189261
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[135]))
	j = Fn1572(m, i, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189263
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	d = Fn1982(m, j, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189264
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189265
	B = Fn1586(m, d, 32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189266
	D = Fn1572(m, d, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189267
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	m.G0 = b + 32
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
func Fn18901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, t, d, e, u, v, w, f, x, g, h, i, y int32
	var j, z, k, l, A, c, B, n, o, C, D, E, F, G, H, I int32
	var J, K, L int32
	var p int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 736436567408644
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn18404(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171467
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171468
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	v = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171469
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	x = 0
	g = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if f == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171471
	h = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn9364(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171473
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if g == 0 {
		goto b
	}
	j = Fn18232(m, g, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171475
	if e == k {
		goto b
	}
	l = Fn17680(m, e, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171476
	c = Fn22911(m, 83334416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171477
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171478
	o = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = base.I32_div_s(l0-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = K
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
func Fn19113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, b, l, n, o, B, C, p, f, q, c, d, e, D, E int32
	var F, G, g, H, I, r, J, K, s, h, L, N, t, O, P, Q int32
	var u, v, i, w, x, R, j, S int32
	var y, z float64
	var T int64
	k = 0
	A = m.G0
	b = A - 208
	m.G0 = b
	l = -1
	n = k
	o = k
e:
	if l == 1 {
		c = n
		d = o
		goto f
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 184
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
	f = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	q = b + 12
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	c = B
	d = b + 188
f:
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 172955
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	if e != 0 {
		goto i
	}
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = int32(m.ExcTag)
	T = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Q == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return 0
l:
	Fn95(m, s, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	m.G0 = b + 208
	return t
h:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(K)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if c != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 172958
	h = Fn22911(m, 83101624)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 172959
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	z = float64(20)
	Fn13485(m, h, z, z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = h
	goto c
i:
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+152))
	g = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 172957
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	if g != 0 {
		goto m
	}
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
m:
	y = float64(8)
	r = Fn13583(m, g, y, y)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r
	t = r
	goto c
j:
	u = int32(T)
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	w = b + 12
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x == 0 {
		goto d
	}
	if w == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R == w {
		goto n
	}
	j = 0
o:
	if j != 0 {
		goto p
	}
	Fn95(m, i, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	l = j
	n = v
	o = d
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = x
	goto o
}
func Fn19372(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, r, s, d, t, u, e, v, h, i int32
	var w, x, j, y, z, A, B, f, C, D, E, F, G, H, g, I int32
	var k, J, K, L int32
	_ = A
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18780
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	c = Fn19369(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18781
	q = Fn19335(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18782
	Fn19373(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18783
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18784
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18786
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = e
	i = v
e:
	w = Fn19317(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18787
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn19369(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == c {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18788
	A = Fn1586(m, d, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18786
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		h = f
		i = C
		goto e
	}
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
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18791
	g = Fn22911(m, 83355544)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18792
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	J = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn19355(m, g, J, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18793
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18789
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn19373(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18790
	F = Fn1573(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	m.G0 = b + 32
	return F
}
func Fn19374(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, u, d, v, w, h, x, c, i, j int32
	var y, e, z, A, k, B, f, C, l, D, E, F, g, G, H, I int32
	var J, K, n, L, N int32
	_ = z
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18795
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = Fn19369(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn19335(m, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18796
	d = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18797
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18798
	h = Fn19369(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	c = 0
	i = h
f:
	if c != 0 {
		goto g
	}
	switch i + -41 {
	case 0, 3:
		goto h
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18802
	j = Fn19375(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	switch j + -40 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18803
	z = Fn1586(m, d, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18798
	k = Fn19369(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		c = e
		i = k
		goto f
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18799
	f = Fn22911(m, 83355544)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18800
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	Fn19355(m, f, D, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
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
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = L
	m.G0 = b + 32
	return n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18807
	J = Fn19372(m, l0)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		n = J
		goto c
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18804
	g = Fn1573(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18806
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto k
	}
	H = Fn2179(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = H
	goto c
j:
	e = c + -1
	goto b
i:
	e = c + 1
	goto b
}
func Fn19519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, h, o, c, p, q, r, s, e, t, d, u, v int32
	var w, f, x, g, y, z, A, B, i, C, D, E, F, G, H int32
	var j int64
	_, _, _ = k, r, A
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 82420422410244
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	h = *(*int32)(unsafe.Add(a, _consts[139]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = h | 1
	Fn19510(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19191
	c = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19192
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn3419(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19194
	if c == 0 {
		goto b
	}
	r = Fn3413(m, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19195
	e = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19196
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	d = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19197
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19198
	w = *(*int32)(unsafe.Add(a, _consts[140]))
	f = Fn1572(m, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19202
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[141]))
	A = Fn1572(m, g, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19203
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn1573(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19204
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1721(m, e, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19205
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	E = Fn19518(m, l0, e, c, l2)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = G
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
func Fn20277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, n, b, o, p, q, r, s, c, t, u, v, w, h, x, i int32
	var e, y, z, A, B, d, C, D, E, F, j, G, k, l, H, I int32
	var J, K, L, f, N, O, P int32
	g = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14791
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l4 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14792
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	c = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l4, p)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14795
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-1777) {
		i = c
		goto c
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
c:
	e = Fn19924(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14796
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+100))
	d = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l4, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14799
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967293 < uint32(F+-1777) {
		k = d
		goto d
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
	k = j
d:
	l = Fn19924(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14801
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if e == 0 {
		goto b
	}
	I = Fn2171(m, e, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14802
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15358
	f = Fn22911(m, 83387520)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	m.G0 = b + 48
	return f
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
func Fn20362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, d, t, u, v, e, w, g, x int32
	var h, y, c, z, A, f, B, C, D, i, E, F, j, G, H int32
	var k int64
	_ = C
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 223647537037316
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52074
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52076
	d = Fn22911(m, 83387520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u + v
	j = d
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 32
	return j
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52078
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = Fn22911(m, 83387520)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52079
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	g = Fn19924(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52081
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52082
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52083
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52084
	f = Fn1572(m, c, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52086
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	C = Fn1572(m, f, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 52087
	i = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52088
	Fn19913(m, e, i)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		j = e
		goto d
	}
a:
	return 0
}
func Fn20365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, d, t, u, v, e, w, g, x int32
	var h, y, c, z, A, f, B, C, D, i, E, F, j, G, H int32
	var k int64
	_ = C
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 223720551481348
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52091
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52093
	d = Fn22911(m, 83387520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v - u
	j = d
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 32
	return j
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52095
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = Fn22911(m, 83387520)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52096
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	g = Fn19924(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52098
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52099
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52100
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52101
	f = Fn1572(m, c, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52103
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	C = Fn1572(m, f, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 52104
	i = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52105
	Fn19913(m, e, i)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		j = e
		goto d
	}
a:
	return 0
}
func Fn20383(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, e, p, q, r, c, s, h, t, u int32
	var v, w, x, y, z, A, f, B, C, D, E, i, F, g, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45718
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = Fn22911(m, 83402192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45719
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn20327(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45721
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+224))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45722
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45723
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45724
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	f = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-3725) {
		g = f
		goto e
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
	g = i
e:
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	if G == H {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45727
	Fn20332(m, d, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45723
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+108))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = Q
	m.G0 = b + 32
	return d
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
func Fn20449(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, b, k, d, e, l, n, o, c, p, i, q, r, s, t int32
	var f, u, v, w, g, x, y int32
	_ = u
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74899934674946
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto b
	}
	e = d
d:
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+136))
	c = m.T0[o].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = Fn19315(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17441
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	r = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if r&1 != 0 {
		goto f
	}
	Fn19339(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	t = *(*int32)(unsafe.Add(a, _consts[144]))
	if i == t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17442
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = y
	m.G0 = b + 32
	return c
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
	goto b
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17448
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	u = Fn3413(m, f, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17450
	Fn20398(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17439
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g != 0 {
		e = g
		goto d
	}
	goto c
	goto c
}
func Fn21385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, g, h, s, e, d, t, i, u, v int32
	var w, x, y, z, j, A, B, C, D, k, l, E, f, F, G, H int32
	var I int32
	_, _, _ = n, y, B
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 28164
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28165
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28167
	g = 28176
	h = Fn21329(m, l1, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		f = g
		goto c
	}
	e = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28168
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	d = Fn21330(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	u = *(*int32)(unsafe.Add(a, _consts[145]))
	if i == u {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28170
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	v = *(*int32)(unsafe.Add(a, _consts[146]))
	if i == v {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = 28171
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = H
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
h:
	f = g
	goto c
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = D + k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28167
	l = Fn21329(m, l1, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto e
	}
	goto h
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w < 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28172
	x = *(*int32)(unsafe.Add(a, _consts[147]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28173
	j = Fn21338(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28174
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	B = Fn1723(m, c, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28170
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto b
}
func Fn21406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, g, h, e, c, v, w, x, i, d, y int32
	var z, A, j, k, B, l, C, D, n, E, F, o, G, f, H, I int32
	var p, J, K, L, N int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if t != 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if u != 0 {
		goto d
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91067
	if l1 == g {
		goto b
	}
d:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91069
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	c = Fn3477(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91070
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91071
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(w < x) == 0 {
		o = 0
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91072
	d = Fn3478(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91075
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(j+-4547) < 4294966988 {
		goto g
	}
	if 299 < uint32(j+-4243) {
		l = d
		goto h
	}
g:
	k = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
h:
	C = Fn21407(m, l, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91071
	n = C | i
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E < F {
		i = n
		goto f
	}
	o = n
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 32
	return o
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91076
	f = Fn22911(m, 83450944)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91077
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	I = *(*int32)(unsafe.Add(a, _consts[148]))
	p = Fn21408(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91078
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	Fn1605(m, f, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91079
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, f)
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
func Fn21660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, b, v, e, w, f, c, x, n, d, h, i, y, z, j int32
	var o, A, p, B, k, q, g, l, C, r, D, s, E, F, G int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90274
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90275
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = Fn1707(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90276
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90277
	c = Fn22907(m, 82491528, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 1 <= f {
		goto d
	}
	g = 0
e:
	if g != f {
		goto f
	}
	s = c
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = E
	m.G0 = b + 32
	return s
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
	return 0
d:
	n = 0
	d = n
	h = (e + 13) & -2
	i = n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90278
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y <= i {
		goto c
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90280
	if j == 0 {
		goto b
	}
	o = Fn21503(m, j, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o&255 == 0 {
		k = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90281
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if c == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90282
	if d < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B <= d {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c+12+d))) = uint8(o)
	k = d + 1
i:
	q = i + 1
	if f != q {
		d = k
		h = h + 2
		i = q
		goto h
	}
	g = k
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90283
	l = Fn22907(m, 82491528, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90284
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	r = 0
	Fn1608(m, c, r, l, r, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = l
	goto g
}
func Fn22230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, b, n, d, o, p, f, q, r, s, t, h, u, e, v int32
	var w, g, x, y, c, z, i, A, B, C, D, E, F, j, G, H int32
	var I, J int32
	_, _, _, _, _ = k, s, A, C, E
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 200516
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200517
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200518
	f = Fn1572(m, d, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	s = Fn1572(m, f, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200521
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn1573(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 200522
	e = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200523
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200524
	g = Fn1572(m, e, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200526
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[150]))
	c = Fn1572(m, g, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200527
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200528
	i = l3 + 1
	A = Fn1626(m, c, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200529
	C = Fn1586(m, c, 32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200530
	E = Fn1572(m, c, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200531
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn1573(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200532
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn22224(m, h, j, i)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = I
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
func Fn22324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, c, q, d, r, e, s, t, g, u, h int32
	var v, w, i, x, y, j, z, A, B, C, D, E, F, G, H int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 851275402969092
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = *(*int32)(unsafe.Add(a, _consts[151]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = f | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198204
	c = Fn22911(m, 83474392)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198205
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83496800)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198206
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 83494752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198207
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198208
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198209
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn22521(m, e, l0, g, 0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198210
		h = *(*int32)(unsafe.Add(a, uint32(e)+20))
		v = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
		w = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 886180602183680
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
		i = 0
		x = *(*int32)(unsafe.Add(a, _consts[2]))
		y = *(*int32)(unsafe.Add(a, _consts[3]))
		j = 2048
		z = base.I32_div_s(d-y, j)
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
		A = *(*int32)(unsafe.Add(a, uint32(b)+32))
		*(*int32)(unsafe.Add(a, _consts[1])) = A
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = 198211
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		B = *(*int32)(unsafe.Add(a, _consts[1]))
		C = *(*int32)(unsafe.Add(a, _consts[2]))
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = base.I32_div_s(c-D, j)
		*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(i)
		*(*int32)(unsafe.Add(a, _consts[1])) = B
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
		F = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = F
		m.G0 = b + 48
		return c
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
}
func Fn22379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, c, o, e, p, q, g, r, h, d, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	var i int64
	_, _ = j, t
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197658
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, _consts[151]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = f | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197659
	c = Fn22911(m, 83481760)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197660
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197661
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197662
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197663
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22520(m, e, l0, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197664
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197665
	d = Fn22911(m, 83490600)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197666
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, d)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(d)+28)) = i
		*(*int64)(unsafe.Add(a, uint32(d)+20)) = i
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[2]))
		y = *(*int32)(unsafe.Add(a, _consts[3]))
		z = base.I32_div_s(c-y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = A
		m.G0 = b + 48
		return c
	}
a:
	return 0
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
}
func Fn22395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, h, r, s, c, d, t, u, i, e, v, f, j int32
	var k, w, l, x, y, z, g, A, B, C, D, E, F int32
	var n int64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 850459359182852
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	h = *(*int32)(unsafe.Add(a, _consts[151]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = h | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198014
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198015
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 4 {
		goto b
	}
	c = (l1 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198018
	e = Fn2054(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f <= 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198020
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if f == 2 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198021
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if uint32(f) <= 3 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198022
	Fn22230(m, j, k, l, w)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = z
		m.G0 = b + 32
		return y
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198017
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	t = Fn2052(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = t
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 198023
	g = Fn22911(m, 83492960)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198024
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	B = *(*int32)(unsafe.Add(a, _consts[152]))
	Fn1605(m, g, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198025
	Fn22925(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, g, t, d, u, e, v, w, c, h, x, i, y int32
	var j, z, A, f, k, l, n, o, B, C, D, E, F int32
	var p int64
	var G, H float64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 852250360545284
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	g = *(*int32)(unsafe.Add(a, _consts[151]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = g | 1
	Fn22516(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198431
	d = Fn22911(m, 83496032)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198432
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 83494752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198433
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198434
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= 2 {
		goto b
	}
	c = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198435
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22520(m, e, l0, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198436
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y <= 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198437
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = Fn1983(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198438
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A <= 3 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto e
	}
	k = 198439
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if f != 0 {
		goto g
	}
	l = 4
h:
	n = *(*int32)(unsafe.Add(a, uint32(c+l)))
	if f != 0 {
		goto i
	}
	o = 198440
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	H = Fn1983(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 198443
	Fn22524(m, d, i, G, H)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = D
		m.G0 = b + 32
		return d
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
e:
	k = 198441
	goto f
g:
	l = 12
	goto h
i:
	o = 198442
	goto j
}
func Fn22735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, c, q, h, r, f, s, i, t, d int32
	var u, v, e, w, x, y, z, A, B, C, D, E, g, F, G int32
	_, _ = x, z
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 194502
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194503
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	o = Fn1952(m, l1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194504
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194505
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	c = Fn1569(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194506
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194507
	h = Fn1729(m, c, 46)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h < 0 {
		g = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194508
	f = Fn1706(m, c, 0, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194510
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	i = Fn1953(m, f, 46, 47)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194511
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194512
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194513
	e = Fn1572(m, d, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194514
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194515
	x = Fn1586(m, e, 47)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194516
	z = Fn1572(m, e, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 194517
	B = Fn1573(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = F
	m.G0 = b + 32
	return g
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194518
	D = Fn1703(m, l1, 1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		g = D
		goto c
	}
a:
	return 0
}
func Fn22972(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var af, ag, b, t, k, ah, ai, aj, d, ak, p, c, al, am, an, ao int32
	var u, g, v, l, w, x, y, z, A, B, C, D, e, E, F, G int64
	var h, H, n, I, J, K, L, N, O, P, Q, R, S, T, i, U int64
	var o, V, W, X, Y, Z, aa, ab, ac, ad, j, q, ap, aq, f, r int64
	var ar, as, at, ae, au, av, aw, s int64
	af = 0
	ag = m.G0
	b = ag - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 155464931213313
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == af {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36198
	if l2 < 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ah <= l2 {
		goto a
	}
	ai = int32(*(*int16)(unsafe.Add(a, uint32((k+13)&-2+l2<<1))))
	aj = 0
	d = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36199
	if d == aj {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36200
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak <= l2 {
		goto a
	}
	p = (d+19)&-8 + l2<<3
	u = *(*int64)(unsafe.Add(a, uint32(p)))
	c = l3 - ai + 7
	g = 32
	v = int64(uint64(u) >> (uint(g) % 64))
	l = 4294967295
	w = l0 & l
	x = v * w
	y = int64(uint64(l0) >> (uint(g) % 64))
	z = u & l
	A = z * y
	B = z * w
	C = int64(uint64(B)>>(uint(g)%64)) + x&l + A&l
	D = int64(uint64(x)>>(uint(g)%64)) + v*y + int64(uint64(A)>>(uint(g)%64)) + int64(uint64(C)>>(uint(g)%64))
	if c == 0 {
		e = D
		goto e
	}
	e = D<<(uint(base.I64_extend_i32_u(c))%64) | int64(uint64(C<<32|B&4294967295)>>(uint(base.I64_extend_i32_u(0-c))%64))
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36203
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if al <= l2 {
		goto a
	}
	E = base.I64_extend_i32_u(int32(uint32(l1) >> 1))
	F = l0 + E
	G = *(*int64)(unsafe.Add(a, uint32(p)))
	h = 32
	H = int64(uint64(G) >> (uint(h) % 64))
	n = 4294967295
	I = F & n
	J = H * I
	K = int64(uint64(F) >> (uint(h) % 64))
	L = G & n
	N = L * K
	O = L * I
	P = int64(uint64(O)>>(uint(h)%64)) + J&n + N&n
	Q = int64(uint64(J)>>(uint(h)%64)) + H*K + int64(uint64(N)>>(uint(h)%64)) + int64(uint64(P)>>(uint(h)%64))
	if c == 0 {
		R = Q
		goto f
	}
	R = Q<<(uint(base.I64_extend_i32_u(c))%64) | int64(uint64(P<<32|O&4294967295)>>(uint(base.I64_extend_i32_u(0-c))%64))
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 36206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am <= l2 {
		goto a
	}
	S = l0 - E
	T = *(*int64)(unsafe.Add(a, uint32(p)))
	i = 32
	U = int64(uint64(T) >> (uint(i) % 64))
	o = 4294967295
	V = S & o
	W = U * V
	X = int64(uint64(S) >> (uint(i) % 64))
	Y = T & o
	Z = Y * X
	aa = Y * V
	ab = int64(uint64(aa)>>(uint(i)%64)) + W&o + Z&o
	ac = int64(uint64(W)>>(uint(i)%64)) + U*X + int64(uint64(Z)>>(uint(i)%64)) + int64(uint64(ab)>>(uint(i)%64))
	if c == 0 {
		ad = ac
		goto g
	}
	ad = ac<<(uint(base.I64_extend_i32_u(c))%64) | int64(uint64(ab<<32|aa&4294967295)>>(uint(base.I64_extend_i32_u(0-c))%64))
g:
	j = 1
h:
	q = j * 10
	ap = base.I64_div_u_s(e, q)
	aq = base.I64_div_u_s(ad, q)
	if uint64(aq) < uint64(ap) {
		j = q
		goto h
	}
	f = 1
i:
	r = f * 10
	ar = base.I64_div_u_s(e, r)
	as = base.I64_div_u_s(R, r)
	if uint64(ar) < uint64(as) {
		f = r
		goto i
	}
	if uint64(f) < uint64(j) {
		goto j
	}
	if uint64(j) < uint64(f) {
		goto k
	}
	at = base.I64_div_s(f, int64(2))
	ae = at + e
	au = base.I64_rem_u_s(ae, f)
	s = ae - au
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return s
a:
	Fn22930(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aw = base.I64_rem_u_s(e, j)
	s = e - aw
	goto c
k:
	av = base.I64_rem_u_s(e, f)
	s = f + e - av
	goto c
d:
	return 0
}
func Fn23203(m *base.Module) int32 {
	a := m.M
	var o, p, b, f, g, q, r, c, s, t, h, u, v, d, w, i int32
	var x, y, j, z, A, B, C, e, D, k, E, F, G, H, I, J int32
	var l, n int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = *(*int32)(unsafe.Add(a, _consts[155]))
	if g != 0 {
		l = f
		n = g
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13466
	r = *(*int32)(unsafe.Add(a, _consts[156]))
	c = Fn22908(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[156]))
	if h == t {
		goto c
	}
	base.MemoryFill(m, c, int32(0), h)
c:
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(83515056-u) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13467
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	v = *(*int32)(unsafe.Add(a, _consts[157]))
	d = Fn22908(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[157]))
	if i == 0 {
		goto d
	}
	base.MemoryFill(m, d, int32(0), i)
d:
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(82645600-x) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13468
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3393(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13469
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	C = *(*int32)(unsafe.Add(a, _consts[158]))
	e = Fn22908(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[158]))
	if k == 0 {
		goto e
	}
	base.MemoryFill(m, e, int32(0), k)
e:
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e))) = int32(uint32(82592760-E) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13470
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn2133(m, e)
	a = m.M
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, _consts[155])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = J
	n = c
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return n
a:
	return 0
}
func Fn23592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, q, g, r, s, h, c, t, i, u, v int32
	var w, j, x, d, y, z, A, B, C, D, E, k, F, e, G, H int32
	var I, J int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37026
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	f = *(*int32)(unsafe.Add(a, _consts[159]))
	if f&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = f | 1
	Fn23481(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37027
	q = *(*int32)(unsafe.Add(a, _consts[160]))
	g = 1
	Fn23484(m, q, l2, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37028
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37029
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s <= 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37030
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn24247(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37031
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37032
	i = 89435048
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	j = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j == 0 {
		e = i
		goto c
	}
	d = j
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37033
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37034
	Fn23904(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37035
	z = Fn24206(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto h
	}
	e = 89435044
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.G0 = b + 32
	return H
a:
	return 0
f:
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
d:
	e = i
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37036
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	k = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto g
	}
	goto d
	goto d
}
func Fn23595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, q, g, r, s, h, c, t, i, u, v int32
	var w, j, x, d, y, z, A, B, C, D, E, k, F, e, G, H int32
	var I, J int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37037
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	f = *(*int32)(unsafe.Add(a, _consts[159]))
	if f&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = f | 1
	Fn23481(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37038
	q = *(*int32)(unsafe.Add(a, _consts[161]))
	g = 1
	Fn23484(m, q, l2, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37039
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37040
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s <= 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37041
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn24247(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37042
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37043
	i = 89435044
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	j = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j == 0 {
		e = i
		goto c
	}
	d = j
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37044
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37045
	Fn23904(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37046
	z = Fn24206(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
	e = 89435048
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.G0 = b + 32
	return H
a:
	return 0
f:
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
d:
	e = i
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37047
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	k = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto g
	}
	goto d
	goto d
}
func Fn23833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, b, l, d, n, o, p, h, e, q, r, i, s, t, u int32
	var v, j, w, c, x, y, f, z, A, B, C, D, E, F, G int32
	_ = C
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37349
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37350
	n = *(*int32)(unsafe.Add(a, _consts[162]))
	Fn23755(m, n, l2, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37351
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37352
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p <= 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37353
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	e = Fn23737(m, d, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37354
	r = *(*int32)(unsafe.Add(a, _consts[163]))
	i = Fn23750(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37355
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	t = *(*int32)(unsafe.Add(a, _consts[164]))
	u = Fn23738(m, e, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37356
	j = Fn23746(m, base.I64_extend_i32_s(u), 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37357
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37358
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37359
	f = Fn1572(m, c, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37361
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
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
	C = Fn1572(m, f, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37362
	E = Fn1573(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	m.G0 = b + 32
	return E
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
a:
	return 0
}
func Fn24274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, c, q, r, s, t, d, u, f int32
	var v, w, x, y, z, g, A, B, C, h, D, E, e, F, G, H int32
	var I int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39546
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	if l&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39547
	o = Fn25510(m, 82575928)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = Fn22907(m, o, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39548
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = *(*int32)(unsafe.Add(a, _consts[167]))
	Fn23995(m, l3, s, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39549
	d = Fn24092(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39550
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39551
	if l2 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1 < v {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39553
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	if l3 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[166]))
	x = Fn3917(m, l3, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39555
	z = *(*int32)(unsafe.Add(a, _consts[166]))
	g = Fn4067(m, l3, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39556
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	B = Fn24206(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		e = 1
		goto c
	}
f:
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39559
	F = Fn24108(m, f, e)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = H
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39557
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	h = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39558
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	D = Fn24206(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto c
}
func Fn24344(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, t, e, i, u, f, v, c, g, w int32
	var j, x, k, y, z, A, B, C, D, h, E, l, F, G, H, I int32
	var J, d, K, L int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 31706
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = Fn24207(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	if l0 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = s + t<<3
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(i+-2497) < 4294967294 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31707
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(u+-2497) < 4294967294 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = l0
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if base.B2i32(w != 0) == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31711
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	x = *(*int32)(unsafe.Add(a, _consts[168]))
	k = Fn24478(m, j, c, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31712
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = Fn24343(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = K
	m.G0 = b + 32
	return d
d:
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31716
	I = Fn24209(m, l0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		d = I
		goto b
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31715
	G = Fn24192(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	goto b
f:
	if uint32(i+-2551) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31713
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 4294967293 < uint32(B+-2551) {
		h = l0
		goto j
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31714
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	E = *(*int32)(unsafe.Add(a, _consts[168]))
	l = Fn24477(m, h, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto b
	}
	goto c
g:
	f = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto d
	}
	c = f
	goto h
}
func Fn24443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, j, e, f, s, t, c, u, g, d, k, v, l, h int32
	var w, x, y, z, A, B, C, n, D, i, E, F, G, o, p, H int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30726
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30727
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 0 {
		goto c
	}
	if 16777216 < base.I64_extend_i32_s(f)*base.I64_extend_i32_u(l1) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30728
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = Fn25510(m, 82571160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn22907(m, s, f*l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30729
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30730
	Fn1608(m, d, 0, c, k*g, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = g + 1
	if l1 != l {
		g = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30731
	h = Fn22911(m, 83684952)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(h-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = B
	p = h
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return p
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
c:
	G = *(*int32)(unsafe.Add(a, _consts[169]))
	o = j
	p = G
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30733
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	n = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	D = *(*int32)(unsafe.Add(a, _consts[171]))
	i = Fn24163(m, n, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30735
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	Fn22925(m, i)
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
func Fn24556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, g, o, p, f, c, d, q, r, s, t, u, v int32
	var e, h, i, w, x, y, z, j, A, B, C, D, E, F, G int32
	_, _ = k, B
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39953
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = 1
	o = *(*int32)(unsafe.Add(a, _consts[172]))
	Fn24093(m, l2, g, g, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39954
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39955
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f <= 0 {
		goto c
	}
	c = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39956
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-2657) {
		e = d
		h = f
		goto e
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = t
	h = v
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39957
	if h <= 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39958
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39959
	w = Fn24467(m, e, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39960
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39961
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn23669(m, l1, 128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39962
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z <= 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39963
	Fn24454(m, e, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = C
	D = *(*int32)(unsafe.Add(a, _consts[173]))
	m.G0 = b + 32
	return D
a:
	return 0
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39957
	if f == 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39958
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	goto b
}
func Fn24656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, b, p, c, q, r, d, s, t, u, e, v, f, w, i int32
	var x, y, z, j, A, g, B, k, C, D, h, E, F, G, H int32
	var l int64
	_, _ = y, E
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 116805930582020
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l2 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27197
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27198
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	q = Fn24652(m, l1, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q&16 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 27199
	d = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27200
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn1584(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27201
	u = *(*int32)(unsafe.Add(a, _consts[174]))
	e = Fn1572(m, d, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27203
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27205
	if f == i {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[175]))
	y = Fn1572(m, f, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27206
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn1573(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27207
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	g = Fn24637(m, j, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27209
	if g == k {
		goto b
	}
	Fn22925(m, g)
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
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27210
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn24646(m, l1, c, 17)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27212
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto b
	}
	E = Fn3413(m, h, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = G
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn24713(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = b
	*(*int32)(unsafe.Add(a, _consts[177])) = b
	*(*int32)(unsafe.Add(a, _consts[178])) = b
	*(*int32)(unsafe.Add(a, _consts[179])) = b
	*(*int32)(unsafe.Add(a, _consts[180])) = b
	*(*int32)(unsafe.Add(a, _consts[181])) = b
	*(*int32)(unsafe.Add(a, _consts[182])) = b
	*(*int32)(unsafe.Add(a, _consts[183])) = b
	*(*int32)(unsafe.Add(a, _consts[184])) = b
	*(*int32)(unsafe.Add(a, _consts[185])) = b
	*(*int32)(unsafe.Add(a, _consts[186])) = b
	*(*int32)(unsafe.Add(a, _consts[187])) = b
	*(*int32)(unsafe.Add(a, _consts[188])) = b
	*(*int32)(unsafe.Add(a, _consts[189])) = b
	*(*int32)(unsafe.Add(a, _consts[190])) = b
	*(*int32)(unsafe.Add(a, _consts[191])) = b
	*(*int32)(unsafe.Add(a, _consts[192])) = b
	*(*int32)(unsafe.Add(a, _consts[193])) = b
	*(*int32)(unsafe.Add(a, _consts[194])) = b
	*(*int32)(unsafe.Add(a, _consts[195])) = b
	*(*int32)(unsafe.Add(a, _consts[196])) = b
	*(*int32)(unsafe.Add(a, _consts[197])) = b
	*(*int32)(unsafe.Add(a, _consts[198])) = b
	*(*int32)(unsafe.Add(a, _consts[199])) = b
	*(*int32)(unsafe.Add(a, _consts[200])) = b
	*(*int32)(unsafe.Add(a, _consts[201])) = b
	*(*int32)(unsafe.Add(a, _consts[202])) = b
	*(*int32)(unsafe.Add(a, _consts[203])) = b
	*(*int32)(unsafe.Add(a, _consts[204])) = b
	*(*int32)(unsafe.Add(a, _consts[205])) = b
	*(*int32)(unsafe.Add(a, _consts[206])) = b
	*(*int32)(unsafe.Add(a, _consts[207])) = b
	*(*int32)(unsafe.Add(a, _consts[208])) = b
	*(*int32)(unsafe.Add(a, _consts[209])) = b
	*(*int32)(unsafe.Add(a, _consts[210])) = b
	*(*int32)(unsafe.Add(a, _consts[211])) = b
	*(*int32)(unsafe.Add(a, _consts[212])) = b
	*(*int32)(unsafe.Add(a, _consts[213])) = b
	*(*int32)(unsafe.Add(a, _consts[214])) = b
	*(*int32)(unsafe.Add(a, _consts[170])) = b
	*(*int32)(unsafe.Add(a, _consts[215])) = b
	*(*int32)(unsafe.Add(a, _consts[216])) = b
	*(*int32)(unsafe.Add(a, _consts[217])) = b
	Fn25600(m, 83712144, 43)
	a = m.M
	return
}
func Fn25109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a5, l, aa, ab, a6, ac, ad, D, a7, f, E, t, a8, u, v, a9 int32
	var ae, af, d, ba, bb, F, b, G, ag, H, I, ah, J, ai, aj, w int32
	var ak, al, am, an, ao, ap, aq, ar, K, x, bc, as, bd, L, g, be int32
	var bf, n, at, bg, bh, bi, N, au, h, bj, av, aw, bk, o, O, p int32
	var ax, y, i, ay, bl, z, bm, az, aA, bn, aB, aC, bo, q, j, aD int32
	var aE, P, aF, aG, Q, bp, aH, A, bq, e, br, r, bs, R, c, S int32
	var aI, T, U, aJ, V, aK, aL, B, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var W, C, bt, aU, bu, X, k, bv, aV, aW, bw, s int32
	var Y, aX, aY, aZ, a0, Z, a1, a2, a3, a4 int64
	_, _, _, _ = be, bg, bi, bw
	a5 = m.G0
	l = a5 - 16
	m.G0 = l
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch aa + -46 {
	case 0:
		goto k
	case 1:
		N = l0
		goto b
	default:
	}
	if aa != 0 {
		D = l0
		goto h
	}
i:
	ad = *(*int32)(unsafe.Add(a, _consts[218]))
	if ad != 0 {
		N = ad
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, _consts[0])) = 48
	s = -1
a:
	m.G0 = l + 16
	return s
m:
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = 0
n:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aH+A))))
	if bq != 0 {
		A = A + 1
		goto n
	}
	e = A + 1
	if uint32(bp) < uint32(e) {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	aV = aH
	aW = br
p:
	bw = Fn54(m, aW, aV)
	a = m.M
	s = Q
	goto a
b:
	Fn25091(m)
	a = m.M
	au = N + -1
q:
	h = au + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bj == 47 {
		au = h
		goto q
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[219]))
	if aw == av {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, _consts[220]))
	o = av
	O = aw
	p = -1
s:
	ax = bk + O<<3
	y = *(*int32)(unsafe.Add(a, uint32(ax+-8)))
	i = Fn25635(m, y)
	a = m.M
	if p == -1 {
		goto t
	}
	if uint32(i) <= uint32(o) {
		q = o
		j = p
		goto c
	}
t:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i != 0 {
		goto u
	}
	if ay&255 != 47 {
		goto j
	}
u:
	bl = Fn25636(m, h, y, i)
	a = m.M
	if bl != 0 {
		q = o
		j = p
		goto c
	}
	if i == 0 {
		aB = ay
		goto v
	}
	z = i
w:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y+-1+z))))
	if bm != 47 {
		aA = z
		goto x
	}
	az = z + -1
	if az != 0 {
		z = az
		goto w
	}
	aA = 0
x:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(h+aA))))
	aB = bn
v:
	aC = aB & 255
	if aC == 47 {
		goto j
	}
	if aC != 0 {
		q = o
		j = p
		goto c
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	bo = *(*int32)(unsafe.Add(a, uint32(ax+-4)))
	q = i
	j = bo
c:
	aD = O + -1
	if aD != 0 {
		o = q
		O = aD
		p = j
		goto s
	}
	if j != -1 {
		goto y
	}
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 44
	Q = -1
z:
	if Q != -1 {
		goto m
	}
	s = -1
	goto a
h:
	a7 = 0
	f = *(*int32)(unsafe.Add(a, _consts[221]))
	E = *(*int32)(unsafe.Add(a, _consts[218]))
	t = a7
A:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(E+t))))
	if a8 != 0 {
		t = t + 1
		goto A
	}
	u = t + 0
	v = 0
B:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D+v))))
	if a9 != 0 {
		v = v + 1
		goto B
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E+u+-1))))
	af = base.B2i32(ae != 47)
	d = u + (v + 0) + af + 1
	ba = *(*int32)(unsafe.Add(a, _consts[222]))
	if uint32(d) <= uint32(ba) {
		n = f
		at = E
		goto C
	}
	if d != 0 {
		goto D
	}
	Fn88(m, f)
	a = m.M
	g = 0
d:
	if g == 0 {
		goto l
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[222])) = d
	*(*int32)(unsafe.Add(a, _consts[221])) = g
	bf = *(*int32)(unsafe.Add(a, _consts[218]))
	n = g
	at = bf
C:
	bg = Fn54(m, n, at)
	a = m.M
	if ae == 47 {
		goto E
	}
	bh = 47
	*(*uint16)(unsafe.Add(a, uint32(n+u))) = uint16(bh)
E:
	bi = Fn54(m, n+u+af, D)
	a = m.M
	N = n
	goto b
k:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ab == 0 {
		goto i
	}
	if ab == 47 {
		goto F
	}
	ac = 0
G:
	D = l0 + ac
	goto h
F:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if a6 == 0 {
		goto i
	}
	ac = 2
	goto G
D:
	if f == 0 {
		bb = Fn83(m, d)
		a = m.M
		g = bb
		goto d
	}
	Y = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	F = base.I32_wrap_i64(Y)
	b = int32(1) << (uint(F) % 32)
	G = int32(int64(b) + int64(d))
	ag = G + 4
	if uint32(ag) < uint32(G) {
		goto H
	}
	H = ag
I:
	if uint32(b) < uint32(H) {
		goto J
	}
	I = b
K:
	ah = f - b
	J = base.I32_wrap_i64(int64(uint64(Y) >> 5))
	ai = int32(int64(b) + int64(J))
	aj = ai + 4
	if uint32(b) < uint32(aj) {
		goto L
	}
	w = b
M:
	if 32768 < uint32(w) {
		goto N
	}
	ak = base.I32_clz(I + -1)
	if ak == 0 {
		goto e
	}
	aX = 1
	al = 32
	aY = 65535
	if base.I32_wrap_i64(aX<<(uint(base.I64_extend_i32_u(al-base.I32_clz(w+-1))&aY)%64)) != base.I32_wrap_i64(aX<<(uint(base.I64_extend_i32_u(al-ak)&aY)%64)) {
		goto e
	}
O:
	L = int32(int64(ah) + int64(b))
P:
	*(*int64)(unsafe.Add(a, uint32(L+-8))) = Y&31 | base.I64_extend_i32_u(d)<<5
	g = L
	goto d
H:
	H = -1
	goto I
J:
	I = H
	goto K
e:
	aq = Fn84(m, G, F)
	a = m.M
	if aq == 0 {
		goto Q
	}
	ar = int32(int64(aq) + int64(b))
	if uint32(d) < uint32(J) {
		goto R
	}
	K = J
S:
	if K == 0 {
		goto T
	}
	x = 0
U:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	*(*uint8)(unsafe.Add(a, uint32(ar+x))) = uint8(bc)
	as = x + 1
	if uint32(as) < uint32(K) {
		x = as
		goto U
	}
T:
	Fn86(m, ah, ai, F)
	a = m.M
	L = ar
	goto P
N:
	aZ = 1
	am = 32
	an = 65539
	ao = 16
	ap = -1
	a0 = 65535
	if base.I32_wrap_i64(aZ<<(uint(base.I64_extend_i32_u(am-base.I32_clz(int32(uint32(w+an)>>(uint(ao)%32))+ap))&a0)%64)) == base.I32_wrap_i64(aZ<<(uint(base.I64_extend_i32_u(am-base.I32_clz(int32(uint32(I+an)>>(uint(ao)%32))+ap))&a0)%64)) {
		goto O
	}
	goto e
L:
	w = aj
	goto M
Q:
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 48
	g = bd
	goto d
R:
	K = d
	goto S
y:
	aE = h + q + -1
V:
	P = aE + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aF == 47 {
		aE = P
		goto V
	}
	if aF != 0 {
		goto W
	}
	aG = 68806225
X:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aG
	Q = j
	goto z
W:
	aG = P
	goto X
o:
	if l4 == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 68
		s = -1
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e != 0 {
		goto Y
	}
	Fn88(m, r)
	a = m.M
	k = 0
f:
	if k == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 48
		s = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	bv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = bv
	aW = k
	goto p
Y:
	if r == 0 {
		bs = Fn83(m, e)
		a = m.M
		k = bs
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(r+-8)))
	R = base.I32_wrap_i64(Z)
	c = int32(1) << (uint(R) % 32)
	S = int32(int64(c) + int64(e))
	aI = S + 4
	if uint32(aI) < uint32(S) {
		goto Z
	}
	T = aI
aa:
	if uint32(c) < uint32(T) {
		goto ab
	}
	U = c
ac:
	aJ = r - c
	V = base.I32_wrap_i64(int64(uint64(Z) >> 5))
	aK = int32(int64(c) + int64(V))
	aL = aK + 4
	if uint32(c) < uint32(aL) {
		goto ad
	}
	B = c
ae:
	if 32768 < uint32(B) {
		goto af
	}
	aM = base.I32_clz(U + -1)
	if aM == 0 {
		goto g
	}
	a1 = 1
	aN = 32
	a2 = 65535
	if base.I32_wrap_i64(a1<<(uint(base.I64_extend_i32_u(aN-base.I32_clz(B+-1))&a2)%64)) != base.I32_wrap_i64(a1<<(uint(base.I64_extend_i32_u(aN-aM)&a2)%64)) {
		goto g
	}
ag:
	X = int32(int64(aJ) + int64(c))
ah:
	*(*int64)(unsafe.Add(a, uint32(X+-8))) = Z&31 | base.I64_extend_i32_u(e)<<5
	k = X
	goto f
Z:
	T = -1
	goto aa
ab:
	U = T
	goto ac
g:
	aS = Fn84(m, S, R)
	a = m.M
	if aS == 0 {
		goto ai
	}
	aT = int32(int64(aS) + int64(c))
	if uint32(e) < uint32(V) {
		goto aj
	}
	W = V
ak:
	if W == 0 {
		goto al
	}
	C = 0
am:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(r+C))))
	*(*uint8)(unsafe.Add(a, uint32(aT+C))) = uint8(bt)
	aU = C + 1
	if uint32(aU) < uint32(W) {
		C = aU
		goto am
	}
al:
	Fn86(m, aJ, aK, R)
	a = m.M
	X = aT
	goto ah
af:
	a3 = 1
	aO = 32
	aP = 65539
	aQ = 16
	aR = -1
	a4 = 65535
	if base.I32_wrap_i64(a3<<(uint(base.I64_extend_i32_u(aO-base.I32_clz(int32(uint32(B+aP)>>(uint(aQ)%32))+aR))&a4)%64)) == base.I32_wrap_i64(a3<<(uint(base.I64_extend_i32_u(aO-base.I32_clz(int32(uint32(U+aP)>>(uint(aQ)%32))+aR))&a4)%64)) {
		goto ag
	}
	goto g
ad:
	B = aL
	goto ae
ai:
	bu = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 48
	k = bu
	goto f
aj:
	W = e
	goto ak
}
func Fn25204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, c, j, h, k, i int32
	var b int64
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	if l1 != 0 {
		e = l3
	} else {
		e = d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	if l1 != 0 {
		f = l2
	} else {
		f = 10564
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if l1 != 0 {
		g = l1
	} else {
		g = 10565
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+260)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+596)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+576)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+568)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+560)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 64424509456
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 17179869195
	j = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	*(*int32)(unsafe.Add(a, uint32(l0)+588)) = j&-4096 | 16
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 63
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	h = Fn25168(m, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = h
	if h == 0 {
		i = d
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+552)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+544)) = 0
		i = 1
	}
	return i
}
func Fn25534(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var s, t, c, u, T, d, i, v, U, e, j, w, V, f, x, b int32
	var k, y, z, A, l, B, g, C, W, n, D, E, F, G, h, X int32
	var H, I, Y, J, o int32
	var K, L, N, p, O, q, P, Q, r, R, S int64
	s = -1
	if uint64(l0+-67908586878892801) < 18310926899920143615 {
		o = s
	} else {
		K = l0 + -951868800
		L = 86400
		N = base.I64_div_s(K, L)
		p = K - N*L
		O = 63
		q = p>>(uint(O)%64) + N
		P = 146097
		Q = base.I64_div_s(q, P)
		r = q - Q*P
		t = base.I32_wrap_i64(r)
		if r < 0 {
			c = t + 146097
		} else {
			c = t
		}
		u = 36524
		T = base.I32_div_u_s(c, u)
		if uint32(c+-146096) < uint32(u) {
			d = 3
		} else {
			d = T
		}
		i = d*-36524 + c
		v = 1461
		U = base.I32_div_s(i, v)
		if uint32(i+-36525) < uint32(v) {
			e = 24
		} else {
			e = U
		}
		j = e*-1461 + i
		w = 365
		V = base.I32_div_s(j, w)
		if uint32(j+-1460) < uint32(w) {
			f = 3
		} else {
			f = V
		}
		x = 31
		R = base.I64_rem_s(q+3, int64(7))
		b = f*-365 + j
		if b < x {
			g = 0
			C = b
		} else {
			k = 0
			y = x
			z = b
			for {
				A = k + 1
				l = z - y
				B = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[223]))))
				if B <= l {
					k = A
					y = B
					z = l
					continue
				}
				break
				break
			}
			g = A
			C = l
		}
		W = base.B2i32(9 < uint32(g))
		S = (r>>(uint(O)%64)+Q)*400 + base.I64_extend_i32_s(e<<2+d*100+f) + base.I64_extend_i32_u(W)
		if uint64(S+-2147483548) < 18446744069414584320 {
			o = s
		} else {
			n = 0
			if b < 306 {
				D = b + base.B2i32(f == n)&(base.B2i32(d == n)|base.B2i32(e != n)) + 59
			} else {
				D = b + -306
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D
			E = base.I32_wrap_i64(R)
			if R < 0 {
				F = E + 7
			} else {
				F = E
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = F
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = C + 1
			G = base.I32_wrap_i64(p)
			if p < 0 {
				h = G + 86400
			} else {
				h = G
			}
			X = base.I32_div_u_s(h, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(S) + 100
			H = 60
			I = base.I32_div_u_s(h, H)
			Y = base.I32_rem_u_s(I, H)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y
			if 9 < uint32(g) {
				J = -10
			} else {
				J = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = J + g
			*(*int32)(unsafe.Add(a, uint32(l1))) = h - I*60
			o = 0
		}
	}
	return o
}
func Fn25656(m *base.Module, l0 float32, l1 float32) float32 {
	var c, k, a, s, l, t, u, n, e, v, w, f, o, g, x, y int32
	var h, p, i, q, b, z, d, r, j, A, B int32
	var C, D float32
	c = base.I32_reinterpret_f32(l1)
	k = c << 1
	if k == 0 {
		goto a
	}
	if base.F32_ne(l1, l1) != 0 {
		goto a
	}
	a = base.I32_reinterpret_f32(l0)
	s = 255
	l = int32(uint32(a)>>23) & s
	if l != s {
		goto d
	}
a:
	C = base.F32_mul(l0, l1)
	return base.F32_div(C, C)
d:
	t = a << 1
	if uint32(k) < uint32(t) {
		goto e
	}
	if t == k {
		goto f
	}
	D = l0
g:
	return D
e:
	u = int32(uint32(c)>>23) & 255
	if l == 0 {
		goto h
	}
	w = a&8388607 | 8388608
	f = l
i:
	if u != 0 {
		goto j
	}
	o = c << 9
	g = 0
k:
	if o < 0 {
		goto l
	}
	x = 1
	o = o << (uint(x) % 32)
	g = g + x
	goto k
f:
	D = base.F32_mul(l0, float32(0))
	goto g
h:
	n = a << 9
	e = 0
m:
	if !(n < 0) {
		v = 1
		n = n << (uint(v) % 32)
		e = e + v
		goto m
	}
	w = a << (uint(e+1) % 32)
	f = 0 - e
	goto i
b:
	if f < h {
		goto n
	}
	p = h
o:
	i = w
	q = f
p:
	b = i - y
	if q <= h {
		goto q
	}
	if -1 < b {
		goto r
	}
	B = i
s:
	i = B << 1
	q = q + -1
	goto p
l:
	y = c << (uint(g+1) % 32)
	h = 0 - g
	goto b
j:
	y = c&8388607 | 8388608
	h = u
	goto b
n:
	p = f
	goto o
c:
	d = z
	r = p << 23
	j = p
t:
	if 8388607 < uint32(d) {
		goto u
	}
	d = d << 1
	r = r + -8388608
	j = j + -1
	goto t
v:
	if b != 0 {
		z = b
		goto c
	}
	return base.F32_mul(l0, float32(0))
r:
	if b != 0 {
		B = b
		goto s
	}
	return base.F32_mul(l0, float32(0))
q:
	if -1 < b {
		goto v
	}
	z = i
	goto c
u:
	if 0 < j {
		goto w
	}
	A = int32(uint32(d) >> (uint(1-j) % 32))
x:
	return base.F32_reinterpret_i32(A | a&-2147483648)
w:
	A = d + -8388608 | r
	goto x
}
