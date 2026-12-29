package p123

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p122"
	"math"
	"unsafe"
)

func Fn42(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, U, V, o, W, X, Y, Z, f, p, q, g, d, r, aa int32
	var h, s, ab, t, u, v, ac, i, w, ad, x, y, z, e, A, ae int32
	var j, B, af, C, D, E, ag, k, F, ah, G, H, I, J, ai, l int32
	var K, aj, L, N, O, ak, n, P, al, Q, R, S, c int32
	T = m.G0
	b = T - 48
	m.G0 = b
	if l1 != l3 {
		goto b
	}
	if l0 != l2 {
		goto c
	}
	c = 1
a:
	m.G0 = b + 48
	return c
b:
	c = 0
	goto a
c:
	if 16 < uint32(l1) {
		goto d
	}
	if 4 <= uint32(l1) {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	o = l1 + -1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2+o))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	c = base.B2i32(U == V) & base.B2i32(W == X) & base.B2i32(Y == Z)
	goto a
f:
	c = base.B2i32(g == 0)
	goto a
d:
	e = 0
g:
	if e == int32(uint32(l1+-1)>>2) {
		goto h
	}
	A = e << 2
	ae = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	j = 3
	B = 0
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+j))))
	C = B<<8 | af
	D = -1
	E = j + D
	if E != D {
		j = E
		B = C
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2+A)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	k = 3
	F = 0
j:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b+36+k))))
	G = F<<8 | ah
	H = -1
	I = k + H
	if I != H {
		k = I
		F = G
		goto j
	}
	if C != G {
		goto b
	}
	e = e + 1
	goto g
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	p = l1 + -4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = int32(uint32(l1)>>1) & 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p - q
	g = f
	d = f
k:
	if d == 4 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+8+d<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	h = 3
	s = 0
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+24+h))))
	t = s<<8 | ab
	u = -1
	v = h + u
	if v != u {
		h = v
		s = t
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2+r)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	i = 3
	w = 0
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+28+i))))
	x = w<<8 | ad
	y = -1
	z = i + y
	if z != y {
		i = z
		w = x
		goto m
	}
	g = x ^ t | g
	d = d + 1
	goto k
h:
	J = l1 + -4
	ai = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	l = 3
	K = 0
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+40+l))))
	L = K<<8 | aj
	N = -1
	O = l + N
	if O != N {
		l = O
		K = L
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	n = 3
	P = 0
o:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+44+n))))
	Q = P<<8 | al
	R = -1
	S = n + R
	if S != R {
		n = S
		P = Q
		goto o
	}
	c = base.B2i32(L == Q)
	goto a
}
func Fn197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, b, u, v, i, w, x, y, z, A, B, l, n, c, o int32
	var f, d, C, p, j, D, e, E, q, g, F, G, H, I, r, h int32
	var J, K, L, k, N, O, P, Q int32
	var R int64
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if v != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 152001
	i = Fn22911(m, 82575016)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152002
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1658(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
d:
	l = l1
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152003
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o + -1
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R + 1
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152007
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152008
	if f < 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C <= f {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d+12+f))))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152010
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	Fn1662(m, j, d, f, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152011
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	g = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152013
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+108))
	m.T0[H].(func(*base.Module, int32, int32, int32, int32))(m, g, q, E, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152014
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == r {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J + 1
	if p != 0 {
		l = l2
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return l2
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 152004
	k = Fn22911(m, 82496872)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152005
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn198(m, k, l0, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 152006
	Fn22925(m, k)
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
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn246(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, h, o, i, c, p, f, q, e, r, s, t, g int32
	var u, v, w, j, x, y, z, d, A, B, C int32
	_, _ = k, v
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 108157
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = h | 1
	Fn284(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108158
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108159
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	i = 89434464
	c = Fn220(m, l0, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 96 < c {
		goto k
	}
	if 75 < c {
		goto l
	}
	switch c + -65 {
	case 0:
		d = i
		goto b
	case 1, 2, 4, 5:
		goto c
	case 3:
		goto e
	case 6:
		goto f
	default:
	}
	if c == 46 {
		goto m
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 108160
	f = Fn22911(m, 82591976)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108161
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	e = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108162
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108163
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn1572(m, e, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108165
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	v = Fn1586(m, g, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1573(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108167
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1605(m, f, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108168
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	m.G0 = b + 32
	return B
m:
	d = 89434488
	goto b
g:
	d = 89434484
	goto b
h:
	d = 89434480
	goto b
i:
	d = 89434476
	goto b
n:
	if c != 76 {
		goto c
	}
	goto i
f:
	d = 89434472
	goto b
e:
	d = 89434468
	goto b
k:
	switch c + -97 {
	case 0:
		d = i
		goto b
	case 1, 2, 4, 5:
		goto c
	case 3:
		goto e
	case 6:
		goto f
	default:
	}
	switch c + -115 {
	case 0:
		goto h
	case 1, 2, 3:
		goto c
	case 4:
		goto g
	default:
	}
	if c == 108 {
		goto i
	}
	goto c
l:
	switch c + -83 {
	case 0:
		goto h
	case 1, 2, 3:
		goto c
	case 4:
		goto g
	default:
		goto n
	}
}
func Fn645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, r, b, s, t, k, f, u, v, w, x, y, c, z, g, l int32
	var A, B, C, D, E, e, d, F, G, H, I, J, K, n, L, h int32
	var i, N, O, P, Q, o, R, S, p, T, U, V, W int32
	var q int64
	_, _ = R, T
	j = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 518359602954245
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l2 == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120691
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t <= 0 {
		goto b
	}
	k = (l2 + 15) & -4
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120692
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f != 0 {
		goto f
	}
	c = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120693
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z <= 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120694
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	l = 0
	if g == l {
		e = l
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-5333) < 2 {
		e = g
		goto d
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120695
	d = Fn22911(m, 82554536)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120696
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn1359(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = base.I32_div_s(d-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120697
	n = Fn531(m, l1, c, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	h = n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120698
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = Fn532(m, l1, c, h, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120699
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	Fn563(m, l1, c, h, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i != 0 {
		h = i
		goto h
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120700
	if c != 0 {
		goto i
	}
e:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120701
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	R = Fn24992(m, l1, o, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120702
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	T = Fn24992(m, l1, p, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 48
	return V
b:
	Fn22930(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-5331) < 2 {
		c = f
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto c
	}
a:
	return 0
}
func Fn784(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, v, w, c, x, d, y, z, A, B, i, C, j int32
	var k, D, l, e, E, F, G, H, n, I, o, g, p, f, J, K int32
	var L, N, q, O, r, h, P, Q int32
	var R, S, T, U float64
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128782
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if v&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128783
	c = Fn22911(m, 82545344)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128784
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128785
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128786
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = Fn24721(m, l0, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if B&-2 == 5436 {
		j = d
		goto d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128789
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn1220(m, c, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128790
	R = *(*float64)(unsafe.Add(a, uint32(c)+16))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	e = Fn24721(m, l0, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128792
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if H&-2 == 5436 {
		o = e
		goto e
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
e:
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128793
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	S = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(R, base.F64_mul(S, float64(0.5)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128794
	T = *(*float64)(unsafe.Add(a, uint32(c)+24))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	f = Fn24721(m, l0, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128796
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if N&-2 == 5436 {
		r = f
		goto f
	}
	q = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	r = q
f:
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128797
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	U = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(T, base.F64_mul(U, float64(0.5)))
	m.G0 = b + 32
	return c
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
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, q, b, r, s, d, t, u, v, w, h, e, x, y, z, c int32
	var i, A, B, C, j, D, E, F, k, G, H, I, l, J, K, L int32
	var n, N, O, P, o, Q, R, S, f, p, T, U, V, W int32
	g = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121100
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l2 == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121101
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s <= 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121102
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	t = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if t&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121103
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	v = Fn24959(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = d
		goto f
	}
	h = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121104
	e = Fn24959(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121103
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = Fn24959(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		h = e
		goto g
	}
	c = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121105
	i = Fn537(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121106
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	B = Fn24810(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121107
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn536(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	E = Fn24810(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < B {
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121109
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn537(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121110
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	H = Fn24810(m, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121111
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn536(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	K = Fn24810(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if H < K {
		f = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn537(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	O = Fn24913(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121115
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn536(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	R = Fn24913(m, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = base.B2i32(O < R)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121117
	if f != 0 {
		goto h
	}
	p = 89435048
i:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return T
d:
	Fn22930(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
h:
	p = 89435044
	goto i
}
func Fn998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, e, t, u, v, d, w, x, h int32
	var y, z, A, B, C, i, D, E, j, F, G, f, H, k, I, J int32
	var K, l, L, N, O, P, Q, R int32
	var n int64
	_, _ = o, B
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 608047110029316
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = g | 1
	Fn994(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141573
	c = Fn629(m, l0, l1, l2, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141574
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn22911(m, 83713752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141575
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn24747(m, e, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141576
	d = Fn22911(m, 83717064)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141577
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = base.I32_div_s(d-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 141578
	B = Fn547(m, l0, c, e, d, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141579
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn24891(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141580
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn24973(m, 4, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 141581
	j = Fn24916(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141582
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn24973(m, 4, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 141583
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn24920(m, c, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141585
	k = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn24907(m, k, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	l = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = base.I32_div_s(l0-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141588
	Fn24907(m, c, l)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return c
	}
a:
	return 0
d:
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141586
	Fn24920(m, c, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 141587
	Fn24861(m, l1, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1229(m *base.Module, l0 int32) {
	a := m.M
	var g, j, b, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, c, G, d, H, I, J, K, L int32
	var N, h, e, O, P, f, Q, R, i, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154181
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154182
	l = Fn22907(m, 82492552, 65)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = base.I32_div_s(l0-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154183
	s = Fn22907(m, 82492552, 65)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154184
	y = Fn22907(m, 82492552, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154185
	E = Fn25510(m, 82542712)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = Fn22907(m, E, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154186
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 82542712)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154187
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1189(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	h = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154188
	e = Fn22911(m, 82542712)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154189
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1189(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	i = 2048
	S = base.I32_div_s(c-R, i)
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = base.I32_div_s(l0-U, i)
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154190
	W = Fn22907(m, 82492552, 2)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		Y = 0
		Z = *(*int32)(unsafe.Add(a, _consts[1]))
		aa = *(*int32)(unsafe.Add(a, _consts[2]))
		ab = base.I32_div_s(l0-aa, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(Y)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = W
		ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = ac
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1489(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, j, k, u, l, v, w, n, x, o, p, y, c int32
	var z, A, f, B, C, d, D, E, F, G, e, H, I, J, K, g int32
	var L, h, N, q, O, i, P, Q, R, S, T, U, V int32
	_, _, _ = E, I, Q
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 486181707972612
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = Fn1583(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113199
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = Fn1583(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113200
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = Fn1583(m, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113201
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	c = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113202
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113203
	f = Fn1572(m, c, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113205
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	d = Fn1572(m, f, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113206
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113207
	E = Fn1626(m, d, w)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113208
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	e = Fn1572(m, d, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113209
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113210
	I = Fn1626(m, e, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113211
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	g = Fn1572(m, e, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113213
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113215
	if h == q {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	i = Fn1572(m, h, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113217
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto b
	}
	Q = Fn1572(m, i, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 113218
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
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, w, b, x, c, y, e, n, h, o, p, f, z, q, A, B int32
	var C, D, E, r, F, G, d, i, H, I, j, J, K, L, N, k int32
	var O, P, s, t, u, Q, R, S, g, T, l, U, V int32
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == -1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e <= y-c {
		goto d
	}
	if c != 0 {
		goto f
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56544
	if l2 == n {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e <= h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56545
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	o = h << 1
	if o < e {
		goto g
	}
	p = e
h:
	f = Fn22907(m, 82491528, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56546
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = 0
	Fn1608(m, l2, q, f, q, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = base.I32_div_s(l0-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	d = f
i:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = I - H
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56549
	if d == i {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56550
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56551
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+104))
	k = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, j, J-j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = 0
	if s < k {
		goto j
	}
	t = s
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P + t
	l = k
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return l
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
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56552
	if l1 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56553
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+132))
	g = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if g < 1 {
		l = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4294967295
	l = g
	goto e
c:
	d = l2
	goto i
f:
	if c < 1 {
		goto c
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56547
	if l2 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56548
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn1608(m, l2, c, l2, 0, F-c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
g:
	p = o
	goto h
a:
	return 0
j:
	t = k
	goto k
}
func Fn1693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, x, b, y, g, n, z, o, h, p, q, d, A, c, B, e int32
	var C, D, E, i, F, G, r, j, H, I, s, f, J, t, k, K int32
	var L, u, N, O, P, Q, l, R, S, T, U, V, W, X, Y int32
	var v int64
	_, _ = P, V
	w = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 6223407611909
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	g = l3 - l2
	n = Fn2490(m, l1, l2, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1452
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = 16
	if o < g {
		goto c
	}
	h = o
d:
	p = 1024
	if h < p {
		goto e
	}
	q = p
f:
	d = Fn22907(m, 82491528, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1453
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	c = Fn2476(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1455
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+108))
	i = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1457
	G = 0
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	if i == G {
		goto b
	}
	j = Fn2538(m, i, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1459
	I = 0
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	if j == I {
		goto b
	}
	f = Fn2539(m, j, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1460
	if f == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1461
	k = Fn2540(m, f, n, c, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1463
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1464
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	if c == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1465
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn1791(m, l0, d, 0, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1466
	P = Fn2480(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if L == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1467
	l = Fn2544(m, f, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1469
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1470
	Fn1791(m, l0, d, 0, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1471
	V = Fn2480(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if S == 1 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 48
	return
a:
	return
c:
	h = g
	goto d
e:
	q = h
	goto f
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
func Fn1940(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = b
	*(*int32)(unsafe.Add(a, _consts[16])) = b
	*(*int32)(unsafe.Add(a, _consts[17])) = b
	*(*int32)(unsafe.Add(a, _consts[18])) = b
	*(*int32)(unsafe.Add(a, _consts[19])) = b
	*(*int32)(unsafe.Add(a, _consts[20])) = b
	*(*int32)(unsafe.Add(a, _consts[21])) = b
	*(*int32)(unsafe.Add(a, _consts[22])) = b
	*(*int32)(unsafe.Add(a, _consts[23])) = b
	*(*int32)(unsafe.Add(a, _consts[24])) = b
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	*(*int32)(unsafe.Add(a, _consts[26])) = b
	Fn25600(m, 82583632, 7)
	a = m.M
	return
}
func Fn2174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, f, y, z, n, g, A, B, o, p, h, d, C int32
	var q, i, c, r, s, j, D, e, E, F, G, H, I, t, k, u int32
	var l, J, K, L int32
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 807453851650
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if f == v {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189
	if l1 == y {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190
	n = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if g == n {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = z - B
	if o < A {
		l = n
		goto c
	}
	p = 0
	h = p
	d = p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191
	C = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == C {
		goto a
	}
	c = 0
	r = i
	s = q
	j = h
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	D = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if c < D {
		goto g
	}
	l = 1
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
	return l
d:
	Fn22930(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
h:
	l = 0
	goto c
i:
	u = d + 1
	if u <= o {
		h = h + 2
		d = u
		goto e
	}
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193
	if d < 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E <= d+c {
		goto d
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32((e+13)&-2+j))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 194
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	G = Fn1702(m, l1, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if F != G {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191
	I = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == I {
		goto a
	}
	c = c + 1
	r = k
	s = t
	j = j + 2
	goto f
b:
	return 0
}
func Fn2749(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, h, i, d, s, f, j, t, u, v, c, w, x int32
	var y, k, z, A, B, l, C, D, n, e, E, g, o, F, G, H int32
	var I, J int32
	var K, L int64
	_, _, _ = p, t, F
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if base.F64_ne(l1, l1) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21048
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21049
	if base.F64_gt(l1, float64(0)) != 0 {
		goto f
	}
	h = 44
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn2742(m, l0, i, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21050
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21052
	j = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	t = Fn1723(m, d, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21053
	Fn2753(m, l0, base.F64_gt(l1, float64(0)), d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21059
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	e = Fn2742(m, l0, n, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21060
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21062
	o = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if e == 0 {
		goto b
	}
	F = Fn1723(m, e, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21063
	Fn2753(m, l0, 1, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21054
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn22964(m, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if x < 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21055
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21056
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	Fn2747(m, l0, K, y, base.B2i32(z == k), l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
f:
	h = 40
	goto g
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21057
	if c == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21058
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	Fn2748(m, l0, L, B, base.B2i32(C == l), l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3219(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, b, x, f, y, z, k, A, l, n, B, c, C, D, E int32
	var g, F, d, G, o, H, I, h, J, p, q, K, e, L, N, O int32
	var i, P, j, Q, r, s, t, u, R, S, T, U, V, W int32
	_, _ = H, R
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, _consts[28]))
	if y == z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53592
	k = Fn1583(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53593
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	n = Fn1583(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53594
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53595
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53596
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	g = Fn1572(m, c, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53598
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	d = Fn1572(m, g, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53599
	if d == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53600
	H = Fn1586(m, d, 44)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53601
	h = Fn1572(m, d, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53603
	if h == p {
		goto b
	}
	s = c
	t = h
	u = 53604
d:
	R = Fn1586(m, t, 41)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	T = Fn1573(m, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return T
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53605
	q = Fn1583(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53606
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	e = Fn22911(m, 82569200)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53607
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53608
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	i = Fn1572(m, e, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53610
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = Fn1572(m, i, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53612
	if j == r {
		goto b
	}
	s = e
	t = j
	u = 53613
	goto d
a:
	return 0
}
func Fn3483(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, p, q, r, s, c, t, u, v int32
	var w, x, y, z, A, B, h, C, D, e, E, F, G, H, I, J int32
	var K, L, N, O, f, P, Q, R, S, T, g, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _, _ = i, o, E, R, U, ab
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3454
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	d = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3455
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3456
	o = Fn1586(m, d, 91)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3457
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+224))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3458
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3459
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3460
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	h = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h != l0 {
		e = h
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[30]))
	e = D
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3461
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	E = Fn1572(m, d, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3462
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+108))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3463
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+104))
	f = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3464
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Q = *(*int32)(unsafe.Add(a, _consts[31]))
	R = Fn1723(m, d, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if f != l0 {
		g = f
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	g = T
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3465
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	U = Fn1572(m, d, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3462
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
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3466
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ab = Fn1586(m, d, 93)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3467
	ad = Fn1573(m, d)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		af = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = af
		m.G0 = b + 32
		return ad
	}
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
}
func Fn3631(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, b, k, h, c, y, z, A, B, d, l, g, i, e, C int32
	var n, D, E, o, p, j, F, G, H, I, q, f, J, r, K, L int32
	var s, t, N, O, P, Q, R, S, T, U, u, v, V, W int32
	_, _, _, _ = A, H, N, P
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == w {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3322
	c = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3323
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1571(m, c, h<<4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3324
	A = Fn1586(m, c, 91)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = h + -1
	if d < 1 {
		goto e
	}
	l = 0
	g = l
	i = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3325
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3326
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C <= g {
		goto b
	}
	n = (e+15)&-4 + i
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D == l0 {
		o = 89310864
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3327
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E <= g {
		goto b
	}
	o = n
g:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3328
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	j = Fn1572(m, c, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3330
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	H = Fn1723(m, j, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = g + 1
	if d != q {
		g = q
		i = i + 4
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3331
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3332
	if d < 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J <= d {
		goto b
	}
	r = (f+15)&-4 + d<<2
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if K != l0 {
		goto h
	}
	s = 89310864
i:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3334
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	N = Fn1572(m, c, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3335
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	P = Fn1586(m, c, 93)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3336
	R = Fn1573(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = T
	v = R
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return v
b:
	Fn22930(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	U = *(*int32)(unsafe.Add(a, _consts[32]))
	u = k
	v = U
	goto j
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3333
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if L <= d {
		goto b
	}
	s = r
	goto i
}
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, A, b, B, i, d, c, e, f, C, n, o, D, p, q, r int32
	var j, k, g, E, s, t, h, F, u, G, H, v, I, w, x, y int32
	var J, K, l, L, N, O, P, Q int32
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	if l1 < z {
		goto d
	}
	if l2 < l1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i <= l1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4374
	if i < l2 {
		goto g
	}
	d = l2
h:
	if l1 == d {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = int32(uint32(l1) >> 5)
	f = base.I32_div_s(d, int32(32))
	if e == f {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4375
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4376
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= e {
		goto b
	}
	n = e << 2
	o = (c+15)&-4 + n
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 0
	if l1&31 != 0 {
		goto j
	}
	q = p
k:
	*(*int32)(unsafe.Add(a, uint32(o))) = D & q
	r = e + 1
	if f <= r {
		goto l
	}
	j = r
	k = n + 4
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4378
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4379
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E <= j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32((g+15)&-4+k))) = 0
	s = j + 1
	if f != s {
		j = s
		k = k + 4
		goto m
	}
l:
	t = d & 31
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4380
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4381
	if d < -31 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F <= f {
		goto b
	}
	u = (h+15)&-4 + f<<2
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G & (int32(-1) << (uint(t) % 32))
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4387
	Fn3667(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return
b:
	Fn22930(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4388
	l = Fn22911(m, 82571680)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4389
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn1610(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4390
	Fn22925(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4383
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4384
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H <= e {
		goto b
	}
	v = (c+15)&-4 + e<<2
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	w = -1
	x = 0
	if l1&31 != 0 {
		goto n
	}
	y = x
o:
	*(*int32)(unsafe.Add(a, uint32(v))) = I & int32(int64(w<<(uint(d)%32))|int64(y))
	goto f
j:
	q = int32(base.Ui32(int32(-1)) >> (uint(p-l1) % 32))
	goto k
n:
	y = int32(uint32(w) >> (uint(x-l1) % 32))
	goto o
a:
	return
}
func Fn4060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, n, o, p, q, r, s, f, t, u, v, w, x int32
	var e, y, g, z, A, B, c, C, D, E, F, G, H, I, J, K int32
	var d, L, N, O, P, h, Q, R, S, T, i, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	_ = W
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3650
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3651
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+116))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = n + r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f <= t {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3653
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	Fn3915(m, l0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3654
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+104))
	e = m.T0[x].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3656
	if e == g {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+224))
	c = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3657
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3658
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+108))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3659
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+104))
	d = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3660
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3661
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+116))
	h = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3662
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+140))
	i = m.T0[T].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3663
	V = int32(*(*int8)(unsafe.Add(a, uint32(l0)+36)))
	W = Fn4061(m, l0, h, i, 0, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3658
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+108))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto e
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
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
a:
	return
}
func Fn4123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, z, e, A, o, p, f, q, r, s, c, h, B, C int32
	var i, D, j, E, F, G, g, t, u, v, H, d, k, I, J, l int32
	var K, w, L, n, N, O, P int32
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if l1 < x {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = base.I32_div_s(e, int32(2))
	if A < l1 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 == 0 {
		d = o
		goto b
	}
	g = o
	t = l1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13323
	if g == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	v = t + -1
	if v == 0 {
		d = u
		goto b
	}
	g = u
	t = v
	goto h
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13326
	n = Fn22911(m, 82571680)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13327
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	Fn1610(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13328
	Fn22925(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return w
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13324
	k = Fn22911(m, 82675200)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	l = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13325
	Fn4122(m, k, l0, d, l, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = k
	goto d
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
g:
	if e < l1 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e) <= uint32(l1) {
		c = p
		goto e
	}
	f = p
	q = e - l1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = q + -1
	if s == 0 {
		c = r
		goto e
	}
	f = r
	q = s
	goto l
k:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 13320
	j = Fn22911(m, 82571680)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13321
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn1610(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13322
	Fn22925(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13318
	h = Fn22911(m, 82675200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	i = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13319
	Fn4122(m, h, l0, i, c, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	w = h
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13317
	goto c
a:
	return 0
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = C
	goto o
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = J
	goto j
}
func Fn4298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, b, D, E, F, k, l, G, n, c, H, o, p, q, d int32
	var e, f, r, I, J, K, L, s, N, t, h, O, P, Q, R, S int32
	var u, i, v, w, x, y, g, T, U, V, z, W, X, Y, Z, aa int32
	var ab, j, ac, ad, ae int32
	var A int64
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144946556305412
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = Fn25510(m, 82682144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33749
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == k {
		n = k
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+24))
	n = G
e:
	c = Fn22907(m, E, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		y = B
		goto f
	}
	if l2 != 0 {
		goto g
	}
	p = 16
h:
	if l2 != 0 {
		goto i
	}
	q = 20
j:
	d = 0
	e = o
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33750
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33752
	if f == 0 {
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+104))
	s = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l2 != 0 {
		goto l
	}
	t = s
m:
	if -1 < t {
		goto n
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33753
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33754
	if d < 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= d {
		goto c
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2))) = e
	i = d + 1
	v = 33755
	w = p
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	x = *(*int32)(unsafe.Add(a, uint32(e+w)))
	if x != 0 {
		d = i
		e = x
		goto k
	}
	y = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33757
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = Fn3577(m, c, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33758
	U = Fn25510(m, 82682144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = 0
	if g == z {
		j = z
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = Fn25509(m, U, W+X<<3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		j = g
		goto d
	}
	aa = Fn25607(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = aa
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	m.G0 = b + 32
	return j
a:
	return 0
c:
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
	Fn22909(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = 20
	goto h
i:
	q = 16
	goto j
n:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	i = d
	v = 33756
	w = q
	goto o
l:
	t = I - s
	goto m
}
func Fn4479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, k, v, g, e, l, h, i, w, x, d, y, n int32
	var o, z, A, B, j, C, f, D, E, F, p, G, q, H, I, J int32
	var c, K, L, N, O, r, P, Q, R, S, T, U int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 18575733555203
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	k = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4326
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == v {
		goto b
	}
	e = g
	l = -1
	h = 0
d:
	i = l + 1
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w <= i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4330
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x <= i {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+h)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4331
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4332
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y <= 0 {
		goto c
	}
	n = (d + 15) & -4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4333
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4334
	z = Fn1714(m, l0, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4326
	B = 0
	j = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j != B {
		e = j
		l = i
		h = h + 4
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4327
	c = Fn22911(m, 82676840)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4328
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	L = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn1605(m, c, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	r = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4329
	Fn22925(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4335
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C <= 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4338
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967219 < uint32(F+-1393) {
		q = f
		goto g
	}
	p = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	q = p
g:
	H = Fn4480(m, q, l1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return H
	}
a:
	return 0
}
func Fn5583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, h, s, t, u, d, v, i, w, c, x, y, z int32
	var e, A, B, C, j, k, D, E, F, G, H, I, l, J, f, K int32
	var L, N, O, P, g, Q, R, S, n, T, U int32
	var o int64
	_, _ = p, B
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 44452911513604
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	if h&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = h | 1
	Fn5547(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	if l3 == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	if l3 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10351
	d = Fn22911(m, 82573472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10352
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	i = Fn1583(m, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10353
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10354
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10355
	z = *(*int32)(unsafe.Add(a, _consts[39]))
	e = Fn1572(m, c, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	B = Fn1572(m, e, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10358
	k = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10359
	Fn1605(m, d, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10360
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10361
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+332))
	l = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10362
	f = Fn22911(m, 82754072)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10363
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn5665(m, f, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10364
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+344))
	g = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10366
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto c
	}
	R = Fn9377(m, g, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = R
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return n
}
func Fn6076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, t, b, u, c, v, i, d, o, w, x, y, z, p, A, q int32
	var B, C, f, j, D, E, g, F, G, H, r, I, k, J, K, L int32
	var N, e, h, O, P, l, s, Q, R, S, T int32
	n = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 417075684179969
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 416435734052865
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == n {
		goto a
	}
	v = 0
	i = b + 8
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d == v {
		e = c
		h = i
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(o+w<<3)+16))
	if uint32(x+-5031) < 4294967294 {
		e = c
		h = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(o+y<<3)+16))
	if 4294967293 < uint32(z+-5031) {
		q = d
		goto d
	}
	p = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	q = p
d:
	B = Fn6077(m, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if B != 0 {
		e = f
		h = j
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97113
	D = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 416435734052865
	if f == D {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97115
	g = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == E {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if 4294967293 < uint32(H+-5031) {
		k = g
		goto e
	}
	r = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	k = r
e:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = base.I32_div_s(k-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = l1
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 48
	return
a:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97116
	O = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 416440029020161
	if e == O {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97118
	l = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == P {
		goto a
	}
	s = Fn6061(m, l, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97119
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	Fn6050(m, l0, s)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto f
	}
b:
	return
}
func Fn6389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, t, b, u, v, w, x, y, z, c, e, A, k, B, l, C int32
	var n, o, D, d, E, p, F, q, G, H, f, I, J, g, K, L int32
	var N, O, P, r, Q, R int32
	var h, i, s int64
	j = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 317234874417158
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if l1 == j {
		c = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if x&-2 == 1454 {
		c = l1
		goto c
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73863
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn18072(m, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73864
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73865
	k = Fn18128(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73866
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = Fn18078(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73867
	if c == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73868
	o = Fn5530(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73869
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if l3 == 0 {
		goto b
	}
	d = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73870
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	E = *(*int32)(unsafe.Add(a, _consts[40]))
	p = Fn15667(m, l3, E, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73871
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn12457(m, o, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73872
	H = *(*int32)(unsafe.Add(a, _consts[41]))
	f = Fn6387(m, c, l3, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73873
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	J = *(*int32)(unsafe.Add(a, _consts[42]))
	g = Fn6387(m, c, l3, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73874
f:
	O = Fn8461(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = O
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 48
	return r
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73876
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73875
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	L = Fn6073(m, c, q, k, f, g, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = L
	goto g
}
func Fn6658(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var l, n, b, o, c, p, q, r, s, t, f, u, g, v, w, h int32
	var x, y, z, A, d, B, C, D, E, F, G, H, i, I, J, K int32
	var L, e, N, j, O, P, Q, R, S, T int32
	var U, k float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 591004679798787
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l0 == l {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137605
	U = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	k = base.F64_sub(l2, U)
	c = Fn13684(m, k, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137606
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137607
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137608
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+120))
	m.T0[s].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137609
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn13861(m, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137610
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, _consts[43]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = g | 1
	Fn6628(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137611
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	h = Fn12063(m, base.F64_convert_i32_s(w))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137612
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+192))
	d = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137614
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+120))
	m.T0[E].(func(*base.Module, int32, int32))(m, d, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137615
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	i = Fn12063(m, base.F64_sub(k, base.F64_convert_i32_s(H)))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137616
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	e = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137618
	if e == j {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+120))
	m.T0[Q].(func(*base.Module, int32, int32))(m, e, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
a:
	return
}
func Fn7454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, b, t, f, u, v, d, w, x, y, i, z, A, B, C int32
	var j, D, E, k, g, h, F, G, H, I, l, e, J, c, K, n int32
	var o, L, N, O, p, P, Q, R, q, S, T, U, V, W, X, Y int32
	var Z, aa int32
	_, _ = r, D
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 804395834933251
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	u = Fn25510(m, 83097432)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187289
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	x = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if x&1 != 0 {
		goto c
	}
	Fn13372(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	i = 0
	z = *(*int32)(unsafe.Add(a, _consts[46]))
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = base.I32_div_s(d-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187291
	if f == i {
		goto b
	}
	j = 0
	D = Fn17692(m, f, j, j, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187293
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == k {
		goto b
	}
	h = Fn17649(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187294
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	G = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if G&1 != 0 {
		goto d
	}
	Fn18312(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187296
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if h == I {
		goto b
	}
	e = Fn17680(m, h, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187297
	c = Fn22911(m, 82827320)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187298
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(o)
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	p = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187299
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = Fn6604(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 187301
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if e == 0 {
		goto b
	}
	T = Fn17976(m, e, q)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[1]))
		X = *(*int32)(unsafe.Add(a, _consts[2]))
		Y = base.I32_div_s(c-X, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
		Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Z
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
}
func Fn7878(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, q, b, r, h, s, t, i, u, d, v, w, x, y, n, z int32
	var o, A, B, C, c, e, p, D, j, E, f, F, G, H, I, J int32
	var K, g, L, N, O, P, Q, k, R, S, T, U, V int32
	l = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 124096
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l1 == l {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124097
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn7819(m, l0, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124099
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = Fn3618(m, i, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124102
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-6017) {
		o = d
		goto g
	}
	n = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = Fn7877(m, o, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h < 1 {
		goto c
	}
	c = 1
	e = (l1 + 13) & -2
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124103
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = -1
	if c+p <= p {
		goto d
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if B != D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124105
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = Fn3618(m, j, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124106
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		goto j
	}
	g = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124107
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L <= c {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e+2))))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 124109
	if g == 0 {
		goto b
	}
	Fn7820(m, g, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return
d:
	Fn22930(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124110
	k = Fn22911(m, 82573472)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124111
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1610(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124112
	Fn22925(m, k)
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
i:
	if c+1 < h {
		c = c + 2
		e = e + 4
		goto h
	}
	goto c
j:
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if 4294967293 < uint32(I+-6017) {
		g = f
		goto e
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = J
	goto e
}
func Fn7973(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, g, v, w, h, x, y, i, z, A, j, e, B int32
	var C, D, E, l, F, n, G, H, k, c, I, J, K, f, L, N int32
	var O, P, o, Q, p, q, R, S, T, r, U, V, W, X, d, Y int32
	var Z int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 131947
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	if l0 == s {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131949
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	v = Fn3474(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131951
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	x = Fn3474(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131953
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	z = Fn3474(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131955
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	e = Fn3753(m, j, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131958
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-5681) {
		n = e
		goto e
	}
	l = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	n = l
e:
	G = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if G != 0 {
		d = 0
		goto c
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if H != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131960
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto a
	}
	c = Fn3477(m, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131961
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131962
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(J < K) == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131963
	f = Fn3478(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131965
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if 4294967293 < uint32(P+-5681) {
		p = f
		goto h
	}
	o = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	p = o
h:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	R = *(*int32)(unsafe.Add(a, _consts[49]))
	if q == R {
		goto i
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	if q != T {
		d = S
		goto c
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, _consts[51]))
	if U == V {
		d = r
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131962
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W < X {
		goto g
	}
f:
	d = 1
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return d
a:
	Fn22909(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn8345(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, c, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, g, P, h int32
	var d, Q, e, f, i, j, k, R, l, S, T, U int32
	_ = n
	n = 0
	o = m.G0
	b = o - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 64385
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	q = Fn25510(m, 82575928)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 21)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	x = *(*int32)(unsafe.Add(a, _consts[56]))
	y = *(*int32)(unsafe.Add(a, _consts[57]))
	z = *(*int32)(unsafe.Add(a, _consts[58]))
	A = *(*int32)(unsafe.Add(a, _consts[59]))
	B = *(*int32)(unsafe.Add(a, _consts[60]))
	C = *(*int32)(unsafe.Add(a, _consts[61]))
	D = *(*int32)(unsafe.Add(a, _consts[62]))
	E = *(*int32)(unsafe.Add(a, _consts[63]))
	F = *(*int32)(unsafe.Add(a, _consts[64]))
	G = *(*int32)(unsafe.Add(a, _consts[65]))
	H = *(*int32)(unsafe.Add(a, _consts[66]))
	I = *(*int32)(unsafe.Add(a, _consts[67]))
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	K = *(*int32)(unsafe.Add(a, _consts[69]))
	L = *(*int32)(unsafe.Add(a, _consts[70]))
	N = *(*int32)(unsafe.Add(a, _consts[71]))
	O = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b+80))) = O
	*(*int32)(unsafe.Add(a, uint32(b+76))) = N
	*(*int32)(unsafe.Add(a, uint32(b+72))) = L
	*(*int32)(unsafe.Add(a, uint32(b+68))) = K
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
	P = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = P - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = Q
	i = h
c:
	j = 4
	k = f + j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	l = i + -1
	if l != 0 {
		e = e + j
		f = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 64386
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	S = Fn3469(m, c)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		*(*int32)(unsafe.Add(a, _consts[73])) = S
		U = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn8786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, e, q, r, s, t int32
	var u, v, w, d, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, f, U, V, W, X, Y int32
	var Z, aa int32
	_, _, _, _, _, _, _, _, _, _ = g, n, r, u, z, B, E, K, R, V
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65596
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65597
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65598
	l = *(*int32)(unsafe.Add(a, _consts[74]))
	n = Fn1723(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65599
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65600
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[75]))
	e = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = Fn1723(m, c, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65602
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65603
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	d = Fn15667(m, l2, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	y = *(*int32)(unsafe.Add(a, _consts[78]))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65605
	B = Fn1723(m, c, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65606
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[79]))
	E = Fn1723(m, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65607
	G = *(*int32)(unsafe.Add(a, _consts[80]))
	H = Fn15667(m, l2, G, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65608
	J = *(*int32)(unsafe.Add(a, _consts[81]))
	K = Fn1723(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65609
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	O = Fn15667(m, l2, N, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65610
	Q = *(*int32)(unsafe.Add(a, _consts[83]))
	R = Fn1723(m, c, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65611
	T = *(*int32)(unsafe.Add(a, _consts[82]))
	f = Fn15667(m, l2, T, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65612
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	V = Fn1723(m, c, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65613
	X = Fn1573(m, c)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Z
		m.G0 = b + 32
		return X
	}
a:
	return 0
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
}
func Fn8957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, s, c, t, u, v, w, x, y, z, d, A, B int32
	var C, f, D, g, E, F, h, G, i, H, k, I, J, K, e, L int32
	var N, O, j, P, Q, R, l, n, o, S, T, U, V int32
	_, _ = J, Q
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85510
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l2 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85511
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	c = Fn15667(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85512
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85513
	u = *(*int32)(unsafe.Add(a, _consts[85]))
	v = Fn1952(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85514
	x = *(*int32)(unsafe.Add(a, _consts[86]))
	y = Fn1952(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85515
	d = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85516
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85517
	C = *(*int32)(unsafe.Add(a, _consts[87]))
	f = Fn1572(m, d, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85519
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85521
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[88]))
	h = Fn1572(m, g, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85523
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85525
	if i == k {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	J = Fn1572(m, i, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	n = 85526
	o = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	S = Fn1573(m, o)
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85527
	e = Fn22911(m, 82569200)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85528
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85529
	O = *(*int32)(unsafe.Add(a, _consts[90]))
	j = Fn1572(m, e, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85531
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	Q = Fn1572(m, j, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	n = 85532
	o = e
	goto d
}
func Fn9350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, w, b, x, e, y, f, z, A, B, j, C, l, g, D, h int32
	var E, F, G, c, H, d, I, i, k, n, J, K int32
	var o int64
	var p, q, L, N, O, P, Q, R, S, T, r, s, t, u, U float64
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 378489697992709
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	e = Fn9349(m, l0, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88126
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+152))
	j = m.T0[B].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88127
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	g = Fn13613(m, l, l2, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88128
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88130
	p = *(*float64)(unsafe.Add(a, uint32(g)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(g)+32))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+160))
	c = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	d = Fn22911(m, 83108928)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88132
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if c == 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88133
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88134
	if e == 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(i)+32))
	O = *(*float64)(unsafe.Add(a, uint32(e)+8))
	P = *(*float64)(unsafe.Add(a, uint32(i)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	R = *(*float64)(unsafe.Add(a, uint32(e)+32))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88135
	if j == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88136
	S = *(*float64)(unsafe.Add(a, uint32(c)+24))
	T = *(*float64)(unsafe.Add(a, uint32(j)+16))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	r = float64(0)
	if base.F64_lt(p, r) != 0 {
		goto c
	}
	s = r
d:
	t = float64(0)
	if base.F64_lt(q, t) != 0 {
		goto e
	}
	u = t
f:
	U = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = U
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = S
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(T, base.F64_add(base.F64_add(base.F64_add(u, Q), P), O))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(base.F64_add(base.F64_add(s, L), N), R)
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
	return d
b:
	return 0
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
	s = base.F64_neg(p)
	goto d
e:
	u = base.F64_neg(q)
	goto f
}
func Fn9398(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, e, v, w, f, x, y, z, j, A, g, B, k int32
	var l, C, D, E, F, d, G, c, H, h, I, n, o, J, i, K int32
	var L, N, O, p, P, q, Q, R, S, T, U, V int32
	var r int64
	var W float64
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73851962654725
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == s {
		goto b
	}
	Fn13663(m, e, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17196
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+184))
	j = m.T0[z].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if f == 0 {
		goto b
	}
	g = Fn13616(m, f, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17200
	if g == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17201
	W = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	l = Fn12062(m, W)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17202
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+192))
	d = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l1, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17203
	c = Fn22911(m, 83111256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17204
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	h = Fn22911(m, 82750104)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17205
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn5598(m, h, n, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17206
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17207
	p = Fn13840(m, c, float64(3))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17209
	if d == q {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+120))
	m.T0[S].(func(*base.Module, int32, int32))(m, d, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 48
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
}
func Fn9579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, b, v, j, w, f, e, x, y, z, c, g, k, A, h int32
	var d, B, l, C, n, D, E, F, G, o, H, I, J, K, i, L int32
	var p, q, N, r, O, P, Q, R, S int32
	var s int64
	var T, U, V float64
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 803399402520581
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	T = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	j = Fn13825(m, T)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187058
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	e = Fn11882(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187059
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	y = Fn11885(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	c = l1
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187061
	k = Fn11886(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187063
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	d = Fn9570(m, h, k, U)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g < 1 {
		goto e
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187065
	if c == l {
		goto b
	}
	Fn12997(m, c, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187066
	if d == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187067
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+148))
	m.T0[F].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187069
	if c == 0 {
		goto b
	}
	o = Fn13004(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187070
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+152))
	i = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187071
	if i == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187072
	V = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	q = Fn12062(m, V)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187074
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	r = Fn12994(m, c, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 187060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	P = Fn11885(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		c = r
		g = g + 1
		goto d
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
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
func Fn10557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, B, b, n, o, p, q, c, C, D, h, E, f, d, g, F int32
	var G, H, r, I, i, J, K, L, s, N, t, O, u, v, P, j int32
	var w, x, Q, R, S, T, U, y, z, k, A, V, l, W, X int32
	var Y int64
	e = 0
	B = m.G0
	b = B - 208
	m.G0 = b
	n = -1
	o = e
	p = e
	q = e
	c = e
c:
	if n == 1 {
		f = o
		d = p
		g = q
		goto d
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	h = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	f = C
	d = b + 176
	g = E
d:
	if f != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 15639
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	F = Fn25522(m, 83440848)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	H = *(*int32)(unsafe.Add(a, _consts[92]))
	r = Fn1951(m, F, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 15640
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	if r != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+184)) = 15641
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	j = i
	w = c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 15644
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = w
	x = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = x
	Q = Fn13659(m, g, j, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 208
	return Q
h:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto h
a:
	U = int32(m.ExcTag)
	Y = int64(m.ExcVals[0])
	m.ExcPending = 0
	if U == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	Fn95(m, s, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
f:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(L)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if f != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	N = 0
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = N
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 15642
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	Fn13983(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 15643
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	u = 10
	v = Fn12207(m, u, u, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = v
	w = v
	goto g
j:
	y = int32(Y)
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if A == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == b {
		goto m
	}
	l = 0
n:
	if l != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(b)+204))
		n = l
		o = z
		p = d
		q = g
		c = W
		goto c
	}
	Fn95(m, k, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = A
	goto n
}
func Fn10729(m *base.Module) {
	a := m.M
	var r, t, b, u, e, v, w, x, f, y, z, c, A, B, g, h int32
	var C, d, D, i, j, E, s, F, k, l, G, H, n, o, I, J int32
	var p, q, K, L, N, O int32
	r = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 673446577045506
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	e = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == r {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+72))
	f = m.T0[x].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156800
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156801
	c = Fn22907(m, 82492552, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156802
	B = 0
	g = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == B {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156803
	if h < 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= h {
		goto a
	}
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d+h<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156804
	D = 0
	i = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == D {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156805
	if j < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= j {
		goto a
	}
	s = 2
	*(*int32)(unsafe.Add(a, uint32(d+j<<(uint(s)%32)))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156806
	F = 0
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == F {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156807
	if l < 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+l<<2))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156808
	H = 0
	n = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == H {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156809
	if o < 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I <= o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+o<<2))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156810
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == J {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156811
	if q < 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(K <= q) {
		*(*int32)(unsafe.Add(a, uint32(d+q<<2))) = 5
		L = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 32
		return
	}
a:
	Fn22930(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn10806(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, g, o, p, q, h, r, s, t, c, u, v, w int32
	var x, y, z, A, d, e, B, C, D, i, E, F, G, H, I, J int32
	var K, L, N, f, O, P, Q, R, j, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75275
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[102]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = g | 1
	Fn10805(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75276
	p = Fn25522(m, 82980832)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = Fn1569(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75277
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = Fn25510(m, 83183456)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn22907(m, s, 5)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	v = Fn15630(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75279
	e = Fn22911(m, 83202184)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75280
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	C = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn15622(m, e, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	H = Fn15626(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75282
	f = Fn22911(m, 83202184)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	P = *(*int32)(unsafe.Add(a, _consts[104]))
	Q = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn15624(m, f, 2, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	V = Fn15631(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75285
	ab = Fn15228(m, h, c)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ad
		m.G0 = b + 32
		return ab
	}
a:
	return 0
}
func Fn10953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, p, b, q, r, s, t, u, v, c, f, w, x, y, d, z int32
	var A, k, B, e, C, D, E, g, F, h, G, l, H, I, J, K int32
	var L, n, N, O, P, Q, o, R, S, T, U, V int32
	var i int64
	_ = I
	j = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 325335182737414
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if l1 == j {
		c = j
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 1458 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75749
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn22911(m, 83442056)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75750
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	x = Fn25510(m, 82575928)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = Fn22907(m, x, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75751
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75752
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	A = *(*int32)(unsafe.Add(a, _consts[106]))
	k = Fn15667(m, l3, A, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	e = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75754
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	Fn1584(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75755
	E = *(*int32)(unsafe.Add(a, _consts[107]))
	g = Fn1572(m, e, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75757
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75759
	if h == l {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[108]))
	I = Fn1572(m, h, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75760
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = Fn1573(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = base.I32_div_s(d-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75761
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	Fn21184(m, f, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75763
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	if c == o {
		goto b
	}
	Fn5778(m, c, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 75764
	S = Fn8460(m)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 48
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
func Fn11179(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var k, t, b, u, e, v, w, x, c, y, z, A, B, C, D, E int32
	var F, G, f, H, I, l, J, K, n, o, L, p, N, h, q, i int32
	var d, O, P, Q, g, R, r, S, T, U, V, W, X, Y, Z int32
	var s, j float64
	k = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 703696031711236
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == k {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 163843
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163844
	s = float64(8)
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
		j = s
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163845
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	f = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163846
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163847
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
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
	return float64(0)
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return base.F64_add(l1, j)
h:
	j = float64(18)
	goto c
g:
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(l+J<<3)+16))
	if K&-2 != 4988 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	h = f
	q = l
	i = n
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163848
	d = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O != i {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, _consts[109]))
	if P == Q {
		goto d
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163849
	g = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R != i {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, _consts[109]))
	if r != S {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if T == r {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 163844
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+108))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto f
	}
	j = s
	goto c
i:
	o = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163847
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if o == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	h = o
	q = N
	i = p
	goto j
d:
	goto h
}
func Fn11694(m *base.Module) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, q, c, r, s, d int32
	var t, u, v, w int32
	var e int64
	_, _ = f, v
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169677
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn22911(m, 83025392)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169678
	k = Fn22911(m, 83025648)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169679
	n = Fn22911(m, 83025904)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169680
	p = Fn22911(m, 83026160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169681
	c = Fn22911(m, 83024872)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169682
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn11700(m, c, 0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169683
	d = Fn22911(m, 83024872)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = 1
	Fn11700(m, d, e, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = 0
		*(*int32)(unsafe.Add(a, _consts[115])) = d
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11700(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var q, r, b, s, h, i, t, u, e, v, w, x, y int32
	var j, d, k, l, n, o, f, c, g, p, z, A int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169653
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = *(*int32)(unsafe.Add(a, _consts[116]))
	if i&h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = i | 1
	Fn11694(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169654
	j = 0
	if l2 < j {
		goto d
	}
	d = l1
e:
	k = d >> 63
	l = l2 >> 63
	n = l2 ^ l - l
	f = d ^ k - k
	g = n
	o = f
	c = g
f:
	p = base.I64_rem_s(o, c)
	if p != 0 {
		f = c
		g = p
		o = f
		c = g
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	z = base.I64_div_s(n, c)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = base.I64_div_s(d, c)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	m.G0 = b + 32
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169655
	e = Fn22911(m, 82573472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169656
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn1605(m, e, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169657
	Fn22925(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = j - l1
	goto e
}
func Fn12029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, k, w, d, e, x, l, y, z, A, B int32
	var n, C, f, D, E, F, G, o, H, g, I, J, K, L, p, N int32
	var h, i, O, q, P, Q, c, j, R, S, T, U int32
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if l1 == r {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 132266
	u = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if u&1 != 0 {
		goto e
	}
	Fn18312(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132268
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == w {
		goto b
	}
	e = Fn18232(m, d, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132270
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if e == 0 {
		goto b
	}
	y = Fn18001(m, e, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132283
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	R = Fn17680(m, j, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return R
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132271
	A = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if A&1 != 0 {
		goto h
	}
	Fn18312(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132273
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == C {
		goto b
	}
	D = Fn18232(m, f, n)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = D
		goto c
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132277
	K = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132279
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	N = 0
	h = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == N {
		goto b
	}
	i = Fn18232(m, h, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132281
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if i == 0 {
		goto b
	}
	P = Fn18001(m, i, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132274
	F = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if F&1 != 0 {
		goto j
	}
	Fn18312(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 132276
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	H = 0
	g = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == H {
		goto b
	}
	I = Fn18232(m, g, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto c
}
func Fn12487(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, i, t, d, u, v, c, w, x, y, z, e, j int32
	var A, B, C, f, h, D, E, F, G, H, k, I, J, K, L, N int32
	var g, l, O, P, n, Q, o, R, S, p, T, U int32
	_, _, _, _, _ = E, G, J, L, R
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41114
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	i = *(*int32)(unsafe.Add(a, _consts[122]))
	if i&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = i | 1
	Fn12459(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	if l0 == 0 {
		p = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41115
	d = Fn22911(m, 82646704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3419(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41117
	c = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41120
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	y = Fn1709(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 1 {
		goto g
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41121
	j = Fn1702(m, l0, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 92 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41122
	B = Fn1709(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B+-1 <= e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41123
	f = e + 1
	h = Fn1702(m, l0, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h == 92 {
		goto i
	}
	if h == 110 {
		goto j
	}
	if h != 116 {
		g = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41124
	E = Fn1586(m, c, 9)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41120
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	l = g + 1
	O = Fn1709(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l < O {
		e = l
		goto h
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41130
	n = Fn1573(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41132
	if d == o {
		goto d
	}
	R = Fn3413(m, d, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = d
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return p
a:
	return 0
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41129
	L = Fn1586(m, c, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = e
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41126
	k = Fn1573(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41128
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if d == 0 {
		goto d
	}
	J = Fn3413(m, d, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	g = f
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41125
	G = Fn1586(m, c, 92)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = f
	goto b
}
func Fn12506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 float64, l10 float64) int32 {
	a := m.M
	var t, u, b, v, d, w, x, y, z, j, A, c, f, B, k, e int32
	var C, D, E, l, n, F, o, G, p, H, g, q, I, h, J, i int32
	var K, r, L, N int32
	var s int64
	var O float64
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177313429848069
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	d = Fn12494(m, l0, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41286
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-3637) < 2 {
		c = d
		goto c
	}
	j = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	c = j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41287
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if B == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41288
	e = Fn22911(m, 83109968)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41289
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	D = Fn18169(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41290
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	n = Fn18168(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41291
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41292
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	Fn13620(m, e, D, O, l, n, 0, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41295
	q = Fn13359(m, l1, l5, l6)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41296
	h = Fn12505(m, l0, l1, l2, l3, l7, l8, q, l9, l10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	r = h
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 48
	return r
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41293
	p = Fn18170(m, c, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 41294
	if l1 == 0 {
		goto b
	}
	g = p
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 41297
	i = Fn22911(m, 83114496)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	r = i
	goto g
}
func Fn12720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, b, s, e, c, t, u, v, d, j, w, x, f, g, y int32
	var k, z, A, B, C, D, E, l, n, F, G, H, I, J, K, h int32
	var L, o, N, O, P, i, Q, R, S, T int32
	var p int64
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 793443668328453
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == q {
		goto b
	}
	c = Fn15345(m, e, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184739
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184740
	u = Fn15346(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184741
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184742
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	d = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	j = Fn15347(m, c, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184744
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == x {
		goto b
	}
	g = Fn12281(m, f, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184745
	if d == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184746
	z = Fn13361(m, d, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = base.I32_div_s(l4-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = z
d:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184747
	n = Fn15347(m, c, 3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184748
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	Fn12876(m, l4, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = base.I32_div_s(l4-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184749
	h = Fn15347(m, c, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184751
	if h == o {
		goto b
	}
	N = Fn1709(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 48
	return N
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184752
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	i = Fn22911(m, 82587408)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1610(m, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184754
	Fn22925(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, b, z, h, i, A, j, B, k, C, l, n, D, E, F int32
	var o, p, G, c, q, d, H, I, r, s, e, J, t, u, K, f int32
	var L, N, O, v, w, P, Q, R, S int32
	var g int64
	_ = x
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 254197639413767
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn12484(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 59186
	j = Fn13436(m, 14)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59187
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn12900(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 59189
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	n = Fn14626(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59190
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	E = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if E&1 != 0 {
		goto c
	}
	Fn9366(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59191
	o = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = Fn17627(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59192
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59193
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	d = Fn17671(m, l, n, o, p, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59195
	I = 0
	r = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	s = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if d == I {
		goto b
	}
	e = Fn17737(m, d, k, s, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59197
	if e == t {
		goto b
	}
	u = Fn12890(m, e, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59198
	f = Fn22911(m, 83058936)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59199
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	N = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if N&1 != 0 {
		goto d
	}
	Fn12095(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59200
	v = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = Fn18204(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 59201
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Fn12462(m, f, u, v, w)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 48
		return f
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
func Fn12901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, b, u, c, v, e, h, w, i, f, x, y, j, z, k int32
	var l, A, B, n, C, D, E, F, G, H, o, I, J, d, p, K int32
	var L, g, N, O, q, P, Q, R, S, T int32
	var r int64
	_, _ = s, z
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 109169478729732
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	c = Fn22911(m, 83097176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25419
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25421
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	h = Fn13427(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25423
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == i {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = *(*int32)(unsafe.Add(a, _consts[130]))
	j = base.B2i32(x == y)
	if h == 0 {
		goto d
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25424
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	A = Fn3854(m, k, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25428
	p = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	K = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if K&1 != 0 {
		goto e
	}
	Fn12103(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25429
	g = Fn22911(m, 83042824)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25430
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn12102(m, g)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		q = 0
		P = *(*int32)(unsafe.Add(a, _consts[1]))
		Q = *(*int32)(unsafe.Add(a, _consts[2]))
		R = base.I32_div_s(c-Q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
		S = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 32
		return c
	}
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
d:
	if h != 0 {
		goto f
	}
	if j == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25425
	n = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	C = Fn3852(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25427
	o = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	I = Fn3852(m, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 25426
	E = Fn25522(m, 83099784)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn3849(m, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	goto c
}
func Fn13097(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var O, P, b, u, Q, R, j, v, k, l, f, n, g, S, T, U int32
	var w, o, h, V, W, X, Y, x, Z int32
	var aa, p, ab, q, i, y, r, c, z, ac, d, s, A, B, C, D float64
	var E, ad, e, t, F, ae, af, G, H float64
	var I, J, K, L, N int64
	_, _ = T, W
	O = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	aa = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	p = base.F64_sub(l1, aa)
	ab = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	q = base.F64_sub(l2, ab)
	i = base.F64_sqrt(base.F64_add(base.F64_mul(p, p), base.F64_mul(q, q)))
	if base.F64_lt(i, float64(0.001)) != 0 {
		x = u
		goto e
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137415
	y = base.F64_div(i, float64(10))
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	r = base.F64_floor(y)
	if base.F64_ge(base.F64_sub(y, r), float64(0.5)) != 0 {
		goto f
	}
	c = r
g:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	K = base.I64_trunc_sat_f64_s(c)
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137416
	z = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	d = base.F64_sub(l1, ac)
	if base.F64_eq(d, d) != 0 {
		goto j
	}
	A = d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137417
	j = base.I32_wrap_i64(K)
	if j < 5 {
		goto l
	}
	B = z
m:
	C = base.F64_abs(p)
	v = 5
	if v < j {
		goto n
	}
	k = v
o:
	D = base.F64_convert_i32_u(k)
	E = base.F64_abs(q)
	ad = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	e = base.F64_sub(l2, ad)
	if base.F64_eq(e, e) != 0 {
		goto p
	}
	F = e
q:
	l = O
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137419
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	af = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	N = (L*8602081037417187945 + 277363943098) & 281474976710655
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137420
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	g = Fn22911(m, 83102656)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137421
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = base.F64_convert_i32_u(l)
	H = base.F64_mul(B, base.F64_add(base.F64_mul(base.F64_convert_i64_u(int64(uint64(N)>>21)|(L*806876925344+352)&9007199120523264), float64(1.1102230246251565e-16)), float64(-0.5)))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_sub(base.F64_add(ae, base.F64_mul(base.F64_div(base.F64_mul(E, F), D), G)), base.F64_mul(base.F64_div(C, i), H))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_sub(base.F64_add(af, base.F64_mul(base.F64_div(base.F64_mul(A, C), D), G)), base.F64_mul(base.F64_div(E, i), H))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137423
	if n == 0 {
		goto b
	}
	T = Fn3413(m, n, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = l + 1
	if k != w {
		l = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137424
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	h = Fn22911(m, 83102656)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137425
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137427
	if o == 0 {
		goto b
	}
	W = Fn3413(m, o, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = Y
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 32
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
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto s
	}
	I = int64(-9223372036854775807 - 1)
t:
	if base.F64_ne(c, c) != 0 {
		goto u
	}
	J = I
v:
	K = J
	goto i
f:
	c = base.F64_add(r, float64(1))
	goto g
s:
	I = 9223372036854775807
	goto t
u:
	J = 0
	goto v
j:
	if base.F64_lt(d, float64(0)) != 0 {
		s = float64(-1)
		goto c
	}
	if base.F64_gt(d, float64(0)) == 0 {
		s = d
		goto c
	}
	s = float64(1)
c:
	A = s
	goto k
l:
	B = base.F64_div(z, float64(3))
	goto m
n:
	k = j
	goto o
p:
	if base.F64_lt(e, float64(0)) != 0 {
		t = float64(-1)
		goto d
	}
	if base.F64_gt(e, float64(0)) == 0 {
		t = e
		goto d
	}
	t = float64(1)
d:
	F = t
	goto q
a:
	return
}
func Fn13258(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, s, b, t, u, v, w, x, y, c, z, i, f, A, d, B int32
	var C, D, E, F, G, j, H, k, g, l, I, n, J, o, p, K int32
	var q, L, N, O, P int32
	var r, h float64
	e = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 113960
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l6 == e {
		c = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(l6)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-5089) {
		c = l6
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113962
	if l5 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 672123727118337
	z = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == z {
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	d = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if d == A {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if base.B2i32(D&-2 == 2176) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113964
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if G&-2 == 2176 {
		k = d
		goto f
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
	k = j
f:
	g = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113966
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	l = Fn12324(m, g, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113967
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if c == 0 {
		goto b
	}
	o = l
	p = 113968
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	Fn13226(m, c, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113973
	Fn13222(m, c, float64(0.5), q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113974
	r = float64(0.5)
	h = float64(0)
	Fn13259(m, c, l2, l3, r, r, h, h, h)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 48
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 113970
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113970
	n = Fn12324(m, d, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113971
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if c == 0 {
		goto b
	}
	o = n
	p = 113972
	goto g
}
func Fn13342(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, i, t, u, v, w, j, x, y, k, l, z, c int32
	var A, B, C, d, D, E, F, G, H, e, n, g, h, I, f, J int32
	var K, o, p, L, N, O, P, Q, R, S int32
	_ = q
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 56621
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	i = Fn22911(m, 83081944)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 56622
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	Fn12950(m, l0, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 56623
	v = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 56624
	j = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	x = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if x&1 != 0 {
		goto e
	}
	Fn12236(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 56626
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if l0 == k {
		goto b
	}
	Fn12951(m, l0, j, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 56627
	c = Fn22911(m, 82839592)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 687194767520
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 56628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	B = Fn25510(m, 82491784)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 687194767520
	d = Fn23101(m, B, b+12, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	e = k
f:
	n = 0
	g = n
	h = n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 56629
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I <= e {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 56630
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 56631
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J <= h {
		goto c
	}
	K = 32
	*(*uint16)(unsafe.Add(a, uint32((f+13)&-2+g))) = uint16(K)
	o = g + 2
	if o != 320 {
		g = o
		h = h + 1
		goto g
	}
	p = e + 1
	if p != 160 {
		e = p
		goto f
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = base.I32_div_s(l0-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 48
	return
a:
	return
c:
	Fn22930(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
}
func Fn13687(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var l, n, o, p, b, i, e, q, c, r, s, t, f, u, v, w int32
	var j, x, y, z, g, A, d, B, C, D, h, E, F, G, k, H int32
	var I, J, K int32
	_, _, _ = o, v, F
	l = l6
	n = l7
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if base.F64_eq(l2, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 87860
	e = Fn22911(m, 82573472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87861
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87862
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87863
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	f = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87865
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	v = Fn1982(m, f, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87866
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87867
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1605(m, e, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87868
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, e)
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
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 87869
	g = Fn22911(m, 82573472)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87870
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87871
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87872
	D = *(*int32)(unsafe.Add(a, _consts[140]))
	h = Fn1572(m, d, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87874
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	F = Fn1982(m, h, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87875
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn1573(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87876
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1605(m, g, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 87877
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+57)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	m.G0 = b + 32
	return
a:
	return
}
func Fn13707(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, b, w, c, x, d, i, j, k, y, e, n, f, z, l int32
	var o, A, g, h, B, p, C, q, D, E, F, G, H, I int32
	var r int64
	var J, K, L, s, N, O, P, t float64
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 771900112371716
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	c = Fn13706(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179723
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179725
	if j == 0 {
		goto a
	}
	k = Fn19133(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179727
	if i == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179728
	f = Fn22911(m, 83102656)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179729
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if e == 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(i)+8))
	K = *(*float64)(unsafe.Add(a, uint32(e)+16))
	L = *(*float64)(unsafe.Add(a, uint32(e)+8))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = L
	s = base.F64_mul(K, J)
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179731
	if c == l {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)+24))
	O = *(*float64)(unsafe.Add(a, uint32(f)+8))
	P = *(*float64)(unsafe.Add(a, uint32(c)+16))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179732
	if l1 == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179733
	Fn12997(m, l1, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179734
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn22911(m, 83039216)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179735
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	t = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_add(base.F64_sub(base.F64_mul(N, t), s), float64(-2))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_sub(base.F64_mul(P, t), O)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179736
	p = Fn12994(m, l1, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179738
	if g == q {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+148))
	m.T0[F].(func(*base.Module, int32, int32))(m, g, p)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return
	}
b:
	return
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
}
func Fn13824(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var i, j, b, k, l, n, o, f, p, q, r, s, t, u, v, w int32
	var x, g, y, z, A, B, C, c, D, E, F, G, d, H, I, J int32
	var e, K, L, N, O, P, Q, R, S, T int32
	var h, U float64
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 186375
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l0 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186376
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+184))
	f = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186377
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186378
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+140))
	h = m.T0[s].(func(*base.Module, int32, int32, float64) float64)(m, l1, f, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186379
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+184))
	g = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186380
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+188))
	U = m.T0[B].(func(*base.Module, int32, int32, float64) float64)(m, l1, g, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186381
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	c = Fn22911(m, 83039216)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186382
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186383
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+192))
	d = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186384
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 92308
	e = Fn22911(m, 83119296)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(U, h)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186386
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if d == L {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+120))
	m.T0[Q].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 48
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
func Fn14103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, t, g, u, v, w, x, y, z, k, h int32
	var e, A, B, C, d, D, E, F, G, H, I, J, K, L, f, N int32
	var l, O, P, Q, R, S, i, n, T, j, U, V, W, X, Y, Z int32
	var aa, ab, ac int32
	var o int64
	_, _ = p, U
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 684647851753476
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	c = Fn22911(m, 83134112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159408
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	g = Fn22911(m, 82646704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159409
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn3419(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	if l2 != 0 {
		goto d
	}
	k = -1
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159410
	if l0 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159413
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+224))
	d = m.T0[C].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 159414
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159415
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+108))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159416
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+104))
	f = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159418
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	l = 0
	if f == l {
		i = l
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if 4294967293 < uint32(Q+-6331) {
		i = f
		goto c
	}
	R = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = R
c:
	n = Fn14103(m, i, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 159420
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	U = Fn3413(m, j, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 159415
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+108))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto g
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return c
a:
	return 0
d:
	k = 1
	goto e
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
func Fn14556(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, k, s, g, t, u, c, v, w, x, y int32
	var h, z, A, B, C, D, d, E, F, G, H, i, I, J, K, L int32
	var N, l, e, O, P, Q, R, j, S, T, U, V, W, X, f, Y int32
	var Z int32
	_, _, _, _, _, _, _ = n, x, A, G, J, Q, T
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, _consts[141]))
	if q == r {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, _consts[143]))
	if k == s {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = *(*int32)(unsafe.Add(a, _consts[144]))
	if k != u {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47021
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47022
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47023
	x = Fn1586(m, c, 60)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47024
	h = Fn1572(m, c, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47026
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	A = Fn1586(m, h, 62)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47027
	C = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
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
d:
	X = *(*int32)(unsafe.Add(a, _consts[142]))
	f = X
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47035
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	e = Fn22911(m, 82569200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47036
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47037
	Q = Fn1586(m, e, 34)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47038
	j = Fn1572(m, e, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47040
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	T = Fn1586(m, j, 34)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47041
	V = Fn1573(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = V
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47028
	d = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47029
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47030
	G = Fn1586(m, d, 39)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47031
	i = Fn1572(m, d, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47033
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	J = Fn1586(m, i, 39)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47034
	L = Fn1573(m, d)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		f = L
		goto c
	}
a:
	return 0
}
func Fn14603(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, b, x, l, d, y, n, e, z, f, A, o, p, q, B int32
	var c, C, D, E, g, F, h, G, r, H, i, I, j, J, s, K int32
	var L, t, N, O, P, k, Q, R, S, T int32
	var u int64
	_, _ = v, K
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 207623014055941
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	d = Fn14604(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48342
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	e = Fn14605(m, d, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48343
	f = Fn22911(m, 82571424)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48344
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	q = Fn1583(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	c = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48346
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48347
	E = *(*int32)(unsafe.Add(a, _consts[145]))
	g = Fn1572(m, c, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48349
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48351
	if h == r {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[146]))
	i = Fn1572(m, h, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48353
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	j = Fn1572(m, i, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48355
	if j == s {
		goto b
	}
	K = Fn1586(m, j, 41)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48356
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	t = Fn1573(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48357
	Fn1605(m, f, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48358
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn22925(m, f)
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
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48359
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = Fn22911(m, 82574504)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48360
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	Fn1648(m, k, e)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 48
		return k
	}
a:
	return 0
}
func Fn14971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, p, b, q, r, s, t, u, e, v, f, c, i, g, w, j int32
	var x, y, z, k, A, B, h, l, C, D, n, E, F, G, H, o int32
	var I, J, K, L, N, O, P, Q int32
	d = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125707
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125708
	u = *(*int32)(unsafe.Add(a, _consts[147]))
	e = Fn5573(m, l1, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125709
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125710
	f = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125711
	if l5 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125712
	g = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == w {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125713
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn5511(m, l1, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125715
	y = Fn5521(m, l1, 1, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125719
	l = Fn5530(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125720
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	D = *(*int32)(unsafe.Add(a, _consts[35]))
	n = Fn12457(m, l, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125721
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	F = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if F&1 != 0 {
		goto e
	}
	Fn5900(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125722
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	I = Fn5516(m, l1, l2, h, n, o, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = base.I32_div_s(l0-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	P = *(*int32)(unsafe.Add(a, uint32(b)))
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
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 125717
	if c == k {
		goto b
	}
	A = Fn15298(m, c, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = A
	goto d
}
func Fn15122(m *base.Module, l0 int32) {
	a := m.M
	var o, q, b, r, g, s, h, i, t, c, u, d, e, v, w, x int32
	var y, z, A, f, j, B, k, C, l, D, E, n, F, p, G, H int32
	var I, J, K, L int32
	var N float64
	var O, P, Q, R float32
	_ = H
	o = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 388333763035138
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == o {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	Fn21590(m, g, base.F32_demote_f64(N))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90418
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	Fn21604(m, i, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = (c + 15) & -4
	if u < 2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90419
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= 0 {
		goto c
	}
	O = *(*float32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90420
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= 1 {
		goto c
	}
	P = *(*float32)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90422
	if d == 0 {
		goto b
	}
	Fn21589(m, d, O, P, float32(0))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return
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
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90427
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90429
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	k = Fn21519(m, j, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90431
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	l = Fn21524(m, k, float32(0))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90433
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[151]))
	n = Fn21519(m, l, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90435
	if n == p {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+28))
	H = Fn21517(m, n, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90423
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= 0 {
		goto c
	}
	Q = *(*float32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90424
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= 0 {
		goto c
	}
	R = *(*float32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90426
	if d == 0 {
		goto b
	}
	Fn21589(m, d, Q, R, float32(0))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, i, u, e, v, w, x, y, z, j, A int32
	var c, B, k, l, f, C, D, n, E, F, G, g, H, I, o, J int32
	var K, p, L, N, O, P, Q, R int32
	var h int64
	_ = q
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25894357827590
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	d = Fn22911(m, 83206960)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6030
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = *(*int32)(unsafe.Add(a, _consts[152]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = i | 1
	Fn15768(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6031
	e = Fn22911(m, 82646704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6033
	x = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if x&1 != 0 {
		goto d
	}
	Fn9366(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6034
	z = 0
	j = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn5500(m, d, l2, j, z, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6035
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	c = Fn22911(m, 83213824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6036
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6037
	k = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6038
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	f = Fn22911(m, 82645600)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6039
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	Fn3393(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	g = Fn22911(m, 82645600)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	Fn3393(m, g)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		o = 0
		J = *(*int32)(unsafe.Add(a, _consts[1]))
		K = *(*int32)(unsafe.Add(a, _consts[2]))
		p = 2048
		L = base.I32_div_s(c-K, p)
		*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
		N = *(*int32)(unsafe.Add(a, _consts[1]))
		O = *(*int32)(unsafe.Add(a, _consts[2]))
		P = base.I32_div_s(d-O, p)
		*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(d)+76)) = e
		*(*int32)(unsafe.Add(a, uint32(d)+80)) = c
		Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 48
		return d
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
func Fn16035(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, d, v, w, h, e, x, y, z, c, A int32
	var k, B, C, D, E, F, G, H, I, f, J, l, K, L, N, O int32
	var P, g, n, Q, R, o, S, T, U, V, W, X, Y, Z, i, aa int32
	var j, ab, ac int32
	var p int64
	_, _ = q, S
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 523419074428932
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = Fn16033(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121869
	d = Fn22911(m, 82646704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121870
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn3419(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121872
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121874
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+224))
	c = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121875
	if c == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121876
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+108))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		j = d
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121877
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+104))
	f = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121878
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	l = 0
	if f == l {
		g = l
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if N&-2 == 4984 {
		g = f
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121879
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Q = Fn5885(m, n, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121881
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if d == o {
		goto b
	}
	S = Fn3413(m, d, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121876
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+108))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto f
	}
	j = d
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return j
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121883
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+108))
	j = aa
	goto c
a:
	return 0
}
func Fn16057(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, n, r, s, t, u, c, v, d, w, x, y, z int32
	var A, h, e, B, C, D, E, F, f, G, H, I, J, K, g, L int32
	var N, O, P, Q, R, S, T int32
	var i, j, k, l float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181545
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	if n&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = n | 1
	Fn16080(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181546
	if l0 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181547
	i = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	t = Fn25510(m, 83106976)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181548
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 83106976)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181549
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = l
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	h = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181550
	e = Fn22911(m, 83106976)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181551
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = l
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181552
	f = Fn22911(m, 83106976)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181553
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = i
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = l
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = l
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181554
	g = Fn22911(m, 83106976)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181555
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = i
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = k
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = base.I32_div_s(c-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181556
	R = Fn3469(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return R
}
func Fn16142(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, g, p, d, q, r, h, s, t, u, e, v, w int32
	var x, c, y, z, A, B, C, D, E, F, G, f, H, I, J, K int32
	var i, L, j, k, N, O, P, Q, R, S, T, U, V, W int32
	_, _, _ = l, t, O
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181363
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[154]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = g | 1
	Fn16080(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181364
	d = Fn22911(m, 82646704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181365
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3419(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181366
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181367
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	h = Fn13631(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181368
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181369
	t = Fn3413(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181370
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181372
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181373
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181374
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
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181375
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	f = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181378
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-6265) < 2 {
		j = f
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
	k = Fn13574(m, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181379
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	O = Fn3413(m, d, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181374
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+108))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto e
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return d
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
}
func Fn16342(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, k, w, x, f, y, z, g, A, B, C, D, l int32
	var n, E, o, c, F, p, G, H, I, J, K, d, L, N, h, O int32
	var P, Q, i, R, S, T, U, j, V, q, r, W, X, e, Y, Z int32
	var s int64
	_, _ = t, W
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 179207510425604
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	k = *(*int32)(unsafe.Add(a, _consts[155]))
	if k&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = k | 1
	Fn16340(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41726
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if l0 == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41727
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	y = *(*int32)(unsafe.Add(a, _consts[157]))
	z = *(*int32)(unsafe.Add(a, _consts[158]))
	g = Fn2175(m, l0, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41728
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	B = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if B&1 != 0 {
		goto f
	}
	Fn4157(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41730
	D = 0
	l = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if g == D {
		goto b
	}
	n = Fn2188(m, g, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41732
	if f == o {
		goto b
	}
	c = Fn3383(m, f, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41733
	if c == p {
		d = 0
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-1) < 2 {
		d = c
		goto d
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41734
	L = Fn5745(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41735
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	h = Fn2252(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41736
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	P = Fn5745(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41737
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	R = Fn5745(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41738
	T = *(*int32)(unsafe.Add(a, _consts[157]))
	U = *(*int32)(unsafe.Add(a, _consts[158]))
	j = Fn2175(m, l0, T, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41740
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if j == q {
		goto b
	}
	W = Fn2188(m, j, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = q
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return e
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
func Fn16987(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, g, e, v, w, x, p, y, q, h, z, c, i int32
	var A, j, B, C, k, D, l, E, F, G, r, H, d, n, I, J int32
	var K, o, L, N, O, f, P, Q int32
	_ = v
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 642552877285377
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == s {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149608
	e = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[161]))
	x = *(*int32)(unsafe.Add(a, _consts[162]))
	p = base.B2i32(e == w) | base.B2i32(e == x)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149609
	y = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 642149150359553
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == y {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	if z != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149611
	if c == 0 {
		goto a
	}
	i = Fn16988(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149612
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149614
	j = *(*int32)(unsafe.Add(a, uint32(i)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	B = Fn15501(m, j, float64(-2))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	f = B
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 48
	return f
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149621
	r = Fn16986(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149623
	if d == 0 {
		goto a
	}
	n = Fn16991(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149625
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto a
	}
	J = Fn15501(m, n, base.F64_convert_i32_s(0-r))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	f = J
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149616
	if c == 0 {
		goto a
	}
	k = Fn16989(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149618
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto a
	}
	l = Fn16990(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149620
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto a
	}
	F = Fn15501(m, l, float64(1))
	a = m.M
	G = m.ExcPending
	if G == 0 {
		f = F
		goto c
	}
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149627
	if d == 0 {
		goto a
	}
	o = Fn16991(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149629
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto a
	}
	N = Fn15501(m, o, base.F64_convert_i32_s(r))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	f = N
	goto c
}
func Fn16999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, n, b, o, h, e, p, q, r, s, t, c, u, v, w, x int32
	var y, z, A, B, C, f, D, k, E, F, G, H, I, i, J, K int32
	var L, N, O, P, Q, R, S, g, T, l, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, d, af, ag int32
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 559054418083842
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == j {
		goto c
	}
	e = Fn4076(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130167
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+224))
	c = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130168
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130169
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+108))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = q
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130170
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+104))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130171
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	k = 0
	if f == k {
		i = k
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if 4294967293 < uint32(G+-6227) {
		i = f
		goto d
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
d:
	if i != l1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130172
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+108))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130173
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+104))
	g = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130174
	if g == l {
		d = P
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if 4294967293 < uint32(W+-6227) {
		d = g
		goto b
	}
	X = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	m.G0 = b + 32
	return d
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
f:
	d = Z
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130169
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+108))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto g
	}
	goto f
	goto f
}
func Fn17063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, g, u, c, v, d, w, k, x, e, y, z, A int32
	var B, h, C, i, j, D, l, E, f, F, n, G, o, H, p, I int32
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 639855637823493
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if l1 == r {
		goto b
	}
	g = Fn13004(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	c = Fn17059(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148980
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148981
	d = Fn16958(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if d == 0 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148983
	O = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	k = Fn16970(m, N, O)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148985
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148986
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	h = Fn17062(m, l0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148987
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	P = Fn15477(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148990
	l = Fn12062(m, P)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148992
	f = Fn16962(m, l1, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148994
	if h == n {
		goto b
	}
	Q = Fn15477(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148995
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = Fn12063(m, Q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148997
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148998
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
func Fn17083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, g, u, c, v, d, w, k, x, e, y, z, A int32
	var B, h, C, i, j, D, l, E, f, F, n, G, o, H, p, I int32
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 640907904811013
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if l1 == r {
		goto b
	}
	g = Fn13004(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	c = Fn17079(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149225
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149226
	d = Fn16958(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149227
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if d == 0 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149228
	O = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	k = Fn16970(m, N, O)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149230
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149231
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	h = Fn17082(m, l0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149232
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149234
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	P = Fn15477(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149235
	l = Fn12062(m, P)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149237
	f = Fn16962(m, l1, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149239
	if h == n {
		goto b
	}
	Q = Fn15477(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149240
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = Fn12063(m, Q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149242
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149243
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
func Fn17112(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, n, b, o, h, e, p, q, r, s, t, c, u, v, w, x int32
	var y, z, A, B, C, f, D, k, E, F, G, H, I, i, J, K int32
	var L, N, O, P, Q, R, S, T, g, U, l, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, d, ag, ah int32
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 638489838223362
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == j {
		goto c
	}
	e = Fn16992(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148662
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+224))
	c = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148663
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148664
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+108))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = q
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148665
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+104))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	k = 0
	if f == k {
		i = k
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if 4294967293 < uint32(G+-6227) {
		i = f
		goto d
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != J {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148667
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
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148668
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+104))
	g = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148669
	if g == l {
		d = Q
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if 4294967293 < uint32(X+-6227) {
		d = g
		goto b
	}
	Y = Fn25607(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 32
	return d
c:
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
	return 0
f:
	d = aa
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148664
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+108))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto g
	}
	goto f
	goto f
}
func Fn17145(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, g, u, c, v, d, w, k, x, e, y, z, A int32
	var B, h, C, i, j, D, l, E, f, F, n, G, o, H, p, I int32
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 639292997107717
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if l1 == r {
		goto b
	}
	g = Fn13004(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148848
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	c = Fn17141(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148849
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148850
	d = Fn16958(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148851
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if d == 0 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148852
	O = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	k = Fn16970(m, N, O)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148854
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148855
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	h = Fn17144(m, l0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148856
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148858
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	P = Fn15477(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148859
	l = Fn12062(m, P)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148861
	f = Fn16962(m, l1, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148863
	if h == n {
		goto b
	}
	Q = Fn15477(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148864
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = Fn12063(m, Q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148866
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148867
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
func Fn17602(m *base.Module) int32 {
	a := m.M
	var e, f, c, g, h, i, d, j, k, l, n, o, p, b, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	_ = e
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 612801638825984
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = Fn25510(m, 83279200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 34)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[163]))
		n = *(*int32)(unsafe.Add(a, _consts[1]))
		o = *(*int32)(unsafe.Add(a, _consts[2]))
		p = base.I32_div_s(d-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(k)
		b = (d + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(b))) = l
		q = *(*int32)(unsafe.Add(a, _consts[164]))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
		r = *(*int32)(unsafe.Add(a, _consts[165]))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
		s = *(*int32)(unsafe.Add(a, _consts[166]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[167]))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
		u = *(*int32)(unsafe.Add(a, _consts[168]))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
		v = *(*int32)(unsafe.Add(a, _consts[169]))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
		w = *(*int32)(unsafe.Add(a, _consts[170]))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
		x = *(*int32)(unsafe.Add(a, _consts[171]))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
		y = *(*int32)(unsafe.Add(a, _consts[172]))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
		z = *(*int32)(unsafe.Add(a, _consts[173]))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
		A = *(*int32)(unsafe.Add(a, _consts[174]))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
		B = *(*int32)(unsafe.Add(a, _consts[175]))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
		C = *(*int32)(unsafe.Add(a, _consts[176]))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
		D = *(*int32)(unsafe.Add(a, _consts[177]))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
		E = *(*int32)(unsafe.Add(a, _consts[178]))
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
		F = *(*int32)(unsafe.Add(a, _consts[179]))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
		G = *(*int32)(unsafe.Add(a, _consts[180]))
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
		H = *(*int32)(unsafe.Add(a, _consts[181]))
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
		I = *(*int32)(unsafe.Add(a, _consts[182]))
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
		J = *(*int32)(unsafe.Add(a, _consts[183]))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
		K = *(*int32)(unsafe.Add(a, _consts[184]))
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
		L = *(*int32)(unsafe.Add(a, _consts[185]))
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
		N = *(*int32)(unsafe.Add(a, _consts[186]))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
		O = *(*int32)(unsafe.Add(a, _consts[187]))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
		P = *(*int32)(unsafe.Add(a, _consts[188]))
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
		Q = *(*int32)(unsafe.Add(a, _consts[189]))
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
		R = *(*int32)(unsafe.Add(a, _consts[190]))
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
		S = *(*int32)(unsafe.Add(a, _consts[191]))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
		T = *(*int32)(unsafe.Add(a, _consts[192]))
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
		U = *(*int32)(unsafe.Add(a, _consts[193]))
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
		V = *(*int32)(unsafe.Add(a, _consts[194]))
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
		W = *(*int32)(unsafe.Add(a, _consts[195]))
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
		X = *(*int32)(unsafe.Add(a, _consts[196]))
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
		Y = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, _consts[0])) = Y
		m.G0 = c + 16
		return d
	}
a:
	return 0
}
func Fn17655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, b, v, g, w, h, x, c, d, y, z, A, B, i, C int32
	var j, f, D, E, e, F, G, H, I, J, k, l, K, L, n, o int32
	var p, q, N, O, P, r, Q, R, S, T, U int32
	var s int64
	_, _, _ = t, O, R
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 488183162732548
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	g = *(*int32)(unsafe.Add(a, _consts[197]))
	if g&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[197])) = g | 1
	Fn17657(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113665
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113666
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l0 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x < 1 {
		goto c
	}
	c = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113667
	d = Fn3618(m, l0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113669
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if 4294967293 < uint32(B+-3669) {
		j = d
		goto g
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
g:
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	D = Fn17658(m, f, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113672
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn3618(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113673
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113675
	G = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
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
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113677
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	R = Fn3413(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
h:
	r = c + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r < Q {
		c = r
		goto f
	}
	goto c
i:
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-3669) < 4294967294 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113675
	k = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	o = e
	p = k
k:
	q = Fn17659(m, o, l1, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113676
	O = Fn3621(m, l0, c, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
j:
	l = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 113675
	L = 0
	n = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l == L {
		goto b
	}
	o = l
	p = n
	goto k
}
func Fn17662(m *base.Module, l0 int32) {
	a := m.M
	var p, t, b, u, h, i, v, c, w, x, d, y, e, z, f, j int32
	var A, B, C, D, E, k, F, g, q, G, H, I, J, K, l, r int32
	var L, N, n, s, O, P, o, Q, R, S int32
	p = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 186500364894212
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == p {
		goto b
	}
	i = Fn4071(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43425
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto b
	}
	c = Fn4085(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43426
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43427
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(x != 0) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43429
	d = Fn4097(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43430
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 83283696)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43431
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43433
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	j = 0
	if f == j {
		k = j
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-1) < 2 {
		k = f
		goto c
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = D
c:
	Fn17663(m, e, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43434
	if g == q {
		l = j
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-1) < 2 {
		l = g
		goto d
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = J
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43435
	r = Fn17649(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43436
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	Fn17664(m, e, l, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43437
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43438
	Fn17653(m, l0, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43427
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43440
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if o == 0 {
		goto b
	}
	Fn4080(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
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
func Fn17716(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, d, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, g, G, e, H, I, J, f, K, L, N, O int32
	var j, P, h, i, Q, R, S, T, U, V, W, c, X, Y, Z, k int32
	var aa int32
	var l int64
	_, _ = n, X
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188531884425220
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = *(*int32)(unsafe.Add(a, _consts[199]))
	d = Fn17676(m, l0, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43897
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	s = *(*int32)(unsafe.Add(a, _consts[200]))
	t = Fn1736(m, s, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43898
	v = *(*int32)(unsafe.Add(a, _consts[201]))
	w = Fn1736(m, v, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43899
	y = *(*int32)(unsafe.Add(a, _consts[202]))
	z = Fn1736(m, y, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43900
	B = *(*int32)(unsafe.Add(a, _consts[203]))
	C = Fn1736(m, B, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43901
	E = Fn25522(m, 83316896)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = Fn3850(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43903
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	e = Fn3591(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43904
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43905
	I = Fn3592(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto i
	}
	c = 0
c:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[204]))
	m.G0 = b + 32
	if c != 0 {
		goto j
	}
	k = Z
k:
	return k
a:
	return 0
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
	W = *(*int32)(unsafe.Add(a, _consts[205]))
	c = W
	goto c
e:
	V = *(*int32)(unsafe.Add(a, _consts[205]))
	c = V
	goto c
f:
	U = *(*int32)(unsafe.Add(a, _consts[206]))
	c = U
	goto c
g:
	T = *(*int32)(unsafe.Add(a, _consts[204]))
	c = T
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43906
	f = Fn3593(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43907
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43909
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if base.B2i32(O&-2 == 728) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43909
	h = f
m:
	i = Fn2002(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	R = Fn1736(m, i, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto h
	}
	c = h
	goto c
l:
	j = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43909
	if j == 0 {
		goto b
	}
	h = j
	goto m
j:
	k = c
	goto k
}
func Fn17886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, o, h, p, q, r, s, d, t, i, u, v, w, c int32
	var x, e, y, z, A, B, C, j, D, E, F, G, f, H, g, I int32
	var J, K, L, N, O, P int32
	var k float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177293
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	h = Fn17493(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177294
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+192))
	d = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177297
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+192))
	c = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177298
	e = Fn22911(m, 83119296)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177299
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = float64(18)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177300
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177301
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+120))
	m.T0[B].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177302
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn12062(m, float64(18))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177303
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+192))
	f = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177304
	g = Fn22911(m, 83119296)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = float64(-18)
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = float64(18)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177307
	if f == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+120))
	m.T0[L].(func(*base.Module, int32, int32))(m, f, g)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
func Fn18008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, e, j, t, f, u, d, v, w, x, y int32
	var z, A, g, h, B, C, D, E, F, k, G, H, l, I, J, n int32
	var K, L, N, O, P, Q, R, S, i, T, U, V, W, X int32
	var o int64
	_, _ = p, E
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 185430918037508
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	c = Fn22911(m, 83308112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43175
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	j = *(*int32)(unsafe.Add(a, _consts[207]))
	if j&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[207])) = j | 1
	Fn18217(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43176
	f = Fn22911(m, 83298680)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43177
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43179
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	w = Fn1709(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn1571(m, d, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43180
	z = Fn1709(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 1 {
		goto e
	}
	g = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43181
	h = Fn1702(m, l1, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 46 {
		goto b
	}
	if h == 95 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43183
	C = Fn1917(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn1586(m, d, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43180
	k = g + 1
	G = Fn1709(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k < G {
		g = k
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43184
	l = Fn1573(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43185
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn18218(m, f, 0, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43187
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if e == n {
		goto g
	}
	K = Fn18011(m, e, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[1]))
		Q = *(*int32)(unsafe.Add(a, _consts[2]))
		R = base.I32_div_s(c-Q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
		S = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 32
		return c
	}
a:
	return 0
g:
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 43189
	i = Fn22911(m, 82573472)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43190
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	U = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn1605(m, i, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43191
	Fn22925(m, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, b, l, c, n, o, p, q, r, s, t, u, d, v int32
	var w, x, y, z, A, B, C, e, D, E, F, G, H, I, f, J int32
	var K, L, N, O, P, g, Q, R, S, T, U, V, h, W, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	_ = j
	i = l1
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81835
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = Fn22911(m, 82661232)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81836
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = Fn25522(m, 83299800)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn3810(m, c, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81837
	d = Fn22911(m, 82661232)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81838
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	w = Fn25522(m, 83299800)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn3810(m, d, w)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81839
	e = Fn22911(m, 82673568)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn4057(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = base.I32_div_s(l0-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81841
	f = Fn22911(m, 82673568)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81842
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn4057(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = base.I32_div_s(l0-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81843
	g = Fn22911(m, 82673568)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81844
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn4057(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = base.I32_div_s(l0-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81845
	h = Fn22911(m, 82661232)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81846
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	X = Fn25522(m, 83300312)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn3810(m, h, X)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[1]))
		ac = *(*int32)(unsafe.Add(a, _consts[2]))
		ad = base.I32_div_s(l0-ac, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(aa)
		*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
		ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18217(m *base.Module) {
	a := m.M
	var r, s, b, t, j, u, c, v, f, w, x, d, y, k, l, e int32
	var g, h, i, z, A, n, B, C, D, E, F, G, o, p, H, I int32
	var J, K int32
	var q int64
	_, _ = r, H
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 198646532407300
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	j = *(*int32)(unsafe.Add(a, _consts[207]))
	if j&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[207])) = j | 1
	Fn18217(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46252
	c = Fn18256(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46253
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46254
	w = Fn25510(m, 83298680)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = Fn22907(m, w, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f < 1 {
		goto e
	}
	k = 15
	l = -4
	e = 0
	g = (d + k) & l
	h = (c + k) & l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46255
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = Fn22911(m, 83298680)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46256
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= e {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46257
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn18218(m, i, n, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 46258
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C <= e {
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = base.I32_div_s(d-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	o = 4
	p = e + 1
	if f != p {
		e = p
		g = g + o
		h = h + o
		goto f
	}
e:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[208])) = d
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn18218(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 198526273323008
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[207]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[207])) = c | 1
	Fn18217(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn18266(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, j, c, v, w, x, y, k, z, l, d, A, B int32
	var C, D, n, E, o, e, F, G, H, I, f, J, p, g, K, L int32
	var N, O, h, P, Q, R, S, T, q, U, V, i, r, W, X, Y int32
	var Z int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 199715979264003
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	j = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn17681(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46502
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+144))
	k = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46503
	l = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	d = Fn17681(m, l0, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46505
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+112))
	n = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46506
	o = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	e = Fn17681(m, l0, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46508
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+128))
	f = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46509
	p = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	g = Fn17681(m, l0, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+128))
	h = m.T0[O].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46512
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46513
	Q = Fn13425(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 400 {
		i = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46514
	S = Fn13425(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46516
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if f == q {
		goto b
	}
	U = Fn13394(m, f, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = U
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46517
	if n == -1 {
		goto d
	}
	r = n
e:
	W = Fn13435(m, k, i, r)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Y
		m.G0 = b + 32
		return W
	}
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
d:
	r = 14
	goto e
}
func Fn18438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, b, l, c, n, o, p, q, r, s, d, t, u, g, v int32
	var w, x, h, y, z, A, B, C, D, E, F, G, H, I, e, i int32
	var J, K, L, N, O, P, Q, f, R, S, T, U int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141877
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn22911(m, 82646704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141878
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141879
	d = Fn22911(m, 82646704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141880
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3419(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	if l5 == g {
		goto c
	}
	h = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141881
	if l4 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141882
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	B = Fn18439(m, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141883
	D = Fn18439(m, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141884
	F = Fn18439(m, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141885
	H = Fn18439(m, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141886
	e = *(*int32)(unsafe.Add(a, uint32(l5)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141888
	i = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if e == 0 {
		goto b
	}
	J = Fn12313(m, e, i)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[1]))
		O = *(*int32)(unsafe.Add(a, _consts[2]))
		P = base.I32_div_s(l0-O, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = J
		Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return
	}
a:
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141889
	f = Fn22911(m, 82587408)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141890
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141891
	Fn22925(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18665(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var r, s, b, t, e, u, v, f, w, x, y, z, g, A, h, B int32
	var i, C, j, D, k, E, l, F, n, G, H, I, J, K, L, N int32
	var O int32
	var c, o, d, p, q, P, Q float64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 180730
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	e = Fn22911(m, 83119808)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180731
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn13868(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180733
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = base.F64_div(base.F64_mul(l2, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(c)), float64(0.05)) == f {
		goto d
	}
	d = float64(0)
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180735
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	p = float64(0)
	Fn13873(m, g, p, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180737
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	Fn13873(m, h, float64(-9), float64(-4))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180739
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	Fn13873(m, i, float64(-5), float64(0))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180741
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	Fn13873(m, j, float64(-9), float64(4))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180743
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	q = float64(0)
	Fn13873(m, k, q, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180745
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	Fn13876(m, l, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 180746
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180748
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if n == 0 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	G = Fn13875(m, n, P, Q)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[1]))
		K = *(*int32)(unsafe.Add(a, _consts[2]))
		L = base.I32_div_s(l0-K, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
		N = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return
	}
a:
	return
d:
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), c)), float64(0.05)) != 0 {
		d = float64(1.5707963267948966)
		goto c
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), c)), float64(0.05)) != 0 {
		d = float64(3.141592653589793)
		goto c
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), c)), float64(0.05)) != 0 {
		d = float64(4.71238898038469)
		goto c
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), c)), float64(0.05)) != 0 {
		goto e
	}
	o = l2
f:
	d = o
	goto c
e:
	o = float64(0)
	goto f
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
func Fn18839(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, s, b, t, f, u, g, c, v, h, w, x, y, k, l, z int32
	var d, A, B, C, i, D, E, F, n, G, o, H, p, e, I, J int32
	var K, L, N, O, q, P, Q, R int32
	var r int64
	_ = E
	j = 0
	s = m.G0
	b = s - 64
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 735169552056325
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 697549933510657
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 8
	if f == j {
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171171
	g = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171172
	v = *(*int32)(unsafe.Add(a, _consts[213]))
	h = Fn17676(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171173
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	x = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if x&1 != 0 {
		goto d
	}
	Fn19281(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171174
	k = *(*int32)(unsafe.Add(a, _consts[215]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = Fn17688(m, g, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171175
	d = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171176
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn1584(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171177
	C = *(*int32)(unsafe.Add(a, _consts[213]))
	i = Fn1572(m, d, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171179
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto b
	}
	E = Fn1572(m, i, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171180
	n = Fn1573(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171181
	o = Fn17676(m, c, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	p = h
f:
	e = p
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171182
	I = *(*int32)(unsafe.Add(a, _consts[216]))
	J = Fn1736(m, I, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171183
	L = *(*int32)(unsafe.Add(a, _consts[217]))
	N = Fn1736(m, L, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		q = 89446012
		goto h
	}
g:
	q = 89445940
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	m.G0 = b + 64
	return Q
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
e:
	p = o
	goto f
}
func Fn19454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, b, v, w, x, y, z, d, A, j, B, C, D, e, E int32
	var F, k, f, G, g, H, l, I, J, n, o, c, K, L, N, p int32
	var h, O, q, P, Q, R, S, i, T, r, U, V, W int32
	var s int64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 112175955836932
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn19379(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26119
	x = *(*int32)(unsafe.Add(a, _consts[218]))
	Fn19382(m, l0, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26120
	Fn19379(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26121
	d = Fn19367(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, _consts[219]))
	if e == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26128
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	p = e
d:
	h = Fn5061(m, p, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26130
	if h == q {
		goto b
	}
	P = Fn5022(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 26131
	i = Fn22911(m, 83355544)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26132
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	U = *(*int32)(unsafe.Add(a, _consts[220]))
	Fn19355(m, i, U, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26133
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, i)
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
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26122
	E = *(*int32)(unsafe.Add(a, _consts[221]))
	F = *(*int32)(unsafe.Add(a, _consts[222]))
	k = 0
	f = Fn5117(m, E, F, 1, 2, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26123
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn5127(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26124
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	l = Fn5133(m, f, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26125
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	J = *(*int32)(unsafe.Add(a, _consts[223]))
	n = 0
	o = -1
	c = Fn5102(m, J, n, l, n, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26126
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn5103(m, f, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[219])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 26128
	if c == N {
		goto b
	}
	p = c
	goto d
}
func Fn19532(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, d, r, s, t, u, e, v, w int32
	var x, y, f, z, A, B, C, g, D, E, F, G, h, H, I, J int32
	var K, i, L, N, O, P, j, Q, R, S, T, U int32
	_, _, _, _, _, _, _ = t, x, B, F, J, O, S
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 28541
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = Fn22911(m, 83701248)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28542
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	p = *(*int32)(unsafe.Add(a, _consts[224]))
	Fn24414(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28543
	d = Fn22911(m, 83366400)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28544
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = *(*int32)(unsafe.Add(a, _consts[225]))
	t = Fn24415(m, c, s, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28545
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83366656)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28546
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = *(*int32)(unsafe.Add(a, _consts[226]))
	x = Fn24415(m, c, w, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28547
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn22911(m, 83366912)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28548
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[227]))
	B = Fn24415(m, c, A, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28549
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn22911(m, 83367168)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28550
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	E = *(*int32)(unsafe.Add(a, _consts[228]))
	F = Fn24415(m, c, E, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28551
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn22911(m, 83367424)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28552
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	I = *(*int32)(unsafe.Add(a, _consts[229]))
	J = Fn24415(m, c, I, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28553
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn22911(m, 83367680)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	N = *(*int32)(unsafe.Add(a, _consts[230]))
	O = Fn24415(m, c, N, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28555
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn22911(m, 83367936)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	R = *(*int32)(unsafe.Add(a, _consts[231]))
	S = Fn24415(m, c, R, j)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn19564(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, u, v, d, k, w, x, y, z, A int32
	var B, C, D, f, l, E, F, G, H, I, J, h, K, L, e, N int32
	var O, g, P, Q, i, R, S, c, T, U, V, W, n, X, Y, Z int32
	var aa, j, ab, ac int32
	_, _ = x, F
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 27965
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if l0 == o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	r = *(*int32)(unsafe.Add(a, _consts[232]))
	s = Fn1952(m, l0, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27967
	u = Fn1709(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = base.B2i32(s != 0)
	if u <= d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27969
	k = Fn1702(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 120194659778560
	z = Fn1930(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	if k == 95 {
		goto g
	}
	if z == 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27970
	C = Fn1709(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= d {
		e = d
		goto c
	}
	f = d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27972
	l = Fn1702(m, l0, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 120198954745856
	H = Fn1931(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	if l == 95 {
		goto i
	}
	if H == 0 {
		e = f
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27970
	h = f + 1
	K = Fn1709(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h < K {
		f = h
		goto h
	}
	e = h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27973
	N = Fn1709(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N <= e {
		c = e
		goto d
	}
	g = e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27974
	P = Fn1702(m, l0, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 32 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27973
	i = g + 1
	R = Fn1709(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i < R {
		g = i
		goto j
	}
	c = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27975
	T = Fn1709(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T <= c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27976
	V = Fn1702(m, l0, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 61 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27977
	n = c + 1
	X = Fn1709(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= n {
		j = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27978
	Z = Fn1702(m, l0, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 61 {
		j = c
		goto e
	}
b:
	j = -1
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 48
	return j
f:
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
func Fn20000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, v, w, c, x, y, z, A, j, B, k int32
	var e, C, l, D, f, E, d, F, G, H, g, I, h, J, n, K int32
	var L, N, o, O, P, Q, R, S, T, i, U, V, W int32
	var p int64
	_, _ = L, S
	q = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 59850369269764
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l4 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	c = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l4, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13939
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if 4294967293 < uint32(A+-1777) {
		k = c
		goto c
	}
	j = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
c:
	e = Fn19924(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13940
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = Fn21101(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13941
	f = Fn22911(m, 83355544)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13942
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	d = Fn22911(m, 82569200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13943
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn1584(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13944
	H = *(*int32)(unsafe.Add(a, _consts[233]))
	g = Fn1572(m, d, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13946
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13948
	if h == n {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[234]))
	L = Fn1572(m, h, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13949
	o = Fn1573(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13950
	Fn19355(m, f, o, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13951
	Fn22925(m, f)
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
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 13952
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 15358
	i = Fn22911(m, 83387520)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 64
	return i
}
func Fn20533(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, j, k, l, u, n, v, o, w, e, x int32
	var y, z, g, c, A, p, B, C, D, E, F, G, H, I, J, f int32
	var K, L, N, O, P, Q, h, R, S, T, U, V, W, X, Y, Z int32
	var i, aa int64
	_ = q
	q = 0
	i = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 683634239471622
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	d = Fn22911(m, 83414936)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159173
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = Fn20500(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159174
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	Fn20534(m, d, j, k, u, n, l, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = base.I32_div_s(d-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159177
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == e {
		goto b
	}
	c = Fn4343(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159178
	if c == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159179
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+108))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159180
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+104))
	f = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		h = G
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if uint32(O+-6721) < 2 {
		h = f
		goto c
	}
	P = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
c:
	Fn20535(m, d, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159179
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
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
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 48
	return d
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
func Fn20541(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, j, k, l, u, n, v, o, w, e, x int32
	var y, z, g, c, A, p, B, C, D, E, F, G, H, I, J, f int32
	var K, L, N, O, P, Q, h, R, S, T, U, V, W, X, Y, Z int32
	var i, aa int64
	_ = q
	q = 0
	i = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 683685779079174
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	d = Fn22911(m, 83415960)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159185
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = Fn20500(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159186
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	Fn20534(m, d, j, k, u, n, l, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = base.I32_div_s(d-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159189
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == e {
		goto b
	}
	c = Fn4343(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159190
	if c == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159191
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+108))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159192
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+104))
	f = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159194
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		h = G
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if uint32(O+-6721) < 2 {
		h = f
		goto c
	}
	P = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
c:
	Fn20535(m, d, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159191
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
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
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 48
	return d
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
func Fn20645(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, g, o, p, q, h, r, s, t, c, u, v, w int32
	var x, y, z, A, d, e, B, C, D, i, E, F, G, f, H, I int32
	var J, K, j, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77962
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[235]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[235])) = g | 1
	Fn20644(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77963
	p = Fn25522(m, 83422768)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = Fn1569(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77964
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = Fn25510(m, 83183456)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn22907(m, s, 5)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77965
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	v = Fn15630(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77966
	e = Fn22911(m, 83202184)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77967
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	C = *(*int32)(unsafe.Add(a, _consts[236]))
	Fn15622(m, e, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77968
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn22911(m, 83202184)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77969
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	I = *(*int32)(unsafe.Add(a, _consts[237]))
	J = *(*int32)(unsafe.Add(a, _consts[238]))
	Fn15624(m, f, 1, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77970
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	P = Fn15626(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77971
	V = Fn15631(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77972
	ab = Fn15228(m, h, c)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ad
		m.G0 = b + 32
		return ab
	}
a:
	return 0
}
func Fn20739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, b, k, l, g, n, h, o, p, e, q, r, d, s, c int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var i int64
	_, _, _, _, _, _, _, _, _ = w, y, B, D, G, I, O, Q, T
	f = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 333985246871557
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l2 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77763
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	l = *(*int32)(unsafe.Add(a, _consts[239]))
	g = Fn15667(m, l2, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77764
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	h = Fn20734(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	p = *(*int32)(unsafe.Add(a, _consts[82]))
	e = Fn15668(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77766
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	r = *(*int32)(unsafe.Add(a, _consts[104]))
	d = Fn15667(m, l2, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77767
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77769
	v = *(*int32)(unsafe.Add(a, _consts[240]))
	w = Fn1723(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77770
	y = Fn1723(m, c, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77771
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[241]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77772
	D = Fn1723(m, c, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77773
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	F = *(*int32)(unsafe.Add(a, _consts[242]))
	G = Fn1723(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77774
	I = Fn1723(m, c, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77775
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	K = Fn1708(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77776
	N = *(*int32)(unsafe.Add(a, _consts[243]))
	O = Fn1723(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77777
	Q = Fn1723(m, c, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77778
	S = *(*int32)(unsafe.Add(a, _consts[244]))
	T = Fn1723(m, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77779
	V = Fn1573(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 48
	return V
c:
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
	return 0
}
func Fn21259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, e, c, y, i, z, d, A, B, C, D, j, E int32
	var k, F, l, G, n, o, H, I, p, q, r, J, f, K, L, s int32
	var N, O, P, Q, g, R, S int32
	var h, t int64
	var u float64
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 695600018358278
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if l1 == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161958
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	c = Fn21244(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	z = *(*int32)(unsafe.Add(a, _consts[245]))
	if i == z {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[246]))
	if i == A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161960
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+176))
	j = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161961
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161962
	k = Fn17976(m, c, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161963
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = Fn18016(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161964
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = Fn17999(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161966
	I = 0
	p = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if e == I {
		goto b
	}
	q = 0
	r = Fn12502(m, e, k, l, n, o, p, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = b + 28
	t = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = t
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161967
	u = float64(1)
	K = Fn13747(m, r, float64(0), float64(3), u, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
	return g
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
	Q = *(*int32)(unsafe.Add(a, _consts[247]))
	g = Q
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161968
	s = Fn21260(m, l1, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161969
	O = Fn7634(m, c, s, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = O
	goto c
}
func Fn21356(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, p, q, r, s, f, t, u, h, v int32
	var w, x, y, z, A, B, c, C, D, E, F, G, H, I, J, K int32
	var L, e, N, O, P, Q, R, S, g, i, T, U, V, W, X, Y int32
	var Z, aa, ab int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32222
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = Fn22911(m, 83448696)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[248]))
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32224
	f = Fn22911(m, 82646704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32225
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn3419(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = base.I32_div_s(d-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	y = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32226
	if l0 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32227
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+224))
	c = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32228
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32229
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+108))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32230
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+104))
	e = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32232
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		g = I
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if uint32(Q+-1) < 2 {
		g = e
		goto c
	}
	R = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
c:
	i = Fn21355(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32233
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn21348(m, d, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32229
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+108))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 32
	return d
a:
	return 0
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
}
func Fn22387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, g, p, c, q, r, d, s, t, u, h, i, v int32
	var w, x, y, j, z, A, B, e, C, D, E, F, G, H, f, I int32
	var J, K, L int32
	var k int64
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 849647610363909
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	g = *(*int32)(unsafe.Add(a, _consts[250]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[250])) = g | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197825
	c = Fn22911(m, 83473616)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn21882(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197827
	d = Fn22911(m, 83499360)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197828
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197829
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l1 == 0 {
		goto b
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197830
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u <= 2 {
		goto c
	}
	h = (l1 + 15) & -4
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197831
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	Fn22536(m, d, t, i, c, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197832
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn22537(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197833
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn21886(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197834
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y <= 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197835
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	z = Fn2052(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B != z<<1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197839
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = Fn22911(m, 83488720)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197840
	D = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	Fn22202(m, e, D, c, 3)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 48
		return e
	}
a:
	return 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 197836
	f = Fn22911(m, 83492960)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197837
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	J = *(*int32)(unsafe.Add(a, _consts[251]))
	Fn1605(m, f, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197838
	Fn22925(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn22388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, g, p, c, q, r, d, s, t, u, h, i, v int32
	var w, x, y, j, z, A, B, e, C, D, E, F, G, H, f, I int32
	var J, K, L int32
	var k int64
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 849772164415493
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	g = *(*int32)(unsafe.Add(a, _consts[250]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[250])) = g | 1
	Fn22516(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197854
	c = Fn22911(m, 83473616)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197855
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn21882(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197856
	d = Fn22911(m, 83499360)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197857
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197858
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l1 == 0 {
		goto b
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197859
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u <= 2 {
		goto c
	}
	h = (l1 + 15) & -4
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197860
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	Fn22536(m, d, t, i, c, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197861
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn22537(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197862
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn21886(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197863
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y <= 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197864
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	z = Fn2052(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B != z<<1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197868
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = Fn22911(m, 83488720)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197869
	D = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	Fn22202(m, e, D, c, 7)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 48
		return e
	}
a:
	return 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 197865
	f = Fn22911(m, 83492960)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197866
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	J = *(*int32)(unsafe.Add(a, _consts[252]))
	Fn1605(m, f, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197867
	Fn22925(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn23006(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var i, j, b, k, c, l, d, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, f, B, C, D, E, F, G, g, H, I, J int32
	var K, L int32
	var h, e, N, O, P int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93660
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == i {
		goto c
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	switch l + -115 {
	case 0:
		d = l2
		goto d
	default:
	case 4:
		goto e
	}
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93661
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l4 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93662
	h = base.I64_extend_i32_s(d)
	e = l1 + h
	Fn3697(m, l4, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93663
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn3695(m, l4, 2, o+-1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93664
	Fn3695(m, l4, 5, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93665
	Fn3695(m, l4, 11, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93666
	Fn3695(m, l4, 12, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93667
	Fn3695(m, l4, 13, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93668
	Fn3695(m, l4, 14, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93670
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn3904(m, l4, 14, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93671
	Fn23021(m, c, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93672
	Fn23022(m, c, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93674
	N = Fn3693(m, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e < N {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93675
	f = 1
	Fn3904(m, l4, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93676
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn3695(m, l4, 2, C+-1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93677
	Fn23021(m, c, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93678
	Fn23022(m, c, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	P = Fn3693(m, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return P - h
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
	d = l3 + l2
	goto d
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93680
	O = Fn3693(m, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e < O {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93681
	g = 1
	Fn3904(m, l4, g, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93682
	Fn23021(m, c, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, d, j, e, t, u, v, w, x, y, c, z, A int32
	var k, B, C, f, i, g, D, E, F, G, l, H, n, I, J, K int32
	var L, N, O, P, Q, h, R, S int32
	var o, T, U, V, p, W, X, Y int64
	_, _, _ = I, K, P
	q = 0
	o = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 402399780929540
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if l1 == q {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93692
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	j = d + -1
	e = Fn3618(m, l1, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-5971) {
		c = e
		goto h
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93694
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93695
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if c == 0 {
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if T <= U {
		h = 0
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z == A {
		goto i
	}
	f = c
	i = 0
e:
	if d < 2 {
		p = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93696
	g = Fn3618(m, l1, d+-2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if 4294967293 < uint32(G+-5971) {
		n = g
		goto k
	}
	l = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = l
k:
	V = int64(*(*int32)(unsafe.Add(a, uint32(n)+16)))
	p = V
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93699
	if i != 0 {
		goto b
	}
	W = int64(*(*int32)(unsafe.Add(a, uint32(f)+16)))
	X = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if W+Y == X+p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93700
	I = Fn3413(m, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
m:
	h = 1
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return h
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93703
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	P = Fn3413(m, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto m
	}
a:
	return 0
i:
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == C {
		h = k
		goto c
	}
	f = c
	i = k
	goto e
d:
	f = 0
	i = 1
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93694
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93701
	K = Fn3624(m, l1, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93702
	N = Fn23016(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = N
	goto c
}
func Fn23123(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, r, s, d, t, u, g, v, w, x, y, z, A, c int32
	var B, C, h, D, i, E, F, G, e, H, j, k, l, I, J, n int32
	var K, L, f, N, O, P, Q, R, o, S, T int32
	_, _ = p, Q
	p = 0
	q = m.G0
	b = q - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 671
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = *(*int32)(unsafe.Add(a, _consts[253]))
	d = Fn22908(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	g = *(*int32)(unsafe.Add(a, _consts[253]))
	if g == u {
		goto c
	}
	base.MemoryFill(m, d, int32(0), g)
c:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(83527744-w) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = base.I32_div_s(d-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 673
	A = *(*int32)(unsafe.Add(a, _consts[254]))
	c = Fn22908(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[254]))
	if h == C {
		goto d
	}
	base.MemoryFill(m, c, int32(0), h)
d:
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(83528000-D) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 674
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	e = *(*int32)(unsafe.Add(a, _consts[255]))
	*(*int32)(unsafe.Add(a, _consts[255])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 676
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	j = d
	k = H
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 679
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 2911987826688
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 28
	Fn5709(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if K == J {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 676
	f = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
		j = f
		k = n
		goto e
	}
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
f:
	*(*int32)(unsafe.Add(a, _consts[255])) = e
	O = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if O == 1 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if P != 0 {
		goto b
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[256]))
	o = R + -1
	*(*int32)(unsafe.Add(a, _consts[256])) = o
	if o != 0 {
		goto b
	}
	S = 1
	*(*uint8)(unsafe.Add(a, _consts[257])) = uint8(S)
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 64
	return
}
func Fn23577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, o, p, e, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, g, D, E, F, c, G, H, d, I, J int32
	var h, i, K, L, N, O, P, Q, R, S, T, U, V, W int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36940
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, _consts[258]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[258])) = f | 1
	Fn23481(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36941
	o = Fn25510(m, 82575928)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = Fn22907(m, o, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[259]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36942
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	s = *(*int32)(unsafe.Add(a, _consts[260]))
	Fn23485(m, s, l3, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36943
	u = *(*int32)(unsafe.Add(a, _consts[260]))
	Fn23484(m, u, l2, 1, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36944
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1 < w {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36946
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	if l3 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[259]))
	y = Fn3917(m, l3, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36948
	A = *(*int32)(unsafe.Add(a, _consts[259]))
	B = Fn4067(m, l3, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36951
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	G = Fn25510(m, 82571160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = Fn22907(m, G, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36952
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J <= 0 {
		goto g
	}
	h = 15
	i = -4
	K = *(*int32)(unsafe.Add(a, uint32((l2+h)&i)))
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = base.I32_div_s(d-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32((d+h)&i))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36953
	Q = Fn24179(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36954
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = Fn23499(m, l1, d, Q)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 32
		return S
	}
a:
	return 0
g:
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
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36950
	F = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)+4))
	c = F
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36949
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	D = Fn2054(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto c
}
func Fn23735(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int32 {
	a := m.M
	var p, q, b, r, s, t, c, u, i, v, w, d, j, x, y, z int32
	var A, e, k, B, C, D, E, f, l, F, G, H, I, g, n, J int32
	var K, L, N, h, O, o, P, Q, R, S, T int32
	_, _, _, _, _, _ = p, z, D, H, L, Q
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32856
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	Fn23733(m, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32857
	Fn23736(m, l4, l5, l6, l7)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32858
	c = Fn22911(m, 83698264)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32859
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn24362(m, c, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32860
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn23734(m, c, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32861
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = Fn2054(m, base.I32_wrap_i64(l4))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[261]))
	z = Fn4068(m, d, y, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32864
	k = Fn2054(m, base.I32_wrap_i64(l5))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32866
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[262]))
	D = Fn4068(m, e, C, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32867
	l = Fn2054(m, base.I32_wrap_i64(l6))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32869
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[263]))
	H = Fn4068(m, f, G, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32870
	n = Fn2054(m, base.I32_wrap_i64(l7))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32872
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[264]))
	L = Fn4068(m, g, K, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = 0
	o = *(*int32)(unsafe.Add(a, _consts[265]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32874
	if h == O {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[266]))
	Q = Fn4068(m, h, P, o)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 32
		return c
	}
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
func Fn23851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, G, b, H, f, I, J, d, K, L, N, n, O, o, g, P int32
	var h, i, p, q, r, Q, s, R, S, e, T, U, V, W, t, j int32
	var X, k, l, u, v, w, Y, x, Z, c, aa, ab, y, z, ac, ad int32
	var A, B, ae, C, af, ag, D, ah, E, ai, aj, ak, al, am, an int32
	F = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 37469
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	if f == F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 37470
	I = Fn25510(m, 82575928)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = Fn22907(m, I, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, _consts[268]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	n = 16
	O = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = O - n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + n
	if o < 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = (d + 15) & -4
	i = P
	p = o
e:
	q = 4
	r = i + q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	s = p + -1
	if s != 0 {
		h = h + q
		i = r
		p = s
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 37471
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	R = Fn25510(m, 82571160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = Fn22907(m, R, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[269]))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, _consts[270]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = m.G0
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = W - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	if t < 1 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = (e + 15) & -4
	l = X
	u = t
g:
	v = 4
	w = l + v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	x = u + -1
	if x != 0 {
		k = k + v
		l = w
		u = x
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 37472
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Z = *(*int32)(unsafe.Add(a, _consts[271]))
	c = Fn23744(m, Z, d, e, l2, 1, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 37473
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 37474
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab <= 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 37475
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	z = Fn23737(m, f, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 37476
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 37477
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= 0 {
		goto c
	}
	A = (c + 15) & -4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 37478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ae = *(*int32)(unsafe.Add(a, _consts[272]))
	C = Fn23743(m, B, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 37479
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag <= 1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 37480
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	ah = *(*int32)(unsafe.Add(a, _consts[273]))
	E = Fn23743(m, D, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 37481
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	aj = Fn23748(m, b, z, C, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = b + 64
	return aj
c:
	Fn22930(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
a:
	return 0
}
func Fn24186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, g, w, x, y, h, d, z, A, B, i int32
	var C, j, c, D, E, e, k, F, G, l, H, I, n, J, o, K int32
	var f, L, N, p, O, P, Q, R, S, T, U int32
	var q, V int64
	_, _, _ = r, O, Q
	r = 0
	q = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 170338402959364
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = int32(*(*uint8)(unsafe.Add(a, _consts[274])))
	if u&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39661
	g = 1
	w = *(*int32)(unsafe.Add(a, _consts[275]))
	Fn24093(m, l2, g, g, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39662
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39663
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y <= 0 {
		goto c
	}
	h = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39665
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if 4294967293 < uint32(B+-2533) {
		j = d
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
	c = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39666
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39667
	if l1 == 0 {
		goto b
	}
	V = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39668
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn23673(m, l1, V)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E < 1 {
		goto f
	}
	e = 0
g:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39672
	k = Fn3618(m, c, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39673
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G <= 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39674
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	H = Fn24187(m, k, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
	n = e + 1
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n < J {
		e = n
		goto g
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39669
	o = *(*int32)(unsafe.Add(a, _consts[276]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	K = *(*int32)(unsafe.Add(a, _consts[277]))
	f = Fn24163(m, o, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39671
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	Fn22925(m, f)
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
	Fn22930(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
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
h:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39675
	O = Fn3624(m, c, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	S = *(*int32)(unsafe.Add(a, _consts[265]))
	m.G0 = b + 32
	return S
}
func Fn24459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, x, b, y, p, z, q, A, h, d, i, B, j, C, r, D int32
	var E, s, t, c, e, F, G, f, H, u, I, v, J, K, L, N int32
	var w, k, O, P, l, n, Q, R, S, T, U, V, W, X, g, Y int32
	var Z int32
	o = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30947
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if l0 == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30948
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	p = Fn1709(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30949
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30951
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	q = Fn1709(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if p < q {
		goto f
	}
	h = q
g:
	if h < 1 {
		goto d
	}
	d = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30952
	i = Fn1702(m, l0, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30953
	j = Fn1702(m, l1, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != j {
		goto i
	}
	r = d + 1
	if h == r {
		goto d
	}
	d = r
	goto h
c:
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
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30964
	U = Fn1709(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30965
	W = Fn1709(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = U - W
	goto b
f:
	h = p
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30954
	if i&63488 == 55296 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30955
	if j&63488 != 55296 {
		g = i - j
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30956
	D = Fn1709(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 1 <= D {
		goto k
	}
	s = 0
	l = s
	n = s
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30962
	Q = Fn1709(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30963
	S = Fn1709(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = l + Q - (n + S)
	goto b
k:
	t = 0
	c = t
	e = t
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30957
	F = Fn1709(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= c {
		l = c
		n = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30958
	f = Fn24221(m, l0, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30959
	u = Fn24221(m, l1, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f == u {
		goto m
	}
	if f < u {
		goto n
	}
	v = 1
o:
	g = v
	goto b
p:
	l = w
	n = k
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30960
	J = Fn24222(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30961
	L = Fn24222(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30956
	w = L + c
	k = J + e
	O = Fn1709(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k < O {
		c = w
		e = k
		goto l
	}
	goto p
n:
	v = -1
	goto o
}
func Fn24568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, k, s, t, g, l, d, u, v, w, x, y, z int32
	var c, h, n, e, A, B, f, i, C, D, E, j, F, G, H, I int32
	var o, J, K, L, N int32
	_ = p
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 40062
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	k = 1
	s = *(*int32)(unsafe.Add(a, _consts[278]))
	Fn24093(m, l2, k, k, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40063
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40064
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g <= 0 {
		goto c
	}
	l = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40065
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto e
	}
	c = 0
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40066
	if h <= 1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40067
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	e = Fn24545(m, l1, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 40068
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	B = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 35013
	if i == B {
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40070
	if e == C {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	E = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 35013
	if j == E {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40072
	if l1 != 0 {
		goto f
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
f:
	H = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40073
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn23673(m, l1, base.I64_extend_i32_s(H+D))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40074
	o = Fn24444(m, 11, c, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40075
	K = Fn23828(m, l1, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
	return K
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
e:
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-2657) {
		c = d
		h = g
		goto d
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = x
	h = z
	goto d
}
func Fn24692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, b, h, A, B, C, D, n, E, c, F, G, d, H, i int32
	var I, J, o, e, K, L, p, N, O, P, Q, R, q, S, j, T int32
	var U, V, W, X, Y, Z int32
	var aa, ab, g, f, r, k, s, t, u, v, w, l, ac, ad, ae, af int64
	var ag, ah, x int64
	_, _ = y, I
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34950
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = *(*int32)(unsafe.Add(a, _consts[279]))
	Fn24665(m, B, l2, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34951
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34952
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D <= 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34953
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	E = *(*int32)(unsafe.Add(a, _consts[279]))
	c = Fn24668(m, E, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34954
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34955
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= 0 {
		goto b
	}
	d = (c + 19) & -8
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34956
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H <= 1 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34958
	g = 12
	f = ab + aa*g + -1
	r = base.I64_div_s(f, g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34959
	k = 12
	s = 0
	t = base.I64_rem_s(f, k)
	if t != s {
		goto d
	}
	u = s
e:
	i = base.I32_wrap_i64((k^f)>>63&u+t) + 1
	I = 0
	J = m.G0
	o = 16
	e = J - o
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 140243567116288
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	v = r - base.I64_extend_i32_u(base.B2i32(g^f < 0)&base.B2i32(r*g != f)) - base.I64_extend_i32_u(base.B2i32(i < 3))
	w = Fn2103(m, v, 400)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = e + o
	if 2 < i {
		goto f
	}
	p = 9
g:
	N = base.I32_div_s((p+i)*153+2, int32(5))
	l = w*-400 + v
	ac = base.I64_div_s(l, int64(4))
	ad = base.I64_div_s(l, int64(-100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34960
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34961
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= 3 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34962
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= 4 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34963
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R <= 5 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(d)+32))
	ah = *(*int64)(unsafe.Add(a, uint32(d)+40))
	x = (base.I64_extend_i32_s(N+0)+w*146097+ac+l*365+ad+-719468+ae)*86400 + af*3600 + ag*60 + ah
	if uint64(x+62135510400) <= 315537897599 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34965
	q = *(*int32)(unsafe.Add(a, _consts[280]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	S = *(*int32)(unsafe.Add(a, _consts[281]))
	j = Fn24163(m, q, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34967
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j != 0 {
		goto i
	}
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
a:
	return 0
i:
	Fn22925(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34964
	W = Fn1980(m, base.F64_convert_i64_s(x+-86400))
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return W
b:
	Fn22930(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = k
	goto e
f:
	p = -3
	goto g
}
func Fn25343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, c, u, g, ai, h, f, aj, d, v, w, x, y, z, A, l int32
	var n, o, p, ak, al, B, am, an, C, ao, D, E, F, G, H, I int32
	var J, K, L, q, r, N, O, P, i, j, Q, b, R, S, k, T int32
	var U, V, W, X, e, Y, Z, aa, ap, ab, ac, ad, s, aq, ae, t int32
	var af, ar, as, ag int32
	ah = m.G0
	c = ah - 272
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = 2
	f = ai << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = aj << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v << (uint(h) % 32)
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = w << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	y = 8
	z = x >> (uint(y) % 32)
	A = d >> (uint(y) % 32)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= A {
		goto c
	}
	o = g >> 8
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p <= A {
		goto a
	}
	if p <= z {
		goto a
	}
	if p <= o {
		goto a
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ak == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if al < d {
		goto f
	}
	B = 0
g:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if f < an {
		goto h
	}
	C = 0
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if d < ao {
		goto j
	}
	D = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = B | base.B2i32(am < f) | C | D
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f
l:
	m.G0 = c + 272
	return
a:
	E = 3
	F = f - v<<(uint(E)%32) + u
	G = 31
	H = F >> (uint(G) % 32)
	I = F ^ H - H
	J = d - w<<(uint(E)%32) + g
	K = J >> (uint(G) % 32)
	L = J ^ K - K
	if L < I {
		goto m
	}
	q = L
n:
	if q < 65 {
		P = 1
		goto o
	}
	r = q
	N = 1
p:
	O = N << 1
	if 259 < uint32(r) {
		r = int32(uint32(r) >> 2)
		N = O
		goto p
	}
	P = O
o:
	i = c
	j = P
q:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if j&1 != 0 {
		t = i
		af = Q
		goto r
	}
	b = i
	R = 1
	S = Q
s:
	k = b + 16
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = T
	U = b + 20
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = V
	W = b + 8
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	e = 2
	Y = base.I32_div_s(S+X, e)
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	Z = base.I32_div_s(X+T, e)
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Z
	aa = b + 12
	ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = base.I32_div_s(ap+ab, e)
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac
	ad = base.I32_div_s(ab+V, e)
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ad
	s = base.I32_div_s(Y+Z, e)
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	aq = base.I32_div_s(ac+ad, e)
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	ae = R << 1
	if ae&j == 0 {
		b = k
		R = ae
		S = s
		goto s
	}
	t = k
	af = s
r:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn25342(m, l0, af, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto t
	}
	ag = j + -1
	if ag != 0 {
		i = t + -16
		j = ag
		goto q
	}
	goto l
c:
	n = g >> 8
	if z < l {
		o = n
		goto b
	}
	if l <= n {
		goto d
	}
	o = n
	goto b
f:
	B = 2
	goto g
h:
	C = 4
	goto i
j:
	D = 8
	goto k
m:
	q = I
	goto n
t:
	return
}
func Fn25623(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, aK, H, r, aL, h, aM, I, J, K, L, s, N, O, aN, P int32
	var Q, b, aO, R, aP, i, S, c, aQ, T, U, t, V, aR, W, X int32
	var u, v, Y, aS, aT, Z, aa, ab, aU, ac, ad, aV, d, aW, ae, aX int32
	var aY, j, af, ag, ah, ai, w, aZ, k, a0, aj, x, a1, y, z, ak int32
	var l, al, a2, am, a3, a4, an, a5, a6, a7, a8, A, a9, ba, n, ao int32
	var ap, o, B, C, e, D, aq, bb, ar, as, at, au, av, f, aw, ax int32
	var ay, bc, bd, be, bf, az, aA, aB, bg, E, bh, bi, p, aC, aD, q int32
	var F, G, g, bj, aE, bk int32
	var aF, aG, aH, aI int64
	_, _, _, _ = aK, aW, a6, bc
	aJ = *(*int32)(unsafe.Add(a, _consts[282]))
	if aJ != 0 {
		goto i
	}
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[283])) = 152
	*(*int32)(unsafe.Add(a, _consts[284])) = 256
	aF = base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(1024))
	if base.I32_wrap_i64(int64(uint64(aF)>>32)) != 0 {
		goto j
	}
	H = base.I32_wrap_i64(aF)
	r = Fn83(m, H)
	a = m.M
	if r != 0 {
		goto k
	}
	I = 0
l:
	J = I
m:
	*(*int32)(unsafe.Add(a, _consts[282])) = J
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if 1 <= L {
		goto n
	}
	b = 0
o:
	aO = 0
	R = *(*int32)(unsafe.Add(a, _consts[282]))
	aP = *(*int32)(unsafe.Add(a, _consts[284]))
	i = base.I32_rem_u_s(b, aP)
	S = *(*int32)(unsafe.Add(a, uint32(R+i<<2)))
	if S == aO {
		d = R
		goto b
	}
	c = S
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aQ != b {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T == l0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	t = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if t != aR {
		goto d
	}
	if t < 1 {
		goto a
	}
	W = 13
	X = -2
	u = (U + W) & X
	v = (V + W) & X
	Y = t
q:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if aS != aT {
		goto d
	}
	Z = 2
	aa = Y + -1
	if aa == 0 {
		goto a
	}
	u = u + Z
	v = v + Z
	Y = aa
	goto q
k:
	h = 0
r:
	if H == h {
		I = r
		goto l
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(r+h))) = uint8(aM)
	h = h + 1
	goto r
j:
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[285])) = 48
	J = aL
	goto m
n:
	s = (K + 13) & -2
	N = L
	O = 0
s:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	P = O*31 + aN
	Q = N + -1
	if Q != 0 {
		s = s + 2
		N = Q
		O = P
		goto s
	}
	b = P
	goto o
e:
	bg = 0
	E = *(*int32)(unsafe.Add(a, _consts[286]))
	if E == bg {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, _consts[286])) = bh
	g = E
u:
	bj = *(*int32)(unsafe.Add(a, _consts[282]))
	aE = bj + aB<<2
	bk = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	*(*int32)(unsafe.Add(a, uint32(aE))) = g
	return l0
b:
	aW = 0
	ae = *(*int32)(unsafe.Add(a, _consts[287]))
	aX = *(*int32)(unsafe.Add(a, _consts[283]))
	if ae < aX {
		az = i
		aA = ae
		goto v
	}
	aY = 0
	j = *(*int32)(unsafe.Add(a, _consts[284]))
	af = 1
	ag = j << (uint(af) % 32)
	*(*int32)(unsafe.Add(a, _consts[284])) = ag
	*(*int32)(unsafe.Add(a, _consts[283])) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(ag), float32(0.6))) + -1
	*(*int32)(unsafe.Add(a, _consts[286])) = aY
	ah = *(*int32)(unsafe.Add(a, _consts[288]))
	aG = base.I64_extend_i32_u(af) * base.I64_extend_i32_u(j<<3)
	if base.I32_wrap_i64(int64(uint64(aG)>>32)) != 0 {
		goto w
	}
	ai = base.I32_wrap_i64(aG)
	w = Fn83(m, ai)
	a = m.M
	if w != 0 {
		goto x
	}
	aj = 0
y:
	x = aj
z:
	*(*int32)(unsafe.Add(a, _consts[282])) = x
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[288])) = a1
	if j < 1 {
		goto A
	}
	y = x
	z = 0
B:
	ak = *(*int32)(unsafe.Add(a, uint32(d+z<<2)))
	if ak == 0 {
		as = y
		goto C
	}
	l = ak
	al = y
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a3 = *(*int32)(unsafe.Add(a, _consts[284]))
	a4 = base.I32_rem_u_s(am, a3)
	an = a4 << 2
	a5 = *(*int32)(unsafe.Add(a, uint32(al+an)))
	if a5 != 0 {
		goto E
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[287]))
	*(*int32)(unsafe.Add(a, _consts[287])) = a7 + 1
E:
	a8 = 0
	A = *(*int32)(unsafe.Add(a, _consts[286]))
	if A == a8 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, _consts[286])) = a9
	e = A
G:
	D = *(*int32)(unsafe.Add(a, _consts[282]))
	aq = D + an
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	*(*int32)(unsafe.Add(a, uint32(aq))) = e
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ar != 0 {
		l = ar
		al = D
		goto D
	}
	as = D
C:
	at = z + 1
	if at != j {
		y = as
		z = at
		goto B
	}
A:
	if d == 0 {
		goto H
	}
	aH = *(*int64)(unsafe.Add(a, uint32(d+-8)))
	au = base.I32_wrap_i64(aH)
	av = int32(1) << (uint(au) % 32)
	Fn86(m, d-av, int32(int64(av)+int64(base.I32_wrap_i64(int64(uint64(aH)>>5)))), au)
	a = m.M
H:
	if ah == 0 {
		goto I
	}
	f = ah
J:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	if f == 0 {
		goto K
	}
	aI = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	ax = base.I32_wrap_i64(aI)
	ay = int32(1) << (uint(ax) % 32)
	Fn86(m, f-ay, int32(int64(ay)+int64(base.I32_wrap_i64(int64(uint64(aI)>>5)))), ax)
	a = m.M
K:
	if aw != 0 {
		f = aw
		goto J
	}
I:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[284]))
	be = base.I32_rem_u_s(b, bd)
	bf = *(*int32)(unsafe.Add(a, _consts[287]))
	az = be
	aA = bf
v:
	*(*int32)(unsafe.Add(a, _consts[287])) = aA + 1
	aB = az
	goto e
L:
	ad = *(*int32)(unsafe.Add(a, _consts[282]))
	aV = *(*int32)(unsafe.Add(a, uint32(ad+i<<2)))
	if aV != 0 {
		aB = i
		goto e
	}
	d = ad
	goto b
c:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 0 {
		c = ac
		goto p
	}
	goto L
f:
	if ab == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	return aU
a:
	ab = 1
	goto f
d:
	ab = 0
	goto f
x:
	k = 0
M:
	if ai == k {
		aj = w
		goto y
	}
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(w+k))) = uint8(a0)
	k = k + 1
	goto M
w:
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[285])) = 48
	x = aZ
	goto z
F:
	ba = 0
	n = *(*int32)(unsafe.Add(a, _consts[288]))
	if n == ba {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	if ao == 512 {
		goto g
	}
	B = n
	C = ao
N:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[290]))) = C + 1
	e = B + C*12
	goto G
g:
	ap = 0
	o = Fn83(m, 6152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290]))) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[289]))) = n
	*(*int32)(unsafe.Add(a, _consts[288])) = o
	B = o
	C = ap
	goto N
t:
	bi = 0
	p = *(*int32)(unsafe.Add(a, _consts[288]))
	if p == bi {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[290])))
	if aC == 512 {
		goto h
	}
	F = p
	G = aC
O:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[290]))) = G + 1
	g = F + G*12
	goto u
h:
	aD = 0
	q = Fn83(m, 6152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290]))) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289]))) = p
	*(*int32)(unsafe.Add(a, _consts[288])) = q
	F = q
	G = aD
	goto O
}
