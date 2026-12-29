package p138

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p137"
	"math"
	"unsafe"
)

func Fn178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, o, b, p, q, c, r, d, e, f, g, s, h, t, u, i int32
	var v, j, w, k, l, x, y, z int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153986
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	Fn181(m, l0, 19)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153987
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153988
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= 0 {
		goto c
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153989
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = 19
	g = Fn182(m, l0, l1, d, f, f, d, d, l3, l2, l4, c, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	switch g + 5 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153990
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153991
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t <= 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	if u != 0 {
		l = g
		goto f
	}
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153992
	if l5 == i {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	k = v
g:
	*(*int32)(unsafe.Add(a, uint32(l5)+56)) = k
	l = -3
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return l
a:
	return 0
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
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153993
	if l5 == j {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	k = w
	goto g
}
func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, b, n, f, o, p, q, c, r, g, d, s, t, u, h int32
	var i, e, j, v, w, x, y, z int32
	_, _, _ = k, s, w
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111244
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = f | 1
	Fn503(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111245
	p = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111246
	c = Fn510(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111247
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	g = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if g < 4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111248
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111250
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	s = Fn3413(m, d, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	h = u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111252
	i = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	j = Fn556(m, l0, l1, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111254
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == 0 {
		goto b
	}
	w = Fn3621(m, e, h, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111251
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	h = g
	goto f
}
func Fn525(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var C, t, u, v int64
	var w, D, U, x, f, k, E, F, r, l, s, V, y, g, n, G int32
	var H, I, h, a, z, b, J, K, W, X, L, N, o, Y, e, O float64
	var P, i, c, A, d, Q, R, Z, aa, S, T, p, q, ab, B float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		return base.F64_add(l0, l1)
	}
	C = base.I64_reinterpret_f64(l1)
	w = base.I32_wrap_i64(int64(uint64(C) >> 32))
	D = base.I32_wrap_i64(C)
	if w+-1072693248|D != 0 {
		goto f
	}
	U = m.G0
	x = U - 16
	m.G0 = x
	t = base.I64_reinterpret_f64(l0)
	f = base.I32_wrap_i64(int64(uint64(t)>>32)) & 2147483647
	if uint32(f) < 1141899264 {
		goto g
	}
	if -1 < t {
		goto h
	}
	H = float64(-1.5707963267948966)
i:
	if base.F64_ne(l0, l0) != 0 {
		goto j
	}
	I = H
k:
	o = I
a:
	m.G0 = x + 16
	return o
f:
	F = int32(uint32(w)>>30) & 2
	u = base.I64_reinterpret_f64(l0)
	r = F | base.I32_wrap_i64(int64(uint64(u)>>63))
	l = base.I32_wrap_i64(int64(uint64(u)>>32)) & 2147483647
	if l|base.I32_wrap_i64(u) != 0 {
		goto l
	}
	switch r {
	default:
		B = l0
	case 2:
		goto m
	case 3:
		goto n
	}
e:
	return B
g:
	if 1071382527 < uint32(f) {
		goto o
	}
	if uint32(f) < 1044381696 {
		goto p
	}
	a = l0
	k = 0
b:
	z = base.F64_mul(a, a)
	b = base.F64_mul(z, z)
	J = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	K = base.F64_mul(z, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(f) <= 1071382527 {
		goto q
	}
	E = k << 3
	W = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[5])))
	X = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[6])))
	L = base.F64_sub(W, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(J, K)), X), a))
	if -1 < t {
		goto r
	}
	N = base.F64_neg(L)
s:
	o = N
	goto a
h:
	H = float64(1.5707963267948966)
	goto i
j:
	I = l0
	goto k
o:
	h = base.F64_abs(l0)
	if uint32(f) < 1072889856 {
		goto t
	}
	if 1073971200 <= uint32(f) {
		goto u
	}
	a = base.F64_div(base.F64_add(h, float64(-1.5)), base.F64_add(base.F64_mul(h, float64(1.5)), float64(1)))
	k = 2
	goto b
p:
	if 1048575 < uint32(f) {
		o = l0
		goto a
	}
	*(*float32)(unsafe.Add(j, uint32(x)+12)) = base.F32_demote_f64(l0)
	o = l0
	goto a
v:
	a = base.F64_div(base.F64_add(base.F64_add(h, h), float64(-1)), base.F64_add(h, float64(2)))
	k = 0
	goto b
u:
	a = base.F64_div(float64(-1), h)
	k = 3
	goto b
t:
	if uint32(f) < 1072037888 {
		goto v
	}
	a = base.F64_div(base.F64_add(h, float64(-1)), base.F64_add(h, float64(1)))
	k = 1
	goto b
q:
	o = base.F64_sub(a, base.F64_mul(a, base.F64_add(J, K)))
	goto a
r:
	N = L
	goto s
l:
	s = w & 2147483647
	if s|D != 0 {
		goto w
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
n:
	return float64(-3.141592653589793)
m:
	return float64(3.141592653589793)
w:
	if s != 2146435072 {
		goto x
	}
	if l == 2146435072 {
		Y = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[7])))
		return Y
	}
	ab = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[8])))
	B = ab
	goto e
x:
	if l == 2146435072 {
		goto y
	}
	if uint32(l) <= uint32(s+67108864) {
		goto z
	}
y:
	return base.F64_copysign(float64(1.5707963267948966), l0)
z:
	if F == 0 {
		goto A
	}
	if uint32(l+67108864) < uint32(s) {
		q = float64(0)
		goto B
	}
A:
	e = base.F64_abs(base.F64_div(l0, l1))
	V = m.G0
	y = V - 16
	m.G0 = y
	v = base.I64_reinterpret_f64(e)
	g = base.I32_wrap_i64(int64(uint64(v)>>32)) & 2147483647
	if uint32(g) < 1141899264 {
		goto C
	}
	if -1 < v {
		goto D
	}
	O = float64(-1.5707963267948966)
E:
	if base.F64_ne(e, e) != 0 {
		goto F
	}
	P = O
G:
	p = P
c:
	m.G0 = y + 16
	q = p
B:
	switch r {
	default:
		B = q
		goto e
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
C:
	if 1071382527 < uint32(g) {
		goto K
	}
	if uint32(g) < 1044381696 {
		goto L
	}
	c = e
	n = 0
d:
	A = base.F64_mul(c, c)
	d = base.F64_mul(A, A)
	Q = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	R = base.F64_mul(A, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(g) <= 1071382527 {
		goto M
	}
	G = n << 3
	Z = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[5])))
	aa = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[6])))
	S = base.F64_sub(Z, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(Q, R)), aa), c))
	if -1 < v {
		goto N
	}
	T = base.F64_neg(S)
O:
	p = T
	goto c
D:
	O = float64(1.5707963267948966)
	goto E
F:
	P = e
	goto G
K:
	i = base.F64_abs(e)
	if uint32(g) < 1072889856 {
		goto P
	}
	if 1073971200 <= uint32(g) {
		goto Q
	}
	c = base.F64_div(base.F64_add(i, float64(-1.5)), base.F64_add(base.F64_mul(i, float64(1.5)), float64(1)))
	n = 2
	goto d
L:
	if 1048575 < uint32(g) {
		p = e
		goto c
	}
	*(*float32)(unsafe.Add(j, uint32(y)+12)) = base.F32_demote_f64(e)
	p = e
	goto c
R:
	c = base.F64_div(base.F64_add(base.F64_add(i, i), float64(-1)), base.F64_add(i, float64(2)))
	n = 0
	goto d
Q:
	c = base.F64_div(float64(-1), i)
	n = 3
	goto d
P:
	if uint32(g) < 1072037888 {
		goto R
	}
	c = base.F64_div(base.F64_add(i, float64(-1)), base.F64_add(i, float64(1)))
	n = 1
	goto d
M:
	p = base.F64_sub(c, base.F64_mul(c, base.F64_add(Q, R)))
	goto c
N:
	T = S
	goto O
J:
	return base.F64_add(base.F64_add(q, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
I:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(q, float64(-1.2246467991473532e-16)))
H:
	return base.F64_neg(q)
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, c, d, q, r, s, g, e, t, h int32
	var u, v, w, x, y, f, z, i, A, B int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110979
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if n&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110980
	if l2 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if l1 == p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110981
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110982
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110983
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110984
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	e = Fn24989(m, l0, g, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110985
	if e == h {
		f = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if w&-2 == 5366 {
		f = e
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	i = f
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return i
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
e:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	i = z
	goto f
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, d, p, c, q, e, r, s, t, f, g int32
	var u, v, w, x, y, z, A, h, i, B, C int32
	_, _ = j, z
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 119536
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if n&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	if l2 != 0 {
		goto e
	}
	i = -1
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return i
a:
	return 0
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119537
	d = Fn593(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119538
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn594(m, l0, d, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119539
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = Fn24785(m, e, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = t + -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119540
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l0 == g {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
h:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119542
	z = Fn24992(m, l0, d, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	if c != 0 {
		goto i
	}
	h = -1
j:
	i = h
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119541
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto c
	}
	goto h
i:
	h = 0
	goto j
}
func Fn1792(m *base.Module, l0 int32) {
	a := m.M
	var l, u, b, f, n, o, p, v, g, w, x, y, h, c, d, e int32
	var z, A, q, B, C, D, E, F, G, H, r, s, i, t, I, j int32
	var J, K, k int32
	var L int64
	_ = v
	l = 0
	u = m.G0
	b = u - 192
	m.G0 = b
	f = l0 + 13
	n = -1
	o = l
	p = l
g:
	if n == 1 {
		c = o
		d = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1446
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto h
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	k = g
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 192
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+172))
	k = K
	goto c
b:
	if c != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 1448
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = e
	if e != 0 {
		goto k
	}
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y != 0 {
		k = g
		goto c
	}
	h = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(h))) = b
		c = 0
		d = b + 176
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto i
a:
	H = int32(m.ExcTag)
	L = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+104))
	m.T0[F].(func(*base.Module, int32))(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(A)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if c == 1 {
		B = 1
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(B)
		goto e
	}
	Fn95(m, q, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
l:
	r = int32(L)
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if t == 0 {
		goto f
	}
	if b == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I == b {
		goto n
	}
	j = 0
o:
	if j != 0 {
		goto p
	}
	Fn95(m, i, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	n = j
	o = s
	p = d
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = t
	goto o
}
func Fn2154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, f, t, u, v, g, w, x, h, e, y, i, c int32
	var j, k, z, A, l, n, B, C, o, p, D, E, F, G, d, H int32
	var I int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l0 == l1 {
		d = 1
		goto b
	}
	f = 0
	if l1 == f {
		d = f
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = u + v<<3
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(w+-1285) < 4294967294 {
		d = t
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7606
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(x+-1285) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7607
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = l1
	j = h
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7608
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	z = Fn3990(m, j, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7609
	B = Fn3990(m, n, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7610
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	D = Fn3990(m, p, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if F == G {
		d = 1
		goto b
	}
c:
	d = 0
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
	e = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7607
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if e == 0 {
		goto f
	}
	c = e
	j = i
	goto e
a:
	return 0
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, e, i, u, j, v, f, w, x, k, g int32
	var l, y, c, z, n, A, B, C, D, o, E, p, F, G, h, H int32
	var I int32
	_, _ = q, w
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55378
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	d = Fn3139(m, l1, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55380
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	i = Fn3383(m, e, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55381
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn3260(m, b, l1, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55383
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	w = Fn4160(m, f, d, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55385
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == k {
		goto b
	}
	l = Fn3383(m, g, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	h = 0
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return h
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
c:
	z = 0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(n+A<<3)+16))
	if uint32(B+-3873) < 4294967294 {
		h = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55388
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(n+C<<3)+16))
	if 4294967293 < uint32(D+-3873) {
		p = c
		goto e
	}
	o = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = o
e:
	F = Fn3154(m, p, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = F
	goto d
}
func Fn3301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, d, n, o, p, q, r, s, e, t int32
	var u, v, w, x, y, f, z, A, B, C, D, E, F, g, G, H int32
	_, _ = s, y
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56066
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = c | 1
	Fn2850(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56067
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56068
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+136))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56069
	s = 0
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+136))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56070
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+136))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56071
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = Fn3293(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		g = 1
		goto e
	}
b:
	g = 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return g
a:
	return 0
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
}
func Fn3374(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, n, o, p, e, q, r, s int32
	var t, f, u, v, w, x int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 < l0 {
		goto b
	}
	if l3 < l2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l3 < l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55218
	c = Fn22911(m, 82644832)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55215
	f = Fn22911(m, 82573472)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn1605(m, f, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55217
	Fn22925(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55223
	e = Fn22911(m, 82573472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn1605(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55225
	Fn22925(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55220
	d = Fn22911(m, 82573472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55221
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn1605(m, d, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55222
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
}
func Fn3482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, c, o, p, q, r, s, t, u, f int32
	var v, w, x, g, y, z, A, B, C, D, d, E, F, G, H, I int32
	var h, J, K int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3448
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3449
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+224))
	c = m.T0[n].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3450
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3451
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+108))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		h = p
		goto c
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3452
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+104))
	g = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3453
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+184))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3451
	if C != 0 {
		goto e
	}
	d = f
f:
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+108))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		f = d
		goto d
	}
	h = d
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
e:
	d = 1
	goto f
}
func Fn3511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, b, j, c, k, l, n, o, p, q, r, h, s, t, d int32
	var u, v, e, w, x, y, f, z, A, B, C int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65833258713090
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != l {
		goto d
	}
	if l1 < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15329
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+204))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, o+l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15330
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = u
		v = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
		m.G0 = b + 32
		return h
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15334
	f = Fn22911(m, 82650384)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15335
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15336
	Fn22925(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15331
	e = Fn22911(m, 82571680)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15332
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15333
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
}
func Fn3577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, e, t, i, u, c, v, j, f, k, l, d, g int32
	var h, w, n, x, y, z, A, B, o, p, C, D, E int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 823
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l0 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 824
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	e = Fn1944(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 826
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	i = Fn1946(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 827
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn2294(m, i, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 828
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 < j {
		goto d
	}
	f = j
e:
	if f < 1 {
		goto f
	}
	k = 15
	l = -4
	d = 0
	g = (c + k) & l
	h = (l0 + k) & l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 829
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w <= d {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 830
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 831
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x <= d {
		goto c
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	o = 4
	p = d + 1
	if f != p {
		d = p
		g = g + o
		h = h + o
		goto g
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return c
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
a:
	return 0
d:
	f = l1
	goto e
}
func Fn3614(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, h, i, d, q, r, c, e, j, s, t, k, l int32
	var f, u, v, w, g, x, y, z, A, B int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if h < n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194218
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r < q {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194219
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194220
	if c < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j <= c {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+c<<2)))
	t = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	k = c + 1
	if k == j {
		goto f
	}
	l = k
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	m.G0 = b + 32
	return s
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194225
	g = Fn22911(m, 82670264)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1610(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194227
	Fn22925(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194222
	f = Fn22911(m, 82650384)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194223
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194224
	Fn22925(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = t
	goto g
a:
	return 0
}
func Fn3624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, c, r, i, j, e, s, d, f, g, h, t int32
	var k, l, u, v, w, x, y, z, A, B, C, D, E int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3278
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	Fn3619(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3279
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3280
	if l1 < 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= l1 {
		goto a
	}
	i = (c + 15) & -4
	j = i + l1<<2
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = s + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	if d <= l1 {
		goto d
	}
	f = l1
	g = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3281
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = f + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= h {
		goto a
	}
	k = g + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3282
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= f {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if d != h {
		f = h
		g = k
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3283
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d < 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= d {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(i+d<<2))) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C + 1
	m.G0 = b + 32
	return e
b:
	return 0
a:
	Fn22930(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, b, K, u, v, c, d, L, w, N, x, O, y, z, A int32
	var e, P, B, g, Q, R, S, C, D, f, E, h, i, j, k, l int32
	var n, o, p, q, r, F, G, H, s, T, t, U, V, W, X, Y int32
	I = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	if l1 < I {
		goto d
	}
	u = -1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v <= l1 {
		s = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4396
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4397
	d = int32(uint32(l1) >> 5)
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= d {
		goto b
	}
	w = (c+15)&-4 + d<<2
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	x = int32(uint32(N) >> (uint(l1) % 32))
	if x != 0 {
		C = l1
		D = 4401
		f = x
		goto f
	}
	O = base.I32_div_s(v+31, int32(32))
	y = d
	z = d << 5
	A = w
g:
	e = y + 1
	if O <= e {
		s = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4398
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= e {
		goto b
	}
	B = z + 32
	g = A + 4
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q == 0 {
		y = e
		z = B
		A = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4399
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R <= e {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	C = B
	D = 4400
	f = S
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if f != 0 {
		goto h
	}
	H = 32
i:
	s = H + C
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return s
b:
	Fn22930(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4402
	t = Fn22911(m, 82571680)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4403
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Fn1610(m, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4404
	Fn22925(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	E = 16
	h = f << (uint(E) % 32)
	if h != 0 {
		goto j
	}
	i = 0
k:
	if h != 0 {
		goto l
	}
	j = f
m:
	k = j << 8
	if k != 0 {
		goto n
	}
	l = i
o:
	if k != 0 {
		goto p
	}
	n = j
q:
	o = n << 4
	if o != 0 {
		goto r
	}
	p = l
s:
	if o != 0 {
		goto t
	}
	q = n
u:
	r = q << 2
	if r != 0 {
		goto v
	}
	F = p
w:
	if r != 0 {
		goto x
	}
	G = q
y:
	H = 31 - (F | base.B2i32(G&2147483644 != 0))
	goto i
j:
	i = E
	goto k
l:
	j = h
	goto m
n:
	l = i | 8
	goto o
p:
	n = k
	goto q
r:
	p = l | 4
	goto s
t:
	q = o
	goto u
v:
	F = p | 2
	goto w
x:
	G = r
	goto y
a:
	return 0
}
func Fn3674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, g, j, h, k, i, l, c, d, e, s, n, t int32
	var f, u, v, o, w, x, y, z int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 19048179957763
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == p {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4436
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4437
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4438
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if j < k {
		goto d
	}
	i = k
e:
	if i < 1 {
		goto f
	}
	l = 0
	c = l
	d = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4439
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4440
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s <= d {
		goto c
	}
	n = (e+15)&-4 + c
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4441
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4442
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if u <= d {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+c)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t & (v ^ -1)
	o = d + 1
	if i != o {
		c = c + 4
		d = o
		goto g
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4443
	Fn3667(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
c:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	i = j
	goto e
b:
	return
}
func Fn3850(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, n, b, o, h, p, d, q, i, c, r, s, j, k, l, t int32
	var e, u, v, w, x, y, z, f, A, B, C, D int32
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 8699
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	h = Fn3595(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8700
	if d == 0 {
		i = g
		goto c
	}
	q = base.I32_div_s(d+-1, int32(32))
	i = q + 1
c:
	c = Fn22907(m, 82492552, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8701
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3643(m, c, -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8702
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= 0 {
		goto e
	}
	k = -4
	l = (c+15)&k + j<<2 + k
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t & int32(base.Ui32(int32(-1))>>(uint(0-d)%32))
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8703
	e = Fn22911(m, 82662792)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return e
e:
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8705
	f = Fn22911(m, 82584184)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8706
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8707
	Fn22925(m, f)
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
func Fn4065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, b, l, n, o, p, i, q, g, r, s, d, t, u, v int32
	var w, e, x, y, z, A, j, B, c, C, D, E, f, F, G int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l1 == h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3669
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+76))
	i = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3670
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3671
	s = base.I32_rem_s(i&2147483647, r)
	d = Fn3464(m, l0, l1, s, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3672
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		f = l2
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-1501) < 4294967294 {
		goto c
	}
	c = d
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if C == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3675
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4062(m, l0, c, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = E
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return f
f:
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
	j = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		f = l2
		goto b
	}
	c = j
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3673
	e = Fn3466(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3674
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		f = l2
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if 4294967293 < uint32(A+-1501) {
		c = e
		goto d
	}
	goto c
a:
	return 0
}
func Fn5024(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, n, b, o, p, q, r, s, c, t, u, v, w, g, x, d int32
	var e, y, h, i, z, A, j, B, C, k, D, E, l, F, G int32
	_, _ = z, B
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3617
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l0 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3618
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	p = Fn1732(m, l0, 92)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if -1 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3619
	r = Fn1732(m, l0, 36)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 0 {
		l = l0
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3620
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	u = Fn1709(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn1571(m, c, u<<1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3623
	g = Fn1709(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g < 1 {
		goto e
	}
	d = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3624
	e = Fn1702(m, l0, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e != 36 {
		goto g
	}
	h = 3626
	i = 3625
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	z = Fn1586(m, c, 92)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	B = Fn1586(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = d + 1
	if g != k {
		d = k
		goto f
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3630
	D = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = D
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return l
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
g:
	if e != 92 {
		j = 3629
		goto i
	}
	h = 3628
	i = 3627
	goto h
}
func Fn5231(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, k, f, l, n, d, o, p, q, r, s, e, t int32
	var c, u, v, w, x, y, g, z, A, B, C, D, E int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == h {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8762
	Fn4679(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8763
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+140))
	e = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8764
	if c == 0 {
		goto d
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(u)
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8766
	g = e
f:
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+100))
	m.T0[B].(func(*base.Module, int32))(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return
a:
	return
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8766
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto d
	}
	g = c
	goto f
}
func Fn5303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, d, s, t, u, e, v, f, w, x, y, l, z int32
	var c, j, n, k, g, A, B, C, D, E, h, F, G, H, o, I int32
	var i, J, K int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39754217291777
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == p {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+136))
	e = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 <= e {
		goto d
	}
	i = -1
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return i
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9258
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+200))
	l = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, e, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l < l1 {
		i = e
		goto c
	}
	j = l
	k = e
	c = j
	n = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9260
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+120))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, c, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 1 {
		i = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9262
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+200))
	o = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, c, l1, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l1 <= o {
		j = o
		k = c
		c = j
		n = k
		goto e
	}
	i = c
	goto c
a:
	return 0
}
func Fn5563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, l, b, n, f, o, c, p, q, r, e, s, i, t, u int32
	var v, w, x, g, h, d, y, z, A, B, C, D, E int32
	_ = z
	j = l3
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96529
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l2 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96530
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	f = Fn5564(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96532
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn3591(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96533
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96534
	q = Fn3592(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96535
	e = Fn3593(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96536
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	i = 0
	if e == i {
		g = i
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 502 {
		g = e
		goto c
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96537
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn22911(m, 82749088)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96539
	if h == 0 {
		goto b
	}
	z = Fn3413(m, h, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96534
	B = Fn3592(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
}
func Fn5567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, f, q, c, g, r, s, k, d, t, u, h int32
	var v, i, w, l, x, y, z, A, j, B, C int32
	_ = x
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e == n {
		j = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96550
	f = Fn5507(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96551
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96552
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96554
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	r = Fn1709(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 1 {
		j = l1
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96555
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	d = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96556
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96557
	h = Fn1572(m, d, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96559
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96561
	if i == l {
		goto b
	}
	x = Fn1572(m, i, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96562
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	z = Fn1573(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return j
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
func Fn5701(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, p, b, q, d, r, s, t, c, u, v, w, x, y, z, A int32
	var B, C, e, D, h, E, i, F, f, G, H, I, j, k, l, J int32
	var n, K, o, L, N int32
	g = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 541780059619330
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+224))
	c = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 126144
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126145
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+108))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	o = 0
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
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
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126146
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+104))
	e = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126149
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	i = E << 3
	F = *(*int32)(unsafe.Add(a, uint32(h+i)+16))
	if 4294967213 < uint32(F+-1490) {
		j = e
		k = h
		l = i
		goto f
	}
	f = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	j = f
	k = I
	l = H << 3
f:
	J = *(*int32)(unsafe.Add(a, uint32(k+l)+256))
	n = m.T0[J].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	o = n
	goto e
}
func Fn5878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, i, b, j, c, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w int32
	var x, y, g, h float64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108325
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l2 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108326
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if l1 == 0 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108327
	y = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	g = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	h = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108328
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108329
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108330
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108331
	e = Fn22911(m, 83119296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108332
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(y, g)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(x, h)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108334
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, d, e)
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
func Fn6202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, d, e, s, t, f, g, u, c, v, w int32
	var x, l, h, y, i, j, z, A, k, B, C int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162634
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = Fn6203(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162635
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	s = Fn9669(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if 0 < s {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162639
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	g = Fn7247(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162641
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	c = Fn6204(m, g, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162642
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162643
	w = Fn9669(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto f
	}
	l = l1
g:
	k = l
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162645
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162647
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	z = Fn6204(m, j, l1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		k = z
		goto c
	}
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162644
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = y
	goto c
f:
	l = c
	goto g
}
func Fn6348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, p, q, f, r, c, s, e, d, t, u, v int32
	var w, g, x, h, y, z, A int32
	var i int64
	var B, j, C float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 528779193614340
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123117
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+184))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123118
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn6349(m, l0, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123119
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = Fn22911(m, 83039216)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123120
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123121
	B = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = float64(5)
	C = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_sub(j, C)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_sub(j, B)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123122
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+192))
	g = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123124
	if e == h {
		goto b
	}
	Fn12421(m, e, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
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
func Fn6694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, p, f, q, g, r, d, s, e, t int32
	var u, v, h, w, i, x, y int32
	var z, A, B float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 833305259802627
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+228))
	f = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194020
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn6696(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194021
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194022
	z = *(*float64)(unsafe.Add(a, uint32(g)+24))
	d = Fn22911(m, 83039216)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194024
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+228))
	h = m.T0[v].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194025
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194026
	A = *(*float64)(unsafe.Add(a, uint32(h)+24))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if f != i {
		B = *(*float64)(unsafe.Add(a, uint32(f)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 194027
		*(*float64)(unsafe.Add(a, uint32(d)+16)) = B
		*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_sub(z, A)
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return d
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
a:
	return 0
}
func Fn6923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, r, b, s, f, c, t, u, v, d, w, x, y, z, o, A int32
	var p, B, C, D, E, F, G int32
	var g, h, e, i, j, k, l, q float64
	n = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 875090996625410
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == n {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203749
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203750
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u < v {
		goto c
	}
	k = float64(1.7976931348623157e+308)
	l = float64(5e-324)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 203754
	if base.F64_gt(base.F64_abs(l), base.F64_abs(k)) != 0 {
		goto e
	}
	q = k
f:
	D = Fn12063(m, base.F64_mul(q, base.F64_convert_i32_s(l1+-1)))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
a:
	return 0
c:
	g = float64(1.7976931348623157e+308)
	h = float64(5e-324)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203751
	d = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-3847) < 2 {
		p = d
		goto h
	}
	o = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = o
h:
	e = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203750
	if base.F64_lt(e, g) != 0 {
		goto i
	}
	i = g
j:
	if base.F64_gt(e, h) != 0 {
		goto k
	}
	j = h
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		g = i
		h = j
		goto g
	}
	k = i
	l = j
	goto d
i:
	i = e
	goto j
k:
	j = e
	goto l
e:
	q = l
	goto f
}
func Fn6993(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var o, p, b, q, c, r, f, s, t, u, e, v, g, h, w, x int32
	var y, d, z, i, A, B int32
	var C, D, j, k, l, n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 203063
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	c = Fn6992(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	n = float64(0)
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return n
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203064
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+152))
	e = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203065
	if e == g {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(e)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 203066
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203067
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+228))
	d = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203068
	if d == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203069
	D = *(*float64)(unsafe.Add(a, uint32(d)+24))
	j = base.F64_add(C, D)
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(j, k) != 0 {
		goto e
	}
	l = float64(0)
f:
	n = l
	goto d
a:
	return float64(0)
e:
	l = base.F64_sub(j, k)
	goto f
}
func Fn7036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, k, b, l, n, o, p, c, q, d, r, h, s, t, f, u int32
	var v, g, w, i, x, y, j, z, A, B, C, D, E int32
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204774
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204776
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, q+-1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204777
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = 0
	if d == h {
		g = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(f+-7665) < 168 {
		goto d
	}
	if uint32(f+-7835) < 4294965232 {
		goto d
	}
	if 1785 < uint32(f+-5855) {
		g = d
		goto c
	}
d:
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	j = 2048
	z = base.I32_div_s(l0-y, j)
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = base.I32_div_s(l0-B, j)
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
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
}
func Fn7258(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var z, A, b, B, i, j, C, k, l, D, n, o, E, r, p, q int32
	var F, G, H int32
	var d, I, g, s, t, c, e, J, h, u, v, f, w, x, y float64
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 864860384526339
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == z {
		goto a
	}
	j = Fn6611(m, i, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201368
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto a
	}
	l = Fn6611(m, k, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201370
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto a
	}
	o = Fn7257(m, n, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201371
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201372
	d = *(*float64)(unsafe.Add(a, uint32(o)+24))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if j == r {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(j)+8))
	g = base.F64_mul(I, float64(0.5))
	if base.F64_ne(d, d) != 0 {
		t = d
		goto f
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
	c = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201374
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		goto a
	}
	q = Fn7257(m, p, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201375
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 201376
	if l == 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(q)+24))
	J = *(*float64)(unsafe.Add(a, uint32(l)+8))
	h = base.F64_mul(J, float64(0.5))
	if base.F64_ne(e, e) != 0 {
		v = e
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto d
	}
	f = h
j:
	if base.F64_ne(c, c) != 0 {
		x = c
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto e
	}
	y = f
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return y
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
	return float64(0)
f:
	c = t
	goto i
c:
	if base.F64_ge(d, g) != 0 {
		goto l
	}
	s = g
m:
	t = s
	goto f
l:
	s = d
	goto m
g:
	f = v
	goto j
d:
	if base.F64_ge(e, h) != 0 {
		goto n
	}
	u = h
o:
	v = u
	goto g
n:
	u = e
	goto o
h:
	y = x
	goto k
e:
	if base.F64_ge(c, f) != 0 {
		goto p
	}
	w = f
q:
	x = w
	goto h
p:
	w = c
	goto q
}
func Fn7515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, p, d, q, r, s, f, i, t, e int32
	var u, v, w, g, x, y, z, A, B, h, C, D int32
	var E float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 906096365535235
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l3 == j {
		goto b
	}
	c = Fn3477(m, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210968
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210969
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(o < p) == 0 {
		h = 0
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210970
	d = Fn3478(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210972
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if base.B2i32(uint32(f+-5771) < 2064)&base.B2i32(uint32(f+-7641) < 4294965510)&base.B2i32(uint32(f+-7833) < 4294967128) != 0 {
		e = d
		goto g
	}
	i = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	e = i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210973
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+228))
	g = m.T0[w].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210975
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	E = *(*float64)(unsafe.Add(a, uint32(g)+40))
	if base.F64_ne(E, float64(2.2250738585072014e-308)) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210976
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn7516(m, b, e, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	h = 1
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
e:
	h = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 210969
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < B {
		goto f
	}
	goto e
	goto e
}
func Fn7544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, f, c, r, s, t, j, u, v, e, w int32
	var x, y, g, k, z, h, A, B, C, i, D, l, E, F int32
	var G float64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 205592
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	d = Fn7478(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205594
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205595
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205596
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s < t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205598
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if d == j {
		goto b
	}
	u = Fn6713(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = u
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return l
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
c:
	l = d
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205599
	e = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205602
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if base.B2i32(uint32(g+-5771) < 2064)&base.B2i32(uint32(g+-7641) < 4294965510)&base.B2i32(uint32(g+-7833) < 4294967128) != 0 {
		h = e
		goto g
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
	h = k
g:
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+228))
	i = m.T0[C].(func(*base.Module, int32, int32) int32)(m, h, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 205604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(i)+40))
	if base.F64_ne(G, float64(2.2250738585072014e-308)) == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn7819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, d, e, o, c, p, f, q, r, i, s, t, u int32
	var g, v, w, j, x, y, z, A, B, h, C, D int32
	_ = A
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 533112815616003
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == k {
		goto b
	}
	e = d
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l1 < o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124126
	c = Fn22911(m, 82843808)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124127
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1584(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	g = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124130
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1584(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124131
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	A = Fn3413(m, e, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124125
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h != 0 {
		e = h
		goto c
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
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return
a:
	return
}
func Fn8257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, x, b, y, z, A, l, f, g, e, B, C, D, E, n, F int32
	var o, p, G, h, q, H, I, i, r, s, j, t, d, J, K, c int32
	var L, u, v, N, O, P, Q, R int32
	var w float64
	var S int64
	_ = J
	k = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 567412424441858
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if l0 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132112
	z = Fn3754(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 1 <= z {
		goto c
	}
	i = 3
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 132119
	r = 6
	s = 12
	if s < i {
		goto e
	}
	j = i
f:
	if j < r {
		goto g
	}
	t = j
h:
	d = t
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132120
	J = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 567459669082112
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	u = 1
	if u < l2 {
		goto j
	}
	v = u
k:
	w = base.F64_convert_i32_s(d)
	S = Fn2101(m, base.F64_div(base.F64_div(base.F64_add(w, w), float64(3)), base.F64_convert_i32_s(l2)))
	a = m.M
	N = Fn1636(m, v, base.I32_wrap_i64(S))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = c + 16
	if d < N*l2+2 {
		d = d + 1
		goto i
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return d + P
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
	l = 0
	f = l
	g = l
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132113
	e = Fn3753(m, l0, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-1) < 2 {
		o = e
		goto m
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
m:
	p = Fn1709(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if p < g {
		goto n
	}
	h = p
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132112
	q = f + l1
	H = Fn3754(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q < H {
		f = q
		g = h
		goto l
	}
	i = h + 3
	goto d
a:
	return 0
n:
	h = g
	goto o
e:
	j = s
	goto f
g:
	t = r
	goto h
j:
	v = 2
	goto k
}
func Fn8266(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, p, f, c, q, r, s, e, t, u, v int32
	var w, g, x, h, i, y, j, z, A, B, C, D, E, F int32
	_, _ = k, A
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137168
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137169
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137171
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137172
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137173
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(r < s) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137174
	e = Fn3478(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137177
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if w&-2 == 842 {
		h = e
		goto e
	}
	g = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
e:
	i = Fn1573(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137178
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn7972(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137180
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	A = Fn3413(m, d, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137173
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C < D {
		goto d
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return d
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
func Fn8477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, c, n, o, p, q, r, s, t, d, u, v int32
	var w, e, x, f, y, g, z, A, B, C, D, h, E, F int32
	_ = z
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84146
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l2 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84147
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	c = Fn15667(m, l2, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84148
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = Fn1736(m, o, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84149
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	s = Fn1736(m, r, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84150
	d = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84151
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84152
	w = *(*int32)(unsafe.Add(a, _consts[22]))
	e = Fn1572(m, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84154
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84156
	if f == g {
		goto b
	}
	z = Fn1586(m, f, 39)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84157
	B = Fn1573(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return h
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
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	h = D
	goto d
}
func Fn8480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, p, c, f, q, d, r, s, t int32
	var u, v, w, x, g, h, y, z, A, B, C, D, E, F int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 84159
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == e {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[11]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84160
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84161
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	d = Fn15667(m, l3, q, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = Fn1736(m, s, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84163
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	w = Fn1736(m, v, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84165
	if c != 0 {
		h = d
		goto e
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
a:
	return 0
e:
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+376))
	m.T0[A].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 84168
	C = Fn8460(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return C
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84167
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == g {
		goto c
	}
	h = f
	goto e
}
func Fn8562(m *base.Module) {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, d, p, q, r, e, s int32
	var t, f, u, v, w, x int32
	_ = w
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 82336
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22907(m, 82492552, 288)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82337
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3642(m, c, 0, 144, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82338
	Fn3642(m, c, 144, 256, 9)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82339
	Fn3642(m, c, 256, 280, 7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82340
	Fn3642(m, c, 280, 288, 8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82341
	d = Fn22911(m, 82876232)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82342
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn8608(m, d, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 82343
	e = Fn22907(m, 82492552, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82344
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn3643(m, e, 5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82345
	f = Fn22911(m, 82876232)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82346
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn8608(m, f, e)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 0
		*(*int32)(unsafe.Add(a, _consts[25])) = f
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, c, q, h, i, r, j, d, e, s, k, t int32
	var u, v, l, w, f, x, y, z int32
	_ = t
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 212321708277763
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == n {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 49436
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49437
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn21027(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49438
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49439
	i = Fn20799(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49440
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49441
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if h == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49443
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = Fn9046(m, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	if e == k {
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	v = *(*int32)(unsafe.Add(a, _consts[27]))
	m.G0 = b + 32
	if e == v {
		goto d
	}
	l = k
e:
	return l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 49444
	f = Fn22911(m, 82587408)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1610(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49446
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
d:
	l = e
	goto e
}
func Fn8696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, e, p, q, r, s int32
	var t, u, v, d, w, x, y, z, A, B, C, D, E, F int32
	_, _, _, _, _, _ = f, l, q, t, y, A
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83874
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83875
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83876
	k = *(*int32)(unsafe.Add(a, _consts[28]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83877
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83878
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	e = Fn15668(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83879
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = Fn1723(m, c, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83881
	v = *(*int32)(unsafe.Add(a, _consts[31]))
	d = Fn15667(m, l2, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83882
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 83883
	A = Fn1723(m, c, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 83884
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
func Fn8702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, e, p, q, r, s int32
	var t, u, v, d, w, x, y, z, A, B, C, D, E, F int32
	_, _, _, _, _, _ = f, l, q, t, y, A
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84010
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84011
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84012
	k = *(*int32)(unsafe.Add(a, _consts[33]))
	l = Fn1723(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84013
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84014
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	e = Fn15668(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84015
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = Fn1723(m, c, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84016
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84017
	v = *(*int32)(unsafe.Add(a, _consts[31]))
	d = Fn15667(m, l2, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84018
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84019
	A = Fn1723(m, c, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84020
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
func Fn9077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, b, o, p, q, r, s, c, t, u, h, v, w, d, e int32
	var i, f, x, j, y, z, k, A, B, l, C, D int32
	_ = p
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67968
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67969
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	p = Fn20800(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67970
	r = Fn20800(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67971
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 67972
	c = Fn20799(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if u == 0 {
		d = c
		goto d
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67974
	if c == h {
		goto b
	}
	v = Fn19197(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67975
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67977
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if e == 0 {
		goto b
	}
	f = Fn394(m, e, i, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 67979
	if f == j {
		goto b
	}
	y = Fn403(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	k = 89438008
f:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	l = A
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return l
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
	B = *(*int32)(unsafe.Add(a, _consts[34]))
	l = B
	goto g
e:
	k = 89438004
	goto f
}
func Fn9508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, b, h, d, n, o, p, q, c, r, s, t, u, v, w int32
	var x, y, z, A, B, e, C, D, E, F, G, H, f, I, J, i int32
	var K, j, k, L int32
	g = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == g {
		j = h
		k = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157634
	d = Fn17675(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	c = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157637
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157638
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		i = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157639
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	e = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157641
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		f = y
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-1) < 2 {
		f = e
		goto c
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G
c:
	I = Fn9509(m, b, f, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto e
	}
	i = 1
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = K
	k = i
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return k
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
func Fn9666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, l, f, n, i, o, p, c, q, r, g, d, s, t int32
	var u, v, w, x, h, y, z, A, B, j, C, D int32
	_ = y
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l0 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109522
	f = Fn22911(m, 82919648)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109523
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	i = Fn9628(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109524
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn9600(m, f, l0, i, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109525
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 82922064)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109526
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn9664(m, c, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109527
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = Fn4163(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109528
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		h = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-6137) {
		h = d
		goto b
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109530
	if g == 0 {
		goto d
	}
	y = Fn3413(m, g, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = c
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return j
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109531
	A = Fn9665(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		j = A
		goto e
	}
a:
	return 0
}
func Fn11184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, g, d, o, p, q, r, h, e, s, t, u int32
	var v, c, w, f, x, y, z, A int32
	var B, i, C, D float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 163959
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	B = Fn11119(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163961
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	i = m.T0[q].(func(*base.Module, int32, int32) float64)(m, d, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163963
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	C = m.T0[u].(func(*base.Module, int32, int32) float64)(m, e, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 163964
	c = Fn22911(m, 82994912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163965
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn11121(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163967
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	D = Fn15477(m, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*float64)(unsafe.Add(a, uint32(c)+32)) = B
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_sub(C, i)
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = D
		*(*float64)(unsafe.Add(a, uint32(c)+8)) = i
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return c
	}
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
func Fn11266(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, d, q, r, s int32
	var t, u, v, w, x, y int32
	var e, z float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157333
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Fn11267(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157334
	e = Fn11261(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157335
	z = Fn11262(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157336
	c = Fn12062(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157337
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157338
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+192))
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157339
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn11268(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157341
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto b
	}
	Fn11225(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157342
	Fn11239(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157343
	Fn11216(m, l0, l1, float64(0))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157344
	Fn11216(m, l0, l1, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157345
	Fn11216(m, l0, l1, z)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return
	}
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
func Fn11437(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, c, l, d, n, o, p, q, r, s, t int32
	var e, u, v, w, x, y, z, f, A, B, C, D, E, F, G, H int32
	var I, J int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128577
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 82509136)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn22907(m, j, 3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128578
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 82509392)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128579
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn413(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128580
	u = Fn415(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128581
	f = Fn22911(m, 82509392)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 128582
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	B = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn413(m, f, B)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 128583
	H = Fn409(m, c)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return H
	}
a:
	return 0
}
func Fn11479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, d, p, g, h, q, r, s, t, u int32
	var c, e, f, v, w, x, y, z, A int32
	_, _ = i, v
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128513
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128514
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
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-5889) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128514
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	g = l3
f:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128515
	if l2 != 0 {
		goto g
	}
	c = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128516
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128517
	e = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128519
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	v = Fn3462(m, f, c, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128520
	x = Fn8460(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
e:
	d = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128514
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	g = d
	goto f
a:
	return 0
g:
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 460 {
		c = l2
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto c
}
func Fn11516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, b, k, l, n, o, g, c, p, q, r, s, t, u, h int32
	var v, d, w, i, x, y, z, A, B, e, C, D int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 370269130588162
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l2 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86211
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	n = Fn390(m, l2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86212
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l1 == g {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if c != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 86213
	p = *(*int32)(unsafe.Add(a, _consts[38]))
	q = Fn10691(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return e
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86215
	u = *(*int32)(unsafe.Add(a, _consts[39]))
	h = Fn390(m, l2, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86217
	d = Fn10777(m, l1, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(l1-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86218
	A = Fn10689(m, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		e = A
		goto c
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 86214
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = Fn10689(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto c
}
func Fn11768(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, r, i, s, c, t, j, k, f, d, g, u int32
	var v, l, w, x, h, y, z, A int32
	var n int64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 384704515670020
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	e = Fn5741(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89573
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	i = Fn1706(m, e, 0, 3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89574
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	c = Fn2836(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89575
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j < 1 {
		goto c
	}
	k = j
	f = (c + 15) & -4
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89579
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89582
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = Fn1952(m, g, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
	l = k + -1
	if l == 0 {
		goto c
	}
	k = l
	f = f + 4
	goto e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 89576
	h = Fn22911(m, 82573472)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89577
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn1610(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 89578
	Fn22925(m, h)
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
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return d
	goto d
}
func Fn11772(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, r, i, s, c, t, j, k, f, d, g, u int32
	var v, l, w, x, h, y, z, A int32
	var n int64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 569469713776644
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	e = Fn5741(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132592
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	i = Fn1706(m, e, 0, 3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132593
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	c = Fn3007(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132594
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j < 1 {
		goto c
	}
	k = j
	f = (c + 15) & -4
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132598
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132599
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = Fn1952(m, g, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
	l = k + -1
	if l == 0 {
		goto c
	}
	k = l
	f = f + 4
	goto e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 132595
	h = Fn22911(m, 82573472)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132596
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn1610(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 132597
	Fn22925(m, h)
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
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 32
	return d
	goto d
}
func Fn11793(m *base.Module, l0 int32) int64 {
	a := m.M
	var n, o, b, p, d, q, r, s, h, c, t, i, u, v, w, e int32
	var x, y, z, A, B, C, D, E, F int32
	var f, g, j, k, G, H, l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106135
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if q&1 != 0 {
		goto d
	}
	Fn3046(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106137
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if d == s {
		goto b
	}
	c = Fn3071(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106138
	if c == i {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if -1 < f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106139
	g = Fn2110(m, f+1, 1000)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = base.I32_div_s(v, int32(-1000000))
	j = base.I64_extend_i32_s(w + 1000)
	k = g - j
	if -1 < (g^k)&(g^j) {
		l = k
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106140
	e = Fn22911(m, 82581424)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106141
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106142
	Fn22925(m, e)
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
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106143
	G = Fn2110(m, f, 1000)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106144
	C = base.I32_div_s(B, int32(1000000))
	H = Fn2108(m, G, base.I64_extend_i32_s(C))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = H
	goto c
}
func Fn11866(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, k, d, l, n, o, p, q, r, e, s, t, u int32
	var v, w, x, c, y, z, A, f, B, C, g, D, E, F, G, H int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13009
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	Fn11855(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13010
	d = Fn22911(m, 82646704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13011
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13012
	e = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13013
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13014
	c = Fn22911(m, 83035256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13015
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	z = Fn22907(m, 82491528, 32)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = 0
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		C = *(*int32)(unsafe.Add(a, _consts[10]))
		g = 2048
		D = base.I32_div_s(c-C, g)
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
		E = *(*int32)(unsafe.Add(a, _consts[9]))
		F = *(*int32)(unsafe.Add(a, _consts[10]))
		G = base.I32_div_s(l0-F, g)
		*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		H = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, h, i, s, t, u, v, w, x, j, d, y, k int32
	var e, f, l, z, A, n, o, g, B, C, c, D, E int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l0 == l1 {
		c = 1
		goto b
	}
	h = 0
	if l1 == h {
		c = h
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13109
	i = Fn1944(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13110
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	t = Fn1944(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != t {
		c = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13111
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if x&-2 != 1548 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13112
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	e = l1
	f = j
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if f == 0 {
		goto c
	}
	z = Fn3499(m, f, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13116
	if g == o {
		goto c
	}
	B = Fn3499(m, g, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		c = 1
		goto b
	}
f:
	c = 0
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return c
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
d:
	d = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13112
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if d == 0 {
		goto c
	}
	e = d
	f = k
	goto e
}
func Fn11975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, l, b, n, c, i, o, p, d, q, r, e, j, s, t, f int32
	var k, u, g, v, w, x, y int32
	_ = v
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 672707842670594
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i <= o-l3 {
		e = c
		j = i
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156628
	Fn11887(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156629
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q < l3 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = d
	j = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156635
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn2166(m, l1, l2, l3+l2, e, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + l3
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156630
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156631
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156632
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = Fn1706(m, l1, l2, l3+l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156634
	if g == 0 {
		goto a
	}
	v = Fn1723(m, g, k)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto e
	}
b:
	return
}
func Fn12581(m *base.Module) {
	a := m.M
	var j, n, b, o, d, p, q, r, e, s, t, c, u, v, f, g int32
	var w, k, x, h, i, y, l, z, A, B int32
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 726764301058050
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	d = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == j {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+72))
	e = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169214
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169215
	c = Fn22907(m, 82492552, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169216
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == v {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169217
	if g < 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= g {
		goto c
	}
	k = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(k+g<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169218
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == x {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169219
	if i < 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(y <= i) {
		l = 2
		*(*int32)(unsafe.Add(a, uint32(k+i<<(uint(l)%32)))) = l
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
c:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn13267(m *base.Module) {
	a := m.M
	var j, n, b, o, d, p, q, r, e, s, t, c, u, v, f, g int32
	var w, k, x, h, i, y, l, z, A, B int32
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 519184236675074
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	d = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == j {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+72))
	e = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120883
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120884
	c = Fn22907(m, 82492552, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120885
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == v {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120886
	if g < 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= g {
		goto c
	}
	k = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(k+g<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120887
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == x {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120888
	if i < 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(y <= i) {
		l = 2
		*(*int32)(unsafe.Add(a, uint32(k+i<<(uint(l)%32)))) = l
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
c:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn13292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, g, l, c, n, o, p, q, d, r, s, t, e int32
	var u, f, v, w, x, y, h, z, A, B, C int32
	_ = x
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 458608017932291
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[50]))
	c = Fn13209(m, b, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106779
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106780
	o = *(*int32)(unsafe.Add(a, _consts[51]))
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn13211(m, c, o, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106781
	d = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106782
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106783
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	e = Fn1572(m, d, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106785
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106787
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	x = Fn1572(m, f, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn1573(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106789
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn13296(m, c, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
a:
	return 0
}
func Fn13294(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, b, o, e, i, c, p, q, f, r, s, t, u, j, v int32
	var g, w, k, x, d, y, z, l, A, B int32
	_ = t
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 458479168913410
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106749
	i = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106750
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106751
	f = Fn1572(m, c, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	t = Fn1572(m, f, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106755
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	g = Fn13297(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		l = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106757
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[56]))
	d = Fn13209(m, b, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106758
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106759
	Fn13213(m, d, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = d
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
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
a:
	return 0
}
func Fn13414(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, b, k, d, c, f, l, n, o, p, q, r, s, t, u int32
	var v, w, x, g, i, y, z, A, e, B, C int32
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 123321395970050
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28714
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28715
	f = Fn1741(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 552423649 {
		goto e
	}
	if f == 79774045 {
		goto f
	}
	if f != -227670902 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28716
	n = *(*int32)(unsafe.Add(a, _consts[57]))
	o = Fn1714(m, c, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	e = q
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return e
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
g:
	A = *(*int32)(unsafe.Add(a, _consts[59]))
	e = A
	goto d
b:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28720
	if g == i {
		goto c
	}
	y = Fn1953(m, g, 34, 39)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28717
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	w = Fn1714(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28718
	r = *(*int32)(unsafe.Add(a, _consts[61]))
	s = Fn1714(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[62]))
	e = u
	goto d
a:
	return 0
}
func Fn13480(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) {
	a := m.M
	var h, i, b, g, c, j, k, l, d, n, o, p, e, q, r, s int32
	var f, t, u, v int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if base.F64_ne(l1, l1) != 0 {
		goto b
	}
	if base.F64_ne(l3, l3) != 0 {
		goto c
	}
	if base.F64_ne(l2, l2) != 0 {
		goto d
	}
	if base.F64_ne(l4, l4) == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = g
		m.G0 = b + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101589
	f = Fn22911(m, 82573472)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101591
	Fn22925(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101598
	e = Fn22911(m, 82573472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101599
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101600
	Fn22925(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101595
	d = Fn22911(m, 82573472)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101597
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101592
	c = Fn22911(m, 82573472)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101594
	Fn22925(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn14061(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, e, k, f, l, n, o, p, g, q, c, r, d int32
	var s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 902428463464449
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210114
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = Fn3624(m, e, k+-1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+32))
	if p == 83717536 {
		c = f
		goto d
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	c = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210117
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= 0 {
		goto a
	}
	d = (c + 19) & -8
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210118
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= 1 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210119
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= 2 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210120
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= 3 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210121
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= 4 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210122
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(w <= 5) {
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		F = *(*float64)(unsafe.Add(a, uint32(d)+40))
		*(*float64)(unsafe.Add(a, uint32(l0)+56)) = F
		m.G0 = b + 32
		return
	}
a:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
b:
	return
}
func Fn14533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, b, i, d, e, j, c, k, l, n, o, p, q, r int32
	var s int32
	_ = g
	f = l2
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 51282
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = e | 1
	Fn14534(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51283
	c = Fn22911(m, 82573472)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51285
	Fn22925(m, c)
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
c:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return
}
func Fn14534(m *base.Module) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	_, _ = d, j
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 51302
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83151736)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51303
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn14533(m, c, h, 0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		*(*int32)(unsafe.Add(a, _consts[65])) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = k
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, p, q, f, d, r, s, e, t, u int32
	var v, w, x, g, y, h, i, z, A, B, C int32
	_, _ = u, w
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 42103
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42104
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn1953(m, l1, 92, 47)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42105
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42106
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	p = Fn1952(m, c, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		h = c
		i = 42115
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42107
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42109
	e = Fn1572(m, d, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42110
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42111
	u = Fn1586(m, e, 47)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42112
	w = Fn1572(m, e, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 42113
	g = Fn1573(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = g
	i = 42114
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	z = Fn14612(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
a:
	return 0
}
func Fn14741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, f, c, o, p, q, e, r, s, t int32
	var u, h, v, g, w, x, y, z, A, B, C, D, E, F int32
	_, _ = i, y
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 106456
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	d = Fn22911(m, 82646704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106457
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106459
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106460
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106461
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(p < q) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106462
	e = Fn3478(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106464
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967289 < uint32(u+-6047) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106465
	w = Fn14794(m, g, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106467
	if d == 0 {
		goto b
	}
	y = Fn3413(m, d, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106461
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A < B {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106468
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	C = Fn3712(m, d)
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
func Fn14750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, f, i, g, o, p, q, c, r, s, t, d, u int32
	var v, w, x, y, z, e, h, A, B, j, C, D int32
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 530741993668611
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 457169203888129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	g = Fn3712(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123575
	if g == p {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123576
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123577
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s < t {
		goto e
	}
	j = 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 48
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
g:
	j = e
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123578
	d = Fn3478(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123579
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto h
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123581
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	A = Fn14800(m, h, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != l1 {
		goto d
	}
	goto g
h:
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967289 < uint32(x+-6047) {
		e = d
		goto c
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
	goto c
}
func Fn14767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, g, i, u, d, v, j, e, w, x, k, l, y int32
	var h, n, z, A, B, C, f, D, o, E, F, G, p, H, q, I int32
	var c, J, K int32
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 562516161724418
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	i = Fn2054(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130973
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == 0 {
		goto c
	}
	d = Fn4287(m, g, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130974
	e = 32
	if d == j {
		c = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if base.B2i32(uint32(k+-809) < 3091)&base.B2i32(uint32(k+-3896) < 4294964241) != 0 {
		h = d
		goto d
	}
	l = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l == 0 {
		c = e
		goto b
	}
	h = l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130975
	n = Fn2054(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130976
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+128))
	f = m.T0[C].(func(*base.Module, int32, int32) int32)(m, h, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130977
	if f == o {
		c = e
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-1559) < 2 {
		q = f
		goto e
	}
	p = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		c = e
		goto b
	}
	q = p
e:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(q)+8)))
	c = I
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return c
a:
	return 0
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
func Fn14806(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var g, k, b, l, d, n, o, e, p, q, r, c, h, s, t, u int32
	var v, f, w, i, x, y, z, A int32
	var B, C, D, E, j float64
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 565462509289474
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	n = Fn14749(m, d, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131659
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	p = Fn14748(m, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if n <= p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131660
	B = Fn14722(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131661
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn14742(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131663
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+128))
	f = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131664
	if f == i {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)+16))
	j = base.F64_sub(B, C)
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return j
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
	return float64(0)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131665
	D = Fn14722(m, l0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131666
	E = Fn14752(m, l0, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = base.F64_add(D, E)
	goto d
}
func Fn14875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, c, p, d, q, r, s, t, e, g, u int32
	var v, w, f, x, y, z, A, h, B, C, i, D, E int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161970
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if n&1 != 0 {
		goto c
	}
	Fn18259(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	p = *(*int32)(unsafe.Add(a, _consts[68]))
	if l1 == p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161972
	if c == 0 {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161973
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	r = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if r&1 != 0 {
		goto e
	}
	Fn18312(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161975
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == t {
		goto b
	}
	g = Fn18232(m, e, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161977
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	v = Fn17680(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = v
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return i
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161979
	if c == 0 {
		goto b
	}
	f = Fn17649(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	y = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if y&1 != 0 {
		goto g
	}
	Fn18312(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161982
	A = 0
	h = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if f == A {
		goto b
	}
	B = Fn17680(m, f, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = B
	goto f
}
func Fn14970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, g, c, p, q, r, f, s, t, u int32
	var v, h, w, e, i, x, y, z, A, B, C, D, E int32
	_, _ = j, z
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95987
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = Fn22911(m, 82646704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95988
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95990
	g = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95991
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95992
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95993
	f = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95995
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-5759) {
		e = f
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
	e = h
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != l1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == l2 {
		goto h
	}
g:
	if i != l2 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != l1 {
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95997
	if d == 0 {
		goto b
	}
	z = Fn3413(m, d, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95992
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		goto e
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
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
func Fn15172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, b, r, c, h, d, s, e, t, f, i, j, u, k, v int32
	var l, n, w, x, y, o, z, A, B, C int32
	var p int64
	g = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 666493024993286
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155181
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	d = Fn12457(m, h, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 155182
	e = Fn15171(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155183
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155185
	i = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if e == 0 {
		goto b
	}
	j = Fn17976(m, e, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155186
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	w = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if w&1 != 0 {
		goto c
	}
	Fn12095(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155188
	y = 0
	o = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if d == y {
		goto b
	}
	z = Fn12503(m, d, j, l, k, n, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 48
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
a:
	return 0
}
func Fn15553(m *base.Module) int32 {
	a := m.M
	var i, j, b, k, c, l, e, n, o, g, p, q, r, f, s, t int32
	var h, u, v, w, d, x, y, z, A, B int32
	_ = y
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106382
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 83198192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106383
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82646704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106384
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106385
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	f = Fn22911(m, 82648584)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106386
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3962(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106387
	d = Fn22911(m, 83197928)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106388
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 470651106230272
	Fn15493(m, d, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 48
		return d
	}
a:
	return 0
}
func Fn15555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, p, q int32
	var e int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 456945865588740
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	c = Fn22911(m, 83198976)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106392
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106393
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn15493(m, c, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106394
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[9]))
		n = *(*int32)(unsafe.Add(a, _consts[10]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return c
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
func Fn15644(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, d, p, q, r, s, e, t, u int32
	var v, w, g, x, f, y, z, A, h, B, C, D, E, F, G, H int32
	var I, J, K int32
	_, _ = C, F
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 26105
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26106
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn1721(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26108
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	e = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26111
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-2219) < 12 {
		f = e
		goto c
	}
	g = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = g
c:
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	h = m.T0[A].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	C = Fn1723(m, c, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	F = Fn1723(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 26114
	H = Fn1573(m, c)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn15659(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, d, p, q, r, s, e, t, u int32
	var v, w, g, x, f, y, z, A, h, B, C, D, E, F, G, H int32
	var I, J, K int32
	_, _ = C, F
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93614
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93615
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn1721(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93617
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	e = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-2219) < 12 {
		f = e
		goto c
	}
	g = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = g
c:
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	h = m.T0[A].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	C = Fn1723(m, c, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = *(*int32)(unsafe.Add(a, _consts[78]))
	F = Fn1723(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93623
	H = Fn1573(m, c)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn15728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, c, o, p, q, r, d, s, f, e, g, t, u int32
	var v, h, w, i, x, y, z, A, B, C int32
	var j float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 123911
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 83039216)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123912
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = float64(5)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123913
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123914
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+192))
	d = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123915
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123917
	g = *(*int32)(unsafe.Add(a, uint32(f)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+192))
	h = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 123919
	if e == i {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+148))
	m.T0[z].(func(*base.Module, int32, int32))(m, e, h)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		m.G0 = b + 32
		return
	}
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
func Fn15757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, d, l, n, o, e, p, q, r, f, s, t, u int32
	var c, v, w, x, g, h, y, z, A, B, C, D int32
	_, _ = i, A
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 129386
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	d = Fn5754(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 129388
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	o = *(*int32)(unsafe.Add(a, _consts[80]))
	e = Fn2175(m, d, n, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 129390
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[81]))
	r = *(*int32)(unsafe.Add(a, _consts[82]))
	f = Fn2175(m, e, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 129392
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[83]))
	u = *(*int32)(unsafe.Add(a, _consts[84]))
	c = Fn2175(m, f, t, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 129393
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 129394
	w = Fn1709(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 129395
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn22911(m, 83207752)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 129396
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn15758(m, h, c, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 129398
	if g == 0 {
		goto b
	}
	A = Fn3413(m, g, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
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
}
func Fn16021(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, e, f, q, c, r, s, t, u, j, v, k, w int32
	var x, y, g, h, z, d, A, B, C, D, E, i, F, G, l, H int32
	var I int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 556056530911233
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == n {
		goto b
	}
	f = Fn15759(m, e, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129468
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129471
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1) < 2 {
		k = c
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
	w = *(*int32)(unsafe.Add(a, _consts[82]))
	x = Fn1714(m, k, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		l = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129473
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn15759(m, g, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129474
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129476
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto f
	}
	i = 0
c:
	F = Fn15986(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = F
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
f:
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-1) < 2 {
		i = d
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
func Fn16029(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, d, e, i, f, n, g, o, h, p, q, r int32
	var s, t, u, v int32
	var w, x, y, z float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 170523
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l0 == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170524
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170525
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170526
	w = *(*float64)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == i {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(d)+24))
	y = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 170527
	z = *(*float64)(unsafe.Add(a, uint32(e)+24))
	f = Fn22911(m, 83102656)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170528
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170529
	g = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170530
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = x
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170531
	h = Fn22911(m, 83223408)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = base.I32_div_s(h-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return h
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
func Fn16036(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, p, b, q, c, d, r, e, s, t, u, v, w, x, y, z int32
	var i, A, j, B, C, D, k, l, f, g, E, F, n, G, H, o int32
	var I, J int32
	_, _ = z, B
	h = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 523487793905666
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121886
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	e = Fn17676(m, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121887
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	u = Fn1736(m, t, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121888
	w = *(*int32)(unsafe.Add(a, _consts[87]))
	x = Fn1736(m, w, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	i = *(*int32)(unsafe.Add(a, _consts[88]))
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	if x != 0 {
		goto d
	}
	j = A
e:
	k = i
	l = j
f:
	if l != k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121890
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = Fn5530(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121892
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if g == F {
		goto b
	}
	G = Fn17631(m, g, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		o = 1
		goto h
	}
g:
	o = 0
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return o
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
c:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[88]))
	D = *(*int32)(unsafe.Add(a, _consts[91]))
	k = C
	l = D
	goto f
d:
	j = i
	goto e
}
func Fn16110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32 {
	a := m.M
	var p, H, b, I, J, K, L, h, N, q, O, P int32
	var Q, R, S, T, U, V, c, d, r, i, s, j, n, t, u, v float64
	var w, x, y, g, o, z, A, B, k, e, C, D, f, l, E, F float64
	var G float64
	p = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181277
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	if l0 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181278
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	J = Fn13598(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J != 0 {
		q = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181279
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181280
	if l2 == 0 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	R = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	S = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	T = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181281
	U = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	V = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	c = base.F64_sub(T, S)
	d = base.F64_sub(R, Q)
	r = math.Float64frombits(uint64(0x7ff0000000000000))
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	i = base.F64_abs(c)
	if base.F64_eq(i, r) != 0 {
		g = r
		goto a
	}
	s = math.Float64frombits(uint64(0x7ff0000000000000))
	j = base.F64_abs(d)
	if base.F64_eq(j, s) != 0 {
		g = s
		goto a
	}
	if base.F64_gt(i, j) != 0 {
		goto i
	}
	n = j
j:
	if base.F64_gt(n, float64(3.273390607896142e+150)) != 0 {
		goto k
	}
	if base.F64_lt(n, float64(3.054936363499605e-151)) == 0 {
		goto l
	}
	t = float64(4.149515568880993e+180)
	u = base.F64_mul(i, t)
	v = base.F64_mul(j, t)
	g = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(u, u), base.F64_mul(v, v))), float64(2.409919865102884e-181))
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	o = float64(0.5)
	z = base.F64_mul(base.F64_add(base.F64_mul(c, c), base.F64_mul(d, d)), o)
	A = float64(2)
	B = base.F64_abs(d)
	k = base.F64_add(base.F64_mul(base.F64_abs(c), base.F64_add(base.F64_mul(U, o), A)), base.F64_mul(B, base.F64_add(base.F64_mul(V, o), A)))
	e = base.F64_sub(z, k)
	if base.F64_ne(e, e) != 0 {
		D = e
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto d
	}
	f = k
m:
	l = base.F64_sub(base.F64_sub(z, base.F64_mul(l3, B)), base.F64_add(g, g))
	if base.F64_ne(f, f) != 0 {
		F = f
		goto g
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), l), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	G = l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181282
	h = Fn22911(m, 83225776)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = G
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	q = h
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return q
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
k:
	w = float64(2.409919865102884e-181)
	x = base.F64_mul(i, w)
	y = base.F64_mul(j, w)
	g = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(x, x), base.F64_mul(y, y))), float64(4.149515568880993e+180))
	goto a
i:
	n = i
	goto j
l:
	g = base.F64_sqrt(base.F64_add(base.F64_mul(c, c), base.F64_mul(d, d)))
	goto a
f:
	f = D
	goto m
d:
	if base.F64_ge(e, k) != 0 {
		goto o
	}
	C = k
p:
	D = C
	goto f
o:
	C = e
	goto p
g:
	G = F
	goto n
e:
	if base.F64_le(f, l) != 0 {
		goto q
	}
	E = l
r:
	F = E
	goto g
q:
	E = f
	goto r
}
func Fn16287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, l, b, n, g, d, o, p, q, r, j, s, k, h, e, t int32
	var u, v, w, x, y, c, f, z, A, B int32
	var C, D float64
	i = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179435
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179437
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn24721(m, g, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179439
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 == 5414 {
		k = d
		goto d
	}
	j = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
d:
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179441
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	e = Fn24721(m, h, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179442
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto e
	}
	c = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179443
	f = Fn22911(m, 83102656)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179444
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c != 0 {
		C = *(*float64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179445
		D = *(*float64)(unsafe.Add(a, uint32(c)+24))
		*(*float64)(unsafe.Add(a, uint32(f)+16)) = D
		*(*float64)(unsafe.Add(a, uint32(f)+8)) = C
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return f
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
e:
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if w&-2 == 5360 {
		c = e
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto c
}
func Fn16453(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, d, g, h, r, s, i, t, f, e int32
	var u, j, v, w, x, y, z, k, A, B, C int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146911
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = Fn16436(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146912
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146913
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((c+15)&-4)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146914
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146915
	h = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	r = Fn18272(m, d, h, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146916
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn18004(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		k = i
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146917
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146919
	e = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if e == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+160))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, e, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = y
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return k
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
}
func Fn16470(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, g, h, q, i, c, r, s, d, t, u int32
	var v, e, w, j, x, y, z, A, B, C, D, E int32
	var k int64
	_, _, _, _ = l, u, x, z
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 644970943873028
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = Fn1568(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150170
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn1583(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150171
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150173
	d = Fn1572(m, c, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150174
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150175
	u = Fn1586(m, d, 32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150176
	e = Fn1572(m, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150177
	if e == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150178
	x = Fn1586(m, e, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150179
	z = Fn1572(m, e, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 150180
	B = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn16600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, b, t, g, u, c, v, d, h, i, w, j, k, x, l int32
	var y, z, n, A, o, e, B, C, p, D, E int32
	var f, q int64
	_, _ = r, B
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 247587684745222
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	g = Fn16601(m, l0, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		p = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57647
	c = Fn22911(m, 83241808)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57649
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if d == w {
		goto b
	}
	k = Fn17649(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57650
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = Fn16602(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57651
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	Fn16577(m, c, l1, j, l2, l3, i, h, 0, k, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = b + 32
	q = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = q
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 57652
	Fn16603(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57654
	o = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	B = Fn3462(m, e, c, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = c
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 48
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
a:
	return 0
}
func Fn16625(m *base.Module) {
	a := m.M
	var j, n, b, o, d, p, q, r, e, s, t, c, u, v, f, g int32
	var w, k, x, h, i, y, l, z, A, B int32
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 676904025718786
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	d = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == j {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+72))
	e = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157605
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157606
	c = Fn22907(m, 82492552, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157607
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == v {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157608
	if g < 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= g {
		goto c
	}
	k = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(k+g<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157609
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == x {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157610
	if i < 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(y <= i) {
		l = 2
		*(*int32)(unsafe.Add(a, uint32(k+i<<(uint(l)%32)))) = l
		z = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
c:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn16908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, e, l, n, o, p, q, r, s int32
	var t, u, v, d, w, x, y, z, A, B, C, D, E, F int32
	_, _, _, _, _, _ = f, o, q, t, y, A
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62758
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62759
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62760
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62761
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	e = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = *(*int32)(unsafe.Add(a, _consts[100]))
	o = Fn1723(m, c, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62763
	q = Fn1723(m, c, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = *(*int32)(unsafe.Add(a, _consts[101]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62765
	v = *(*int32)(unsafe.Add(a, _consts[102]))
	d = Fn15667(m, l2, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62766
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	x = *(*int32)(unsafe.Add(a, _consts[103]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62767
	A = Fn1723(m, c, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62768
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
func Fn16979(m *base.Module, l0 int32) {
	a := m.M
	var n, o, b, p, q, c, r, h, i, s, j, t, u, v, d, w int32
	var k, e, f, g, x, l, y, z, A int32
	var B, C float64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 642247934607363
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	c = Fn16957(m, l0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149537
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == 0 {
		goto b
	}
	i = Fn16958(m, c, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149539
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+228))
	d = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, c, j, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149540
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149541
	B = *(*float64)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149543
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	C = Fn15477(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149545
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if f == l {
		goto b
	}
	Fn16980(m, f, k, base.F64_add(B, C))
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn16998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, g, d, n, o, p, q, c, r, h, s, t, u int32
	var v, w, x, y, z, A, e, B, C, D, E, F, G, f, i, H int32
	var I int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 559020058345475
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == j {
		goto b
	}
	d = Fn4076(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130159
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+224))
	c = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130160
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130161
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	i = 0
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return i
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130162
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	e = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130163
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		f = x
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-6227) {
		f = e
		goto c
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
c:
	if f != l1 {
		h = f
		goto d
	}
	i = h
	goto f
}
func Fn17101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, g, b, h, i, j, d, k, l, n, o, p, q, r, e, s int32
	var t, u, v, w, x, y, z, A, f, B, C, D, E, F, G int32
	var H, I, J, K float64
	c = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	d = 2048
	k = base.I32_div_s(l0-j, d)
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = base.I32_div_s(l0-n, d)
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l5
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = base.I32_div_s(l0-q, d)
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148533
	if l3 == c {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if s == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148535
	H = Fn17099(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148536
	I = Fn17102(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn16954(m, l7, H, I)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
d:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = base.I32_div_s(l0-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148538
	J = Fn17099(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148539
	K = Fn17102(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn16955(m, l7, J, K)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = z
		goto d
	}
a:
	return
}
func Fn17311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, i, d, p, q, r, e, f, s, t, j, k, l, g int32
	var u, v, w, x, n, y int32
	var c float64
	_ = q
	h = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 650833574232065
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 650807804428289
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if d == h {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	r = *(*int32)(unsafe.Add(a, _consts[104]))
	if p != r {
		n = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151536
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	f = Fn16991(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151538
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	c = Fn15477(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto d
	}
	l = base.I32_trunc_sat_f64_s(c)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151539
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151540
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	g = Fn7812(m, l1, l, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151542
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn7816(m, g, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = x
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 48
	return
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
b:
	return
d:
	if base.F64_gt(c, float64(0)) != 0 {
		goto f
	}
	j = -2147483648
g:
	if base.F64_ne(c, c) != 0 {
		goto h
	}
	k = j
i:
	l = k
	goto e
f:
	j = 2147483647
	goto g
h:
	k = 0
	goto i
}
func Fn17615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 802858236641280
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[106]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = c | 1
	Fn17616(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn17616(m *base.Module) {
	a := m.M
	var g, h, b, i, c, j, d, k, e, l, f, n, o, p int32
	_, _ = g, o
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 186931
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 83280688)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186932
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn18204(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn18204(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186934
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = 0
	Fn17615(m, c, d, e, f, f, float64(0))
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 0
		*(*int32)(unsafe.Add(a, _consts[107])) = c
		p = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = p
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, q, b, i, j, d, e, f, k, c, r, s, g, t, u, v int32
	var l, w, n, x, y, o, p, z int32
	_ = u
	h = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43665
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l2 == h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j < 1 {
		o = h
		p = i
		goto c
	}
	d = j + -1
	e = (l2 + 15) & -4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43666
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43667
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43668
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43669
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43670
	g = Fn1572(m, c, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43672
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = Fn1572(m, g, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43673
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43674
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn17676(m, l0, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	if d != 0 {
		d = d + -1
		e = e + 4
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = n
	p = y
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return o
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
func Fn17930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, b, l, e, f, n, o, p, q, c, r, g, s, t, u int32
	var d, v, h, i, w, x, y, z, A, B, C int32
	var D float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177716
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177717
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn17493(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177718
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177719
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+192))
	c = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177721
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+192))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177722
	if e == h {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177723
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn13825(m, D)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177725
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+120))
	m.T0[z].(func(*base.Module, int32, int32))(m, d, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
func Fn18177(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, d, p, q, r, e, f, s, t, u, g, h int32
	var v, w, x, i, j, y, z, A, k, B, C int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194287140601857
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45238
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[108]))
	q = Fn1736(m, d, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45239
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45241
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[109]))
	t = Fn1736(m, f, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45242
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45244
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[110]))
	w = Fn1736(m, h, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45245
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45247
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[111]))
	z = Fn1736(m, j, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto c
	}
	k = 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return k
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
	k = 1
	goto d
b:
	return 0
}
func Fn18178(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, c, d, p, q, r, e, f, s, t, u, g, h int32
	var v, w, x, i, j, y, z, A, k, B, C int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194338680209409
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[112]))
	q = Fn1736(m, d, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45251
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45253
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[113]))
	t = Fn1736(m, f, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45254
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45256
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[114]))
	w = Fn1736(m, h, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45257
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	z = Fn1736(m, j, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto c
	}
	k = 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return k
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
	k = 1
	goto d
b:
	return 0
}
func Fn18237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, o, b, h, d, p, q, i, r, j, k, e, s, c, t int32
	var u, v, f, w, x, y, z, l, A, B, C int32
	_, _ = n, y
	g = l1
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l0 == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if 63 < uint32(l0) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49630
	d = Fn22911(m, 83302560)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = q
	k = d
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49632
	e = Fn22911(m, 82573472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49633
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49634
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49635
	v = *(*int32)(unsafe.Add(a, _consts[116]))
	f = Fn1572(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		goto e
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
b:
	if g != 0 {
		goto f
	}
	i = 89444676
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = h
	k = r
	goto d
a:
	return 0
f:
	i = 89444672
	goto g
e:
	y = Fn1626(m, f, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49638
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn1605(m, e, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 49640
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18386(m *base.Module, l0 int32) float64 {
	a := m.M
	var p, q, b, h, i, e, c, d, r, s, t, u, v, w, f, g int32
	var x, y, z, j, A, B, C, D, k, E int32
	var l, n, o float64
	_, _ = p, y
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	l = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_ne(l, float64(5e-324)) != 0 {
		k = h
		o = l
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91727
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91728
	d = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91729
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91731
	s = Fn1709(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn1571(m, d, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91732
	v = Fn1709(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < 1 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91733
	g = Fn1702(m, c, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 46 {
		goto f
	}
	if uint32(g+-58) < 4294967286 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91734
	y = Fn1586(m, d, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91732
	j = f + 1
	A = Fn1709(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j < A {
		f = j
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91735
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn21108(m, d, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = n
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = D
	o = n
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return o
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
	return float64(0)
}
func Fn18459(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, c, n, e, o, p, q, r, s, t, u int32
	var v, f, g, w, x, y, z, h, A, B int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 169519
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	d = *(*int32)(unsafe.Add(a, _consts[117]))
	if d&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = d | 1
	Fn18475(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169520
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169521
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	c = Fn5827(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169522
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169523
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if o&1 != 0 {
		goto e
	}
	Fn9366(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	q = *(*int32)(unsafe.Add(a, _consts[119]))
	if e != q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169524
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = Fn5813(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169525
	t = Fn5548(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[120]))
	if t != v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169526
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn17649(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169527
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	x = Fn18476(m, f, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return h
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
b:
	z = *(*int32)(unsafe.Add(a, _consts[121]))
	h = z
	goto f
}
func Fn18610(m *base.Module) {
	a := m.M
	var e, f, b, g, c, h, i, j int32
	var d int64
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113733
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 83320176)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	i = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = c
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
}
func Fn18698(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var f, i, b, j, c, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w int32
	var x, y, g, h float64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189723
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l4 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189724
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l3 == 0 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189725
	y = *(*float64)(unsafe.Add(a, uint32(l4)+16))
	g = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189726
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l2, h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l1, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189727
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189728
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189729
	e = Fn22911(m, 83119296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189730
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(y, h)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(x, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189732
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, d, e)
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
func Fn18706(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var f, i, b, j, c, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w int32
	var x, y, g, h float64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189844
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l4 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189845
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l3 == 0 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189846
	y = *(*float64)(unsafe.Add(a, uint32(l4)+16))
	g = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l2, h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l1, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189848
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189849
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189850
	e = Fn22911(m, 83119296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189851
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(y, h)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(x, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189853
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, d, e)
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
func Fn18791(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var f, i, b, j, c, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w int32
	var x, y, g, h float64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189880
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l4 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189881
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l3 == 0 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189882
	y = *(*float64)(unsafe.Add(a, uint32(l4)+16))
	g = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189883
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l2, h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l1, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189884
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189885
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189886
	e = Fn22911(m, 83119296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(y, h)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(x, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189889
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, d, e)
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
func Fn18805(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var f, i, b, j, c, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w int32
	var x, y, g, h float64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190028
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l4 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190029
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l3 == 0 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190030
	y = *(*float64)(unsafe.Add(a, uint32(l4)+16))
	g = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	c = Fn22911(m, 83039216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190031
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l2, h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l1, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190032
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190033
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190034
	e = Fn22911(m, 83119296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190035
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_sub(y, h)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(x, g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190037
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+120))
	m.T0[t].(func(*base.Module, int32, int32))(m, d, e)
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
func Fn18817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, b, j, k, f, l, n, o, c, p, g, q, r, s, d int32
	var t, u, v, w, x, y, z, A, e, B, C, D int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171268
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn18404(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171269
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171270
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn5543(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171271
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	y = *(*int32)(unsafe.Add(a, _consts[123]))
	if c == y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171272
	e = Fn22911(m, 82573472)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171273
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171274
	Fn22925(m, e)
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
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18987(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, c, d, q, f, r, g, s, h, t, i, u int32
	var j, e, v, w, x, y, z, A, B, C, D int32
	var k int64
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 736904718843909
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	Fn18404(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171576
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if c == 0 {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171577
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = Fn18986(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171579
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if d == 0 {
		goto b
	}
	g = Fn17680(m, d, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171580
	h = Fn13355(m, c, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 171581
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171583
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == u {
		goto b
	}
	v = Fn12499(m, e, h, j, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[9]))
		z = *(*int32)(unsafe.Add(a, _consts[10]))
		A = base.I32_div_s(l0-z, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
		B = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = B
		C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
		m.G0 = b + 48
		return
	}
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
}
func Fn19030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, k, b, l, d, n, o, p, c, q, r, e, f, s, t, u int32
	var g, v, w, x, h, y, z, A, B, C, D, E, F int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 746534035521540
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d = Fn22911(m, 83285864)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173817
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4617315517961601024
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173818
	o = Fn25510(m, 83283184)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173820
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == r {
		goto b
	}
	f = Fn16831(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 173821
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173822
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	t = Fn17680(m, l4, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173823
	h = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	y = Fn17997(m, d, c, h, l3, l1, l2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		C = *(*int32)(unsafe.Add(a, _consts[10]))
		D = base.I32_div_s(l0-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn19198(m *base.Module) {
	a := m.M
	var k, l, b, n, e, o, p, q, f, c, r, d, s, g, t, u int32
	var h, i, j, v, w, x, y, z, A, B, C int32
	var D, E int64
	_ = x
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10032
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = *(*int32)(unsafe.Add(a, _consts[126]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = e | 1
	Fn19198(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10033
	p = *(*int32)(unsafe.Add(a, _consts[127]))
	q = *(*int32)(unsafe.Add(a, _consts[128]))
	f = 0
	c = Fn5117(m, p, q, 1, 8, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10034
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn5127(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10035
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn5133(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10036
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = *(*int32)(unsafe.Add(a, _consts[129]))
	h = 0
	i = -1
	j = Fn5102(m, u, h, g, h, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn5103(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10038
	y = *(*int32)(unsafe.Add(a, _consts[131]))
	D = Fn19274(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10039
	A = *(*int32)(unsafe.Add(a, _consts[133]))
	E = Fn19274(m, A)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int64)(unsafe.Add(a, _consts[134])) = E
		C = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn19486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, e, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12610
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82645600)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12612
	d = Fn22911(m, 82645600)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12613
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3393(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12614
	e = Fn22911(m, 82648584)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12615
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3962(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12616
	B = Fn22911(m, 83364688)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[9]))
		F = *(*int32)(unsafe.Add(a, _consts[10]))
		G = base.I32_div_s(l0-F, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
		H = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn19528(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, c, n, o, p, g, q, d, r, s, e int32
	var t, u, v, w, x, y, z, A, B, C, h, D, E int32
	_ = u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 19431
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = *(*int32)(unsafe.Add(a, _consts[135]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = f | 1
	Fn19510(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19432
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19433
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19434
	n = *(*int32)(unsafe.Add(a, _consts[136]))
	o = Fn1952(m, c, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19435
	g = Fn19516(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19436
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19437
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19438
	e = Fn1572(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	u = Fn1586(m, e, 10)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 19441
	w = Fn1573(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return h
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19443
	y = *(*int32)(unsafe.Add(a, _consts[136]))
	z = Fn1709(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn1703(m, c, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
	goto e
}
func Fn19631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, g, h, i, j, c, o, p, e, q, r, d, s, t int32
	var u, v, w, x, k, y, f, z, A, B int32
	_, _ = t, w
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130047314755586
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if l2 == l {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30280
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30282
	e = Fn1572(m, c, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[137]))
	d = Fn1572(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30285
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30286
	t = Fn1626(m, d, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30287
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	w = Fn1572(m, d, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30288
	k = Fn1573(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30289
	f = Fn23465(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30291
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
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
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	m.G0 = b + 32
	return h
a:
	return 0
}
func Fn19690(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, t, b, k, l, n, o, u, v, e, c, d, f, w, x, y int32
	var z, A, p, g, B, C, D, E, F, G, q, r, h, s, H, i int32
	var I int32
	var J int64
	j = 0
	t = m.G0
	b = t - 192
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
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	e = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = u
	d = b + 176
e:
	if c != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 11419
	f = Fn22911(m, 83356584)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 11420
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	Fn19386(m, f, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 11421
	Fn19387(m, f, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 192
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto h
a:
	G = int32(m.ExcTag)
	J = int64(m.ExcVals[0])
	m.ExcPending = 0
	if G == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(A)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if c != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 11422
	g = Fn22911(m, 83355544)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 11423
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	C = *(*int32)(unsafe.Add(a, _consts[139]))
	Fn19355(m, g, C, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 11424
	Fn22925(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	Fn95(m, p, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	q = int32(J)
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if s == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H == b {
		goto l
	}
	i = 0
m:
	if i != 0 {
		goto n
	}
	Fn95(m, h, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = i
	l = r
	n = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = s
	goto m
}
func Fn19924(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, o, p, c, q, r, s, t, u int32
	var g, v, e, w, x, y, z, A, B, C, D, E, F, G, f, H int32
	var I int32
	_ = y
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15363
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+208))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15365
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+144))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return f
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15370
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+68))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
	goto c
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		f = g
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 15366
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15367
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15368
	y = Fn1626(m, e, v)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15369
	A = Fn1573(m, e)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = A
		goto c
	}
a:
	return 0
d:
	if c != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn20305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, c, p, q, r, s, f, t, g int32
	var h, u, v, w, x, y, z, A, B, d, C, D, E, F int32
	e = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14849
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l4 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14850
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	c = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l4, k)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14853
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[11]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14854
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14855
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+184))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l2, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14856
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	d = Fn22911(m, 83387520)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(y != D)
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 48
	return d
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
func Fn20322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, c, n, e, o, p, q, r, f, s, t, g, u, v, h int32
	var w, x, y, i, j, z, A, B, k, C, b, D int32
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 212965953372160
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	e = *(*int32)(unsafe.Add(a, _consts[140]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = e | 1
	Fn20321(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	if 59 < l0 {
		goto d
	}
	switch l0 + -38 {
	case 0:
		goto e
	case 1, 2, 3, 6, 7, 8:
		b = d
		goto a
	case 4:
		goto f
	case 5:
		goto g
	case 9:
		goto h
	default:
	}
	if l0 != 33 {
		b = d
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	if l1 == 61 {
		goto i
	}
	f = q
j:
	b = f
a:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = c + 16
	return b
c:
	return 0
f:
	C = *(*int32)(unsafe.Add(a, _consts[145]))
	b = C
	goto a
k:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[142]))
	if l1 == 124 {
		goto l
	}
	k = A
m:
	b = k
	goto a
n:
	if l1 == 61 {
		goto o
	}
	j = 89447012
p:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	b = z
	goto a
q:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[141]))
	if l1 == 61 {
		goto r
	}
	i = x
s:
	b = i
	goto a
t:
	if l1 == 61 {
		goto u
	}
	h = 89447004
v:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	b = w
	goto a
h:
	v = *(*int32)(unsafe.Add(a, _consts[147]))
	b = v
	goto a
g:
	u = *(*int32)(unsafe.Add(a, _consts[146]))
	b = u
	goto a
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[144]))
	if l1 == 38 {
		goto w
	}
	g = s
x:
	b = g
	goto a
d:
	switch l0 + -60 {
	case 0:
		goto t
	case 1:
		goto q
	case 2:
		goto n
	default:
	}
	if l0 == 124 {
		goto k
	}
	if l0 != 8274 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[143]))
	b = p
	goto a
i:
	f = r
	goto j
w:
	g = t
	goto x
u:
	h = 89447000
	goto v
r:
	i = y
	goto s
o:
	j = 89447008
	goto p
l:
	k = B
	goto m
}
func Fn20555(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.M
	var i, j, b, k, f, l, n, o, p, c, q, e, r, g, s, t int32
	var u, v, d, w, h, x, y, z, A, B, C, D int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161190
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = Fn12063(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161191
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161192
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+192))
	c = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161193
	e = Fn20554(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161195
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	g = Fn18269(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+192))
	d = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161198
	h = Fn13825(m, base.F64_sub(l3, l2))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+120))
	m.T0[A].(func(*base.Module, int32, int32))(m, d, h)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = C
		m.G0 = b + 32
		return
	}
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
}
func Fn20662(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, n, c, o, e, p, q, r, g, s int32
	var t, u, f, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77451
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = Fn22911(m, 83201928)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77452
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	l = Fn25510(m, 83183456)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77453
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn22911(m, 83202184)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77454
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	q = *(*int32)(unsafe.Add(a, _consts[149]))
	Fn15622(m, e, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(g)
	f = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77455
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	v = Fn15629(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77456
	B = Fn20665(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77457
	Fn15239(m, d, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn20714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, e, j, k, d, l, c, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_, _, _, _, _, _ = f, q, s, v, x, A
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77939
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = *(*int32)(unsafe.Add(a, _consts[150]))
	e = Fn20715(m, i, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77940
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77941
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	d = Fn15667(m, l2, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77942
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77944
	p = *(*int32)(unsafe.Add(a, _consts[151]))
	q = Fn1723(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77945
	s = Fn1723(m, c, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77946
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[152]))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77947
	x = Fn1723(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77948
	z = *(*int32)(unsafe.Add(a, _consts[101]))
	A = Fn1723(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77949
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
func Fn20863(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var k, q, b, r, e, s, d, t, u, v, f, w, x, y, z, l int32
	var A, h, B, C, D, E, F, G, H, I, J int32
	var n, c, K, L, g, o, p, i, j float64
	k = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 756622913699842
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == k {
		goto b
	}
	n = float64(0)
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if s == 0 {
		j = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176167
	d = Fn3477(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176168
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176169
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(u < v) == 0 {
		j = n
		goto d
	}
	c = float64(0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176170
	f = Fn3478(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-6725) {
		h = f
		goto g
	}
	l = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	h = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176173
	K = Fn20556(m, h, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176174
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+140))
	L = m.T0[E].(func(*base.Module, int32, int32) float64)(m, l0, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = base.F64_sub(K, L)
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
	i = g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176169
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G < H {
		c = i
		goto f
	}
	j = i
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
a:
	return float64(0)
e:
	i = p
	goto h
c:
	if base.F64_ge(c, g) != 0 {
		goto i
	}
	o = g
j:
	p = o
	goto e
i:
	o = c
	goto j
}
func Fn21023(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, g, r, h, s, d, e, t, u, v, w int32
	var i, x, j, k, y, z, A, l, B, f, C, D, E, F, G, H int32
	var I int32
	_ = z
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44749
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	c = Fn22911(m, 82646704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44750
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn3617(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44751
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == h {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s < 1 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44752
	e = Fn3618(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44755
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-1403) < 2 {
		j = e
		goto e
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
e:
	k = Fn19197(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44756
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	z = Fn3621(m, c, d, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = d + 1
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l < B {
		d = l
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44757
	f = Fn22911(m, 83434128)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[9]))
		F = *(*int32)(unsafe.Add(a, _consts[10]))
		G = base.I32_div_s(f-F, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
		H = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return f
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
func Fn21226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, d, g, c, s, t, u, h, v, w int32
	var x, e, f, i, y, j, z, k, A, B, C, D, E int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 97998
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if p&1 != 0 {
		goto c
	}
	Fn21199(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98000
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == r {
		goto b
	}
	g = 0
	c = Fn15345(m, d, l4, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98001
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98002
	t = Fn15595(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = l4
		f = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98003
	h = Fn15347(m, c, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98004
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	w = Fn15347(m, c, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = h
	f = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98005
	i = Fn5530(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98006
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn12457(m, i, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98007
	k = Fn18063(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98008
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	B = Fn21197(m, l0, l1, l2, l3, j, k, l5, l6)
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
func Fn21297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, f, r, d, s, t int32
	var g, u, v, w, e, x, y, z, A, B, C, D int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 6359
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = Fn22911(m, 83442640)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6360
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if l&1 != 0 {
		goto b
	}
	Fn21199(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6361
	o = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if o&1 != 0 {
		goto c
	}
	Fn9366(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6362
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn5500(m, c, l2, f, q, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6363
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 82673568)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn4057(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6365
	e = Fn22911(m, 82646704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[9]))
		B = *(*int32)(unsafe.Add(a, _consts[10]))
		C = base.I32_div_s(c-B, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
		*(*int32)(unsafe.Add(a, uint32(c)+92)) = e
		D = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn21460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, k, c, l, n, e, o, p, q, d, r, s int32
	var f, t, u, v, w, x, y, z, A, B, C int32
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
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+173)))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190400
	if l1 == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+173)))
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190401
	c = Fn22911(m, 83450944)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190402
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = *(*int32)(unsafe.Add(a, _consts[157]))
	e = Fn21408(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190403
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1605(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190404
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(base.B2i32(uint32(C+-2) < 7))
	m.G0 = b + 32
	return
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190405
	d = Fn22911(m, 83450944)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190406
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	s = *(*int32)(unsafe.Add(a, _consts[156]))
	f = Fn21408(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190407
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1605(m, d, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190408
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, d)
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
func Fn21520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, b, c, i, j, e, k, f, l, n, o, g, u, p, q int32
	var v, w, x, y, z, A, B, h, r, C, D, d, E int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if l2 < s {
		d = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 56502
	if l1 == 0 {
		goto c
	}
	if l3 < 0 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i < l2 {
		d = c
		goto a
	}
	if l3 == 0 {
		d = c
		goto a
	}
	j = l3 + l2
	if j < 0 {
		d = c
		goto a
	}
	if i < j {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56503
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = k + l3
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f <= l {
		h = e
		r = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56505
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = l << 1
	if f < n {
		goto e
	}
	o = f
f:
	g = Fn22907(m, 82491528, o)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56506
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1608(m, p, q, g, q, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = g
	r = B
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56507
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1608(m, l1, l2, h, r, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = D
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return l0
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
e:
	o = n
	goto f
b:
	return 0
}
func Fn21752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, e, l, n, c, o, p, q, f, g, r, h, d int32
	var s, t, u, v, w int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 190285
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[158]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = e | 1
	Fn21753(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190286
	Fn21424(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 7
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190287
	if l1 == c {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_extend_i32_s(f)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190288
	g = *(*int32)(unsafe.Add(a, _consts[159]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = g | 1
	Fn21704(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190289
	h = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn22911(m, 83466272)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn21717(m, d, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190292
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	Fn21410(m, l0, h, d)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 32
		return
	}
a:
	return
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
func Fn21869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, f, c, e, g, q, d, r, h, s, t, u, i, v int32
	var j, k, w, x, y, l, n, z, A, B int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200620
	g = Fn1902(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = Fn3383(m, e, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200623
	if d == h {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1559) < 2 {
		j = d
		goto e
	}
	i = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
e:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 200624
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200625
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= k {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = x
	n = (c+15)&-4 + k<<2
f:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return z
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200626
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200627
	if l1 < 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= l1 {
		goto c
	}
	l = f
	n = (c+15)&-4 + l1<<2
	goto f
a:
	return 0
}
func Fn21899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, f, c, e, g, q, d, r, h, s, t, u, i, v int32
	var j, k, w, x, y, l, n, z, A, B int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200612
	g = Fn1902(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200613
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = Fn3383(m, e, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200615
	if d == h {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1559) < 2 {
		j = d
		goto e
	}
	i = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
e:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 200616
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200617
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= k {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = x
	n = (c+15)&-4 + k<<2
f:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return z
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200618
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200619
	if l1 < 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= l1 {
		goto c
	}
	l = f
	n = (c+15)&-4 + l1<<2
	goto f
a:
	return 0
}
func Fn22308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, c, q, d, r, s, g, h, t, i, u int32
	var j, e, v, w, x, y, z, A, B, C, D, E int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 845498671955972
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = *(*int32)(unsafe.Add(a, _consts[161]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = f | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196859
	c = Fn22911(m, 83487616)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196860
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196861
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196862
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 1 {
		goto b
	}
	g = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22520(m, d, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196864
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if u <= j {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196866
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e != 0 {
		goto e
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
a:
	return 0
e:
	x = Fn1702(m, e, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 196867
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return c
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
}
func Fn22309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, f, p, c, q, d, r, s, g, h, t, i, u int32
	var j, e, v, w, x, y, z, A, B, C, D, E int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 845541621628932
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = *(*int32)(unsafe.Add(a, _consts[161]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = f | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196869
	c = Fn22911(m, 83487616)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196870
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196871
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196872
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 1 {
		goto b
	}
	g = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196873
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22520(m, d, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196874
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if u <= j {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196876
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e != 0 {
		goto e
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
a:
	return 0
e:
	x = Fn1702(m, e, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 196877
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(z)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return c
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
}
func Fn22330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, s, t int32
	var h, u, v, w, x, y, z, A int32
	var i int64
	_, _ = j, u
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 851245338198020
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198197
	c = Fn22911(m, 83496800)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198198
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198199
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 != 0 {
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198200
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	f = Fn22527(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198201
	g = 0
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+49)))
	Fn22530(m, d, l0, f, g, g, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198202
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 886180602183680
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return c
}
func Fn22332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, s, t int32
	var h, u, v, w, x, y, z, A int32
	var i int64
	_, _ = j, u
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 851503036235780
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198257
	c = Fn22911(m, 83500128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198258
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198259
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 != 0 {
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198260
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	f = Fn22527(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198261
	g = 0
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+49)))
	Fn22530(m, d, l0, f, g, g, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198262
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 889650935758848
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return c
}
func Fn22334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, s, t int32
	var h, u, v, w, x, y, z, A int32
	var i int64
	_, _ = j, u
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 851382777151492
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198229
	c = Fn22911(m, 83499872)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198230
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198231
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 != 0 {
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198232
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	f = Fn22527(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198233
	g = 0
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+49)))
	Fn22530(m, d, l0, f, g, g, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198234
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 889693885431808
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return c
}
func Fn22423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, d, n, o, f, p, q, g, c, r, s int32
	var t, h, u, v, w, x int32
	_, _ = i, s
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198383
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = e | 1
	Fn22516(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198384
	d = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198385
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198386
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	f = Fn22527(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198387
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198388
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 83495776)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198389
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 888852071841792
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 48
	return c
}
func Fn22424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, d, l, n, f, o, p, g, c, q, r int32
	var s, t, u, v, w, x int32
	_, _ = h, r
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198397
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198398
	d = Fn22911(m, 83494752)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198399
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198400
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	f = Fn22527(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198402
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 83495776)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198403
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 888852071841792
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 48
	return c
}
func Fn22425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, d, l, n, f, o, p, g, c, q, r int32
	var s, t, u, v, w, x int32
	_, _ = h, r
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198390
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198391
	d = Fn22911(m, 83494752)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198392
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198393
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	f = Fn22527(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198394
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198395
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 83495776)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198396
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 888852071841792
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 48
	return c
}
func Fn22426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, d, l, n, f, o, p, g, c, q, r int32
	var s, t, u, v, w, x int32
	_, _ = h, r
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198404
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = e | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198405
	d = Fn22911(m, 83494752)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198406
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198407
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	f = Fn22527(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198408
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn22521(m, d, l0, f, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198409
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 83495776)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198410
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 888852071841792
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 6
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 48
	return c
}
func Fn22430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, c, l, e, n, o, g, p, d, q, r int32
	var s, t, u, v, w, x int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198422
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f = *(*int32)(unsafe.Add(a, _consts[161]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = f | 1
	Fn22516(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198423
	c = Fn22911(m, 83500640)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198424
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83494752)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198425
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198426
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198427
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn22520(m, e, l0, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198428
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198429
	if d != 0 {
		goto e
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
a:
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return c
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
}
func Fn22443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, e, p, c, q, d, r, s, f, g, t, h, u int32
	var i, j, v, w, x, y, z int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 853001979822084
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = e | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198606
	c = Fn22911(m, 83476992)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198607
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198608
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198609
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 2 {
		goto b
	}
	f = (l1 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198610
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn22520(m, d, l0, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198611
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u <= 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198612
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = Fn21983(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198613
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn21977(m, c, h, 0, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn22461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, f, o, c, p, g, q, d, r, s, h, t, i int32
	var e, u, v, w, x int32
	var j int64
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 853521670864901
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = *(*int32)(unsafe.Add(a, _consts[161]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = f | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198727
	c = Fn22911(m, 83477256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198728
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198729
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = Fn22543(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198730
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	d = Fn22911(m, 83494752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198731
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198732
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198733
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Fn22520(m, d, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198734
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn21989(m, c, g, e, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 48
		return c
	}
a:
	return 0
d:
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
}
func Fn22462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, f, o, c, p, g, q, d, r, s, h, t, i int32
	var e, u, v, w, x int32
	var j int64
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 853560325570565
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = *(*int32)(unsafe.Add(a, _consts[161]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = f | 1
	Fn22516(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198736
	c = Fn22911(m, 83477256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198737
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198738
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = Fn22543(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198739
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	d = Fn22911(m, 83494752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198740
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198741
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198742
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Fn22520(m, d, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198743
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn21989(m, c, g, i, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 48
		return c
	}
a:
	return 0
d:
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
}
func Fn22477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, c, o, p, g, q, r, h, s, t, d int32
	var u, v, w, e, x, i, y, z int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198946
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, _consts[161]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = f | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198947
	c = Fn22911(m, 83499616)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198948
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	p = *(*int32)(unsafe.Add(a, _consts[162]))
	g = Fn22523(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198949
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	r = *(*int32)(unsafe.Add(a, _consts[162]))
	h = Fn22523(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198950
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22552(m, c, g, h, 5, float32(5.2), 0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198951
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 83493472)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198952
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn22288(m, d, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198953
	Fn22522(m, d, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198954
	e = Fn22911(m, 83498336)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198955
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	i = 3
	Fn22541(m, e, i, i, d)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = z
		m.G0 = b + 32
		return e
	}
a:
	return 0
}
func Fn22493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, c, o, d, p, q, f, r, g, s, t int32
	var h, u, v, w, x, y, z, A int32
	var i int64
	_, _ = j, u
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 855480175951876
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = e | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199183
	c = Fn22911(m, 83502432)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199184
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199185
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 != 0 {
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199186
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	f = Fn22527(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199187
	g = 0
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+49)))
	Fn22530(m, d, l0, f, g, g, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199188
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 895268752982016
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 48
	return c
}
func Fn22559(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32) {
	a := m.M
	var q, r, b, s, f, t, g, h, i, j, k, l, n, o, p, u int32
	var v int32
	var c, d, e float64
	_ = q
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 886253616627712
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	f = *(*int32)(unsafe.Add(a, _consts[163]))
	if f&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = f | 1
	Fn22582(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 206348
	c = base.F64_add(base.F64_promote_f32(base.F32_mul(l1, float32(255))), float64(0.5))
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto c
	}
	i = base.I32_trunc_sat_f64_s(c)
d:
	d = base.F64_add(base.F64_promote_f32(base.F32_mul(l2, float32(255))), float64(0.5))
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto e
	}
	l = base.I32_trunc_sat_f64_s(d)
f:
	e = base.F64_add(base.F64_promote_f32(base.F32_mul(l3, float32(255))), float64(0.5))
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto g
	}
	p = base.I32_trunc_sat_f64_s(e)
h:
	Fn22583(m, l0, i, l, p, 255)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = v
		m.G0 = b + 16
		return
	}
b:
	return
c:
	if base.F64_gt(c, float64(0)) != 0 {
		goto i
	}
	g = -2147483648
j:
	if base.F64_ne(c, c) != 0 {
		goto k
	}
	h = g
l:
	i = h
	goto d
i:
	g = 2147483647
	goto j
k:
	h = 0
	goto l
e:
	if base.F64_gt(d, float64(0)) != 0 {
		goto m
	}
	j = -2147483648
n:
	if base.F64_ne(d, d) != 0 {
		goto o
	}
	k = j
p:
	l = k
	goto f
m:
	j = 2147483647
	goto n
o:
	k = 0
	goto p
g:
	if base.F64_gt(e, float64(0)) != 0 {
		goto q
	}
	n = -2147483648
r:
	if base.F64_ne(e, e) != 0 {
		goto s
	}
	o = n
t:
	p = o
	goto h
q:
	n = 2147483647
	goto r
s:
	o = 0
	goto t
}
func Fn22623(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var w, J, b, K, L, j, N, e, O, P, Q, R, k, S, T, U int32
	var V, W, X, l, n float32
	var Y, x, c, d, o, f, p, g, y, q, r, z, A, B, Z, C float64
	var aa, D, s, h, t, i, E, u, v, F, G, H, ab, I, ac float64
	w = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 898648892243970
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	if l0 == w {
		goto a
	}
	Fn21924(m, l0, l1, l2, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209235
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	Fn21923(m, j, l1, l2, l3, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209236
	if l1 == 0 {
		goto a
	}
	V = *(*float32)(unsafe.Add(a, uint32(l0)+88))
	W = *(*float32)(unsafe.Add(a, uint32(l0)+72))
	X = *(*float32)(unsafe.Add(a, uint32(l0)+84))
	Y = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209237
	x = base.F64_neg(Y)
	l = base.F32_add(l2, base.F32_sub(X, W))
	c = base.F64_promote_f32(l)
	n = base.F32_sub(l3, V)
	d = base.F64_promote_f32(n)
	o = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	f = Fn25650(m, x)
	a = m.M
	p = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	g = Fn25663(m, x)
	a = m.M
	y = base.F64_sub(base.F64_mul(p, g), base.F64_mul(f, o))
	*(*float64)(unsafe.Add(a, uint32(l1)+40)) = y
	q = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	r = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	z = base.F64_sub(base.F64_mul(g, q), base.F64_mul(f, r))
	*(*float64)(unsafe.Add(a, uint32(l1)+32)) = z
	A = base.F64_add(base.F64_mul(g, o), base.F64_mul(f, p))
	*(*float64)(unsafe.Add(a, uint32(l1)+24)) = A
	B = base.F64_add(base.F64_mul(g, r), base.F64_mul(f, q))
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = B
	Z = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	C = base.F64_neg(d)
	*(*float64)(unsafe.Add(a, uint32(l1)+56)) = base.F64_add(base.F64_add(Z, base.F64_add(base.F64_mul(c, o), base.F64_mul(d, p))), base.F64_sub(base.F64_mul(y, C), base.F64_mul(c, A)))
	aa = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	*(*float64)(unsafe.Add(a, uint32(l1)+48)) = base.F64_add(base.F64_add(aa, base.F64_add(base.F64_mul(c, r), base.F64_mul(d, q))), base.F64_sub(base.F64_mul(z, C), base.F64_mul(c, B)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209239
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+100))
	m.T0[Q].(func(*base.Module, int32, int32, float32, float32))(m, e, l1, l, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209241
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto a
	}
	Fn21923(m, k, l1, l, n, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209242
	D = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	s = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	h = Fn25650(m, D)
	a = m.M
	t = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	i = Fn25663(m, D)
	a = m.M
	E = base.F64_sub(base.F64_mul(t, i), base.F64_mul(h, s))
	*(*float64)(unsafe.Add(a, uint32(l1)+40)) = E
	u = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	v = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	F = base.F64_sub(base.F64_mul(i, u), base.F64_mul(h, v))
	*(*float64)(unsafe.Add(a, uint32(l1)+32)) = F
	G = base.F64_add(base.F64_mul(i, s), base.F64_mul(h, t))
	*(*float64)(unsafe.Add(a, uint32(l1)+24)) = G
	H = base.F64_add(base.F64_mul(i, v), base.F64_mul(h, u))
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = H
	ab = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	I = base.F64_neg(d)
	*(*float64)(unsafe.Add(a, uint32(l1)+56)) = base.F64_add(base.F64_add(ab, base.F64_add(base.F64_mul(c, s), base.F64_mul(d, t))), base.F64_sub(base.F64_mul(E, I), base.F64_mul(c, G)))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	*(*float64)(unsafe.Add(a, uint32(l1)+48)) = base.F64_add(base.F64_add(ac, base.F64_add(base.F64_mul(c, v), base.F64_mul(d, u))), base.F64_sub(base.F64_mul(F, I), base.F64_mul(c, H)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return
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
b:
	return
}
func Fn23574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, d, o, p, q, r, s, c, t, e, u, f, g int32
	var h, v, w, x, y, z, A, i, B, C, j, D, E, F, G, H int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36932
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	d = *(*int32)(unsafe.Add(a, _consts[164]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = d | 1
	Fn23481(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36933
	p = *(*int32)(unsafe.Add(a, _consts[165]))
	Fn23484(m, p, l2, 1, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36934
	r = Fn25510(m, 82571160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn22907(m, r, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36936
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u <= e {
		goto d
	}
	f = 15
	g = -4
	h = (l2 + f) & g
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32((c+f)&g))) = v
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A < 2 {
		j = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36937
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36938
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	B = Fn24179(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36939
	D = Fn23499(m, l1, c, j)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 32
		return D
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
func Fn23751(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, f, o, p, c, q, d, g, h, r, s, i, t int32
	var u, v, w, x, y, j, e, z, A, B, C, D, E, F, G int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33239
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l0 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33240
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = Fn25510(m, 82571160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = Fn22907(m, o, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f < 1 {
		goto d
	}
	d = 0
	g = (c + 15) & -4
	h = (l0 + 19) & -8
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33241
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r <= d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33242
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	i = Fn2054(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33243
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= d {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = d + 1
	if f != j {
		d = j
		g = g + 4
		h = h + 8
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33244
	e = Fn22911(m, 83684952)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33245
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(e-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return e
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
a:
	return 0
}
func Fn24127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, k, b, l, e, n, o, p, f, c, q, r, s, t, j, u int32
	var g, d, v, w, x, y, h, z, A, B, C, D, E int32
	_ = w
	i = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 144405390426115
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 144177757159424
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 4
	e = Fn24119(m, l1, i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33624
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == o {
		goto b
	}
	c = Fn4067(m, f, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33625
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if 4294967293 < uint32(t+-2651) {
		h = c
		goto c
	}
	j = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		h = j
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33626
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = Fn22911(m, 83683160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33628
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if g == 0 {
		goto b
	}
	w = Fn4068(m, g, e, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + 1
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 48
	return
a:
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
c:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = base.I32_div_s(h-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	goto e
}
func Fn24229(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, g, k, l, n, o, p, q, c, d, r, s, t int32
	var e, u, v, w, f, x, y, z int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30086
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	g = *(*int32)(unsafe.Add(a, _consts[166]))
	if g&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = g | 1
	Fn24220(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30087
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30088
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = Fn1709(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	switch l {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30093
	e = Fn22911(m, 83690072)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn24389(m, e, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = e
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
	return f
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
f:
	w = *(*int32)(unsafe.Add(a, _consts[167]))
	f = w
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30089
	o = Fn1702(m, l0, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 127 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30090
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn1702(m, l0, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30091
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30092
	if d < 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= d {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	f = t
	goto c
}
func Fn24301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, g, o, p, e, q, c, r, d, s, t int32
	var u, v, w, x, y, z, A, h, B, C, f, D, E int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39318
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39319
	g = 1
	o = *(*int32)(unsafe.Add(a, _consts[170]))
	Fn24093(m, l2, g, g, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39320
	e = Fn24092(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39321
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39322
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = *(*int32)(unsafe.Add(a, _consts[170]))
	d = Fn24094(m, l2, 1, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39324
	t = Fn1708(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		f = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39325
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39326
	v = Fn2169(m, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		f = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39327
	x = Fn1709(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39328
	z = Fn1709(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39329
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	B = Fn1706(m, c, h, x-z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return f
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
func Fn24368(m *base.Module, l0 float64) int32 {
	a := m.M
	var j, k, b, l, c, n, o, f, p, d, q, r, g, s, e, t int32
	var u, v, h, i, w int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if base.F64_ne(l0, l0) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38163
	if base.F64_eq(base.F64_abs(l0), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ge(l0, float64(2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_le(l0, float64(-2.147483649e+09)) == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38164
	c = Fn24364(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	Fn22925(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	if base.F64_gt(l0, float64(0)) != 0 {
		goto g
	}
	h = -2147483648
h:
	if base.F64_lt(base.F64_abs(l0), float64(2.147483648e+09)) != 0 {
		goto i
	}
	i = h
j:
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38170
	g = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	s = *(*int32)(unsafe.Add(a, _consts[172]))
	e = Fn24163(m, g, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	Fn22925(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38167
	f = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	p = *(*int32)(unsafe.Add(a, _consts[174]))
	d = Fn24163(m, f, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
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
g:
	h = 2147483647
	goto h
i:
	i = base.I32_trunc_sat_f64_s(l0)
	goto j
}
func Fn24778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, d, c, g, n, o, h, p, i, q, r, s, e int32
	var t, f, u, v, w, x int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 113002
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l0 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113003
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	c = 0
	g = d
d:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n-o <= c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113007
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn24758(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113008
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113009
	i = Fn24758(m, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113010
	r = Fn24758(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	if h != i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113003
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		c = c + 1
		g = e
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 113004
	f = Fn22911(m, 82587408)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113005
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1610(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113006
	Fn22925(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 32
	return h - i
a:
	return 0
c:
	goto f
}
func Fn24983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, g, l, c, d, n, o, e, f, p, q, h, r int32
	var s int32
	var t, u, v, w, x, y float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 112316
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	g = *(*int32)(unsafe.Add(a, _consts[175]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = g | 1
	Fn24793(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112317
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112318
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 112319
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112320
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if d == 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112321
	v = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn24975(m, t, u, v)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112322
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112323
	w = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 112324
	y = *(*float64)(unsafe.Add(a, uint32(f)+24))
	p = Fn24975(m, w, x, y)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		h = 1
		goto e
	}
d:
	h = 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return h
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
func Fn24986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, f, k, e, l, d, n, o, p, c, q, r, s int32
	var t, u, v, w, x, y, z, g, A, B, C int32
	_, _, _, _, _ = h, s, u, w, y
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 112329
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f = *(*int32)(unsafe.Add(a, _consts[175]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = f | 1
	Fn24793(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112330
	e = Fn22911(m, 83713752)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112331
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	d = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112332
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112333
	p = *(*int32)(unsafe.Add(a, _consts[176]))
	c = Fn1572(m, d, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112334
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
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
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112335
	s = Fn1626(m, c, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112336
	u = Fn1586(m, c, 95)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112337
	w = Fn1626(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112338
	y = Fn1586(m, c, 95)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112339
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn1573(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112340
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn24747(m, e, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return e
}
func Fn25108(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, b, ai, aj, ak, f, z, A, al, B, C, k, am, D, l, h int32
	var an, E, F, n, ao, o, ap, aq, G, H, p, ar, as, q, I, at int32
	var J, au, r, av, aw, s, ax, K, L, ay, c, t, N, u, O, az int32
	var aA, aB, P, aC, Q, v, d, aD, i, aE, aF, R, S, T, U, aG int32
	var V, W, j, aH, X, Y, w, Z, aa, ab, x, aI, e, aJ, ac, aK int32
	var aL, aM, ad, y, aN, ae, af, aO, g int32
	var ag int64
	_, _, _, _, _, _, _, _ = ai, aj, am, ap, as, ay, aK, aM
	ah = m.G0
	b = ah - 160
	m.G0 = b
	ai = 89449884
	aj = 89449888
	ak = m.G0
	f = ak - 16
	m.G0 = f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch z + -46 {
	case 0:
		goto h
	case 1:
		q = l0
		goto b
	default:
	}
	if z != 0 {
		k = l0
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(a, _consts[177]))
	if C != 0 {
		q = C
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, _consts[180])) = 48
	c = -1
c:
	m.G0 = f + 16
	if c == -1 {
		g = -1
		goto a
	}
	t = -1
	N = 0
	u = *(*int32)(unsafe.Add(a, _consts[179]))
	O = b + 8
	if c == -2 {
		goto j
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if az != 47 {
		goto k
	}
j:
	aA = Fn25105(m, u, O, N)
	a = m.M
	P = aA
l:
	if P == -1 {
		g = t
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aC&61440 == 16384 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 54
	g = t
a:
	m.G0 = b + 160
	return g
n:
	at = *(*int32)(unsafe.Add(a, _consts[178]))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = Fn25635(m, J)
	a = m.M
	r = au + 1
	if uint32(at) < uint32(r) {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, _consts[179]))
	K = J
	L = av
p:
	ay = Fn60(m, L, K)
	a = m.M
	c = I
	goto c
b:
	I = Fn25094(m, q, b+156, f+12)
	a = m.M
	if I != -1 {
		goto n
	}
	c = -1
	goto c
d:
	am = 0
	D = *(*int32)(unsafe.Add(a, _consts[181]))
	l = *(*int32)(unsafe.Add(a, _consts[177]))
	h = Fn25635(m, l)
	a = m.M
	an = Fn25635(m, k)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l+h+-1))))
	F = base.B2i32(E != 47)
	n = h + an + F + 1
	ao = *(*int32)(unsafe.Add(a, _consts[182]))
	if uint32(n) <= uint32(ao) {
		G = D
		H = l
		goto q
	}
	o = Fn89(m, D, n)
	a = m.M
	if o == 0 {
		goto i
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = n
	*(*int32)(unsafe.Add(a, _consts[181])) = o
	aq = *(*int32)(unsafe.Add(a, _consts[177]))
	G = o
	H = aq
q:
	p = Fn60(m, G, H)
	a = m.M
	if E == 47 {
		goto r
	}
	ar = 47
	*(*uint16)(unsafe.Add(a, uint32(p+h))) = uint16(ar)
r:
	as = Fn60(m, p+h+F, k)
	a = m.M
	q = p
	goto b
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if A == 0 {
		goto e
	}
	if A == 47 {
		goto s
	}
	B = 0
t:
	k = l0 + B
	goto d
s:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if al == 0 {
		goto e
	}
	B = 2
	goto t
o:
	aw = *(*int32)(unsafe.Add(a, _consts[179]))
	s = Fn89(m, aw, r)
	a = m.M
	if s == 0 {
		*(*int32)(unsafe.Add(a, _consts[180])) = 48
		c = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = r
	*(*int32)(unsafe.Add(a, _consts[179])) = s
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = ax
	L = s
	goto p
k:
	aB = Fn25097(m, c, u, O, N)
	a = m.M
	P = aB
	goto l
m:
	Q = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	d = Q
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v+d))))
	if aD != 0 {
		d = d + 1
		goto u
	}
	i = *(*int32)(unsafe.Add(a, _consts[179]))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aE != 46 {
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aF != 0 {
		goto f
	}
	R = 1
	S = 0
	T = d + R
	X = T
	Y = R
	w = S
	Z = T
	aa = S
v:
	ab = X + aa
	x = Fn84(m, ab+17, 4)
	a = m.M
	if x == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(ab+1)<<5 | 4
	e = x + 16
x:
	if e != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 48
	g = t
	goto a
f:
	U = d + 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	V = 0
	W = base.B2i32(aG != V)
	j = V
z:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	if aH != 0 {
		j = j + 1
		goto z
	}
	X = U + W
	Y = Q
	w = W
	Z = U
	aa = j + 0
	goto v
y:
	aJ = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aJ)
	ac = e + 1
	aK = Fn54(m, ac, v)
	a = m.M
	if w == 0 {
		goto A
	}
	aL = 47
	*(*uint8)(unsafe.Add(a, uint32(e+Z))) = uint8(aL)
A:
	if Y == 0 {
		aM = Fn54(m, ac+(d+0)+w, i)
		a = m.M
	}
	ad = 0
	y = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = e
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	if aN == ad {
		goto g
	}
	if y == 0 {
		goto g
	}
	ag = *(*int64)(unsafe.Add(a, uint32(y+-8)))
	ae = base.I32_wrap_i64(ag)
	af = int32(1) << (uint(ae) % 32)
	Fn86(m, y-af, int32(int64(af)+int64(base.I32_wrap_i64(int64(uint64(ag)>>5)))), ae)
	a = m.M
g:
	aO = 1
	*(*uint8)(unsafe.Add(a, _consts[183])) = uint8(aO)
	g = ad
	goto a
w:
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = 48
	e = aI
	goto x
}
func Fn25228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var g, l, j, n, b, a, o, h, p, q, r, s, t, u, v, w int32
	var x, y, d, z, k, e, A, f, B, C, i, D, E, F, G int32
	if l3 == 255 {
		if l1 < 1 {
		} else {
			d = l0
			z = l1
			k = l2
			for {
				e = *(*int32)(unsafe.Add(c, uint32(k)))
				if uint32(e) < 4278190080 {
					if e == 0 {
					} else {
						A = *(*int32)(unsafe.Add(c, uint32(d)))
						f = 16711935
						B = int32(uint32(e^-1) >> 24)
						C = A & f * B
						i = 8
						D = 8388736
						E = int32(uint32(A)>>(uint(i)%32)) & f * B
						*(*int32)(unsafe.Add(c, uint32(d))) = int32(uint32(C+int32(uint32(C)>>(uint(i)%32))&f+D)>>(uint(i)%32))&f + e + (E+int32(uint32(E)>>(uint(i)%32))&f+D)&-16711936
					}
				} else {
					*(*int32)(unsafe.Add(c, uint32(d))) = e
				}
				F = 4
				G = z + -1
				if G != 0 {
					d = d + F
					z = G
					k = k + F
					continue
				}
				break
				break
			}
		}
	} else {
		if l1 < 1 {
		} else {
			g = l0
			l = l1
			j = l2
			for {
				n = *(*int32)(unsafe.Add(c, uint32(j)))
				b = 8
				a = 16711935
				o = int32(uint32(n)>>(uint(b)%32)) & a * l3
				h = 8388736
				p = o + int32(uint32(o)>>(uint(b)%32))&a + h
				q = -16711936
				r = n & a * l3
				s = -1
				t = int32(uint32(p^s) >> 24)
				u = *(*int32)(unsafe.Add(c, uint32(g)))
				v = t * (int32(uint32(u)>>(uint(b)%32)) & a)
				w = t * (u & a)
				*(*int32)(unsafe.Add(c, uint32(g))) = p&q | int32(uint32(r+int32(uint32(r)>>(uint(b)%32))&a+h)>>(uint(b)%32))&a + (v+int32(uint32(v)>>(uint(b)%32))&a+h)&q + int32(uint32(w+int32(uint32(w)>>(uint(b)%32))&a+h)>>(uint(b)%32))&a
				x = 4
				y = l + s
				if y != 0 {
					g = g + x
					l = y
					j = j + x
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn25339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, p, g, B, f, q, r, s, e, C, t, u, h, D, v, w int32
	var i, j, b, c, E, x, y, F, G, z, k, A, l, H, I, J int32
	var n, K, d, L int32
	o = l3 >> 9
	p = o >> 31
	g = o ^ p - p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if B&2 == 0 {
		goto f
	}
	f = g & 511
	if uint32(f) < 257 {
		goto g
	}
	e = 512 - f
c:
	if e == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = C + l2
	u = 8388607
	if t < u {
		goto h
	}
	h = u
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = D + l1
	w = 8388607
	if v < w {
		goto j
	}
	i = w
k:
	j = l0 + 116
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[184])))
	c = j + b<<4
	if b < 1 {
		d = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	if E != h {
		goto b
	}
	x = c + -12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	F = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	if y+F != i {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if e != G {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + l4
	return
f:
	r = 255
	if uint32(g) < uint32(r) {
		goto l
	}
	s = r
m:
	e = s
	goto c
g:
	if f == 256 {
		goto n
	}
	q = f
o:
	e = q
	goto c
n:
	q = 255
	goto o
l:
	s = g
	goto m
d:
	return
h:
	h = t
	goto i
j:
	i = v
	goto k
a:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[184]))) = L + 1
	goto d
b:
	if uint32(b) < 256 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[185])))
	if z == 0 {
		n = b
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[186])))
	if b <= k {
		n = b
		goto e
	}
	A = 0
	if A < k {
		goto p
	}
	l = A
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[187])))
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, b-l, j+l<<4, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[184])))
	n = J
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[184]))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[186]))) = K - n
	d = j
	goto a
p:
	l = k
	goto q
r:
	return
}
func Fn25501(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, aj, b, n, C, D, o, h, ak, p, i, al, E, am, F, an int32
	var G, H, q, ao, j, ap, I, r, s, J, aq, ar, as, e, K, d int32
	var at, t, c, u, L, v, w, N, x, O, P, k, Q, R, S, T int32
	var U, V, W, X, y, l, au, Y, av, z, f, aw, ax, ay, A, Z int32
	var aa, ab, az, aA, g int32
	var ac, B, ad, ae, af, ag, ah int64
	_ = ar
	ai = 0
	aj = m.G0
	b = aj - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[188]))
	if n == ai {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(n+-8)))
	C = base.I32_wrap_i64(ac)
	D = int32(1) << (uint(C) % 32)
	Fn86(m, n-D, int32(int64(D)+int64(base.I32_wrap_i64(int64(uint64(ac)>>5)))), C)
	a = m.M
e:
	o = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = o
	*(*int32)(unsafe.Add(a, _consts[188])) = o
	h = -1
	if l0 < o {
		g = h
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[190]))
	if ak <= l0 {
		g = h
		goto a
	}
	p = 0
	i = Fn25175(m, p, p, p)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if i == 0 {
		g = h
		goto a
	}
	E = l0 * 12
	am = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	an = 0
	G = F * 6
	H = G + 4096
	q = Fn84(m, G+4112, 4)
	a = m.M
	if q == an {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(H)<<5 | 4
	j = q + 16
g:
	*(*int32)(unsafe.Add(a, _consts[188])) = j
	if j == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, _consts[189]))
	I = j
	r = H
	s = ap
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r - s
	*(*int32)(unsafe.Add(a, uint32(b))) = I + s
	J = Fn25177(m, i, b+12, b+8, b+4, b, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, _consts[188]))
	K = as - e
	*(*int32)(unsafe.Add(a, _consts[189])) = K
	if J != 3 {
		goto j
	}
	d = r << 1
	if d != 0 {
		goto k
	}
	Fn88(m, e)
	a = m.M
	f = 0
c:
	if f != 0 {
		goto l
	}
	Fn25176(m, i)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
m:
	ay = 0
	A = *(*int32)(unsafe.Add(a, _consts[188]))
	if A == ay {
		goto n
	}
	ah = *(*int64)(unsafe.Add(a, uint32(A+-8)))
	Z = base.I32_wrap_i64(ah)
	aa = int32(1) << (uint(Z) % 32)
	Fn86(m, A-aa, int32(int64(aa)+int64(base.I32_wrap_i64(int64(uint64(ah)>>5)))), Z)
	a = m.M
n:
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = ab
	*(*int32)(unsafe.Add(a, _consts[188])) = ab
	g = h
a:
	m.G0 = b + 16
	return g
b:
	return 0
f:
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = 48
	j = ao
	goto g
h:
	Fn25176(m, i)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	g = h
	goto a
o:
	az = *(*int32)(unsafe.Add(a, _consts[189]))
	g = az
	goto a
j:
	Fn25176(m, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if J == 1 {
		goto o
	}
	goto m
l:
	*(*int32)(unsafe.Add(a, _consts[188])) = f
	I = f
	r = d
	s = K
	goto i
k:
	if e == 0 {
		at = Fn83(m, d)
		a = m.M
		f = at
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	t = base.I32_wrap_i64(B)
	c = int32(1) << (uint(t) % 32)
	u = int32(int64(c) + int64(d))
	L = u + 4
	if uint32(L) < uint32(u) {
		goto p
	}
	v = L
q:
	if uint32(c) < uint32(v) {
		goto r
	}
	w = c
s:
	N = e - c
	x = base.I32_wrap_i64(int64(uint64(B) >> 5))
	O = int32(int64(c) + int64(x))
	P = O + 4
	if uint32(c) < uint32(P) {
		goto t
	}
	k = c
u:
	if 32768 < uint32(k) {
		goto v
	}
	Q = base.I32_clz(w + -1)
	if Q == 0 {
		goto d
	}
	ad = 1
	R = 32
	ae = 65535
	if base.I32_wrap_i64(ad<<(uint(base.I64_extend_i32_u(R-base.I32_clz(k+-1))&ae)%64)) != base.I32_wrap_i64(ad<<(uint(base.I64_extend_i32_u(R-Q)&ae)%64)) {
		goto d
	}
w:
	z = int32(int64(N) + int64(c))
x:
	*(*int64)(unsafe.Add(a, uint32(z+-8))) = B&31 | base.I64_extend_i32_u(d)<<5
	f = z
	goto c
p:
	v = -1
	goto q
r:
	w = v
	goto s
d:
	W = Fn84(m, u, t)
	a = m.M
	if W == 0 {
		goto y
	}
	X = int32(int64(W) + int64(c))
	if uint32(d) < uint32(x) {
		goto z
	}
	y = x
A:
	if y == 0 {
		goto B
	}
	l = 0
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+l))))
	*(*uint8)(unsafe.Add(a, uint32(X+l))) = uint8(au)
	Y = l + 1
	if uint32(Y) < uint32(y) {
		l = Y
		goto C
	}
B:
	Fn86(m, N, O, t)
	a = m.M
	z = X
	goto x
v:
	af = 1
	S = 32
	T = 65539
	U = 16
	V = -1
	ag = 65535
	if base.I32_wrap_i64(af<<(uint(base.I64_extend_i32_u(S-base.I32_clz(int32(uint32(k+T)>>(uint(U)%32))+V))&ag)%64)) == base.I32_wrap_i64(af<<(uint(base.I64_extend_i32_u(S-base.I32_clz(int32(uint32(w+T)>>(uint(U)%32))+V))&ag)%64)) {
		goto w
	}
	goto d
t:
	k = P
	goto u
y:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = 48
	f = av
	goto c
z:
	y = d
	goto A
}
func Fn25661(m *base.Module, l0 float64) float64 {
	G := m.M
	var p, f, b, j, q, r, s, t int64
	var k, l, a, c, u, v, n, w, x, y int32
	var F, z, A, B, C, D, g, h, E, d, o, e, i float64
	if base.F64_ne(l0, l0) != 0 {
		i = l0
		goto b
	}
	p = base.I64_reinterpret_f64(l0)
	k = base.I32_wrap_i64(int64(uint64(p) >> 63))
	f = int64(uint64(p)>>32) & 2147483647
	if 1082532650 < uint64(f) {
		goto d
	}
	if uint64(f) <= 1071001154 {
		goto e
	}
	if uint64(f) <= 1072734898 {
		goto f
	}
g:
	F = *(*float64)(unsafe.Add(G, uint32(k<<3)+uint32(_consts[193])))
	l = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), F))
h:
	z = base.F64_convert_i32_s(l)
	A = base.F64_add(l0, base.F64_mul(z, float64(-0.6931471803691238)))
	B = base.F64_mul(z, float64(1.9082149292705877e-10))
	C = A
	a = l
	D = B
	g = base.F64_sub(A, B)
i:
	h = base.F64_mul(g, g)
	E = base.F64_sub(g, base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	d = base.F64_add(base.F64_add(C, base.F64_sub(base.F64_div(base.F64_mul(g, E), base.F64_sub(float64(2), E)), D)), float64(1))
	if a == 0 {
		i = d
		goto b
	}
	if base.F64_ne(d, d) != 0 {
		o = d
		goto c
	}
	b = base.I64_reinterpret_f64(d)
	if 9218868437227405312 <= uint64(b&9223372036854775807) {
		o = d
		goto c
	}
	j = b & int64(-9223372036854775807-1)
	q = b << 1
	r = int64(uint64(q) >> 53)
	if r == 0 {
		goto j
	}
	c = base.I32_wrap_i64(r)
k:
	if a < 0 {
		goto l
	}
	if a <= 2046-c {
		goto m
	}
	e = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), d)
a:
	return e
b:
	return i
n:
	i = base.F64_add(l0, float64(1))
	goto b
f:
	l = k ^ 1 - k
	goto h
e:
	if uint64(f) <= 1043333120 {
		goto n
	}
	C = l0
	a = 0
	D = float64(0)
	g = l0
	goto i
d:
	if 2146435072 < uint64(f) {
		i = l0
		goto b
	}
	if base.F64_gt(l0, float64(709.782712893384)) != 0 {
		return math.Float64frombits(uint64(0x7ff0000000000000))
	}
	if base.F64_lt(l0, float64(-745.1332191019411)) == 0 {
		goto g
	}
	return float64(0)
o:
	e = base.F64_reinterpret_i64(b - base.I64_extend_i32_u(n)<<52)
	goto a
c:
	e = o
	goto a
j:
	c = 11 - base.I32_wrap_i64(base.I64_clz(q))
	goto k
l:
	v = 0
	n = v - a
	if v-c < a {
		goto o
	}
	if -52-c <= a {
		goto p
	}
	e = base.F64_reinterpret_i64(j)
	goto a
m:
	u = c + a
	if !(0 < u) {
		e = base.F64_reinterpret_i64(b<<(uint(base.I64_extend_i32_u(a))%64) | j)
		goto a
	}
	if !(0 < c) {
		e = base.F64_reinterpret_i64(b<<(uint(base.I64_extend_i32_u(1-c))%64)&4503599627370495 | base.I64_extend_i32_u(u)<<52 | j)
		goto a
	}
	e = base.F64_reinterpret_i64(base.I64_extend_i32_u(a)<<52 + b)
	goto a
p:
	if 0 < c {
		goto q
	}
	s = 0
r:
	w = 1 - (a + c)
	if n < w {
		goto s
	}
	x = w
t:
	y = x + -1
	t = 1
	o = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(s|b&4503599627370495)>>(uint(base.I64_extend_i32_u(y))%64))+t)>>(uint(t)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(b) == base.I64_extend_i32_u(y&63)))^-1)), d)
	goto c
q:
	s = 4503599627370496
	goto r
s:
	x = n
	goto t
}
