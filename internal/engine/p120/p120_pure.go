package p120

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p119"
	"math"
	"unsafe"
)

func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, j, f, w, k, l, x, g, y, n, o int32
	var z, p, A, h, B, C, D, c, E, F, G, d, H, I, J, K int32
	var e, L, N, O, P, i, Q, R, S, q, T, U, V, W int32
	_, _, _ = I, N, R
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l1 < r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if l2 < l1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u-v < l2 {
		goto b
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+20)))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55975
	f = Fn22911(m, 82504864)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55976
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn242(m, f, k, l-l2, l-l1, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = f
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 32
	return p
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55979
	h = Fn22911(m, 82571680)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55981
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55982
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55983
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn1572(m, c, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55984
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55985
	I = Fn1626(m, d, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55986
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	e = Fn1572(m, d, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55987
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55988
	N = Fn1626(m, e, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55989
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	i = Fn1572(m, e, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55991
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto c
	}
	R = Fn1626(m, i, C-D)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55992
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn1573(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55993
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	Fn1605(m, h, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55994
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55977
	g = Fn22911(m, 82504864)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55978
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn242(m, g, n, o+l1, o+l2, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		p = g
		goto e
	}
a:
	return 0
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
}
func Fn764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, b, y, z, p, A, B, C, D, E, e, F, q, f, g int32
	var c, G, H, I, J, r, K, h, L, s, i, j, d, N, O, P int32
	var Q, t, R, k, S, T, u, U, V, l, W, n, X, Y, v, Z int32
	var aa, o, ab, ac, ad int32
	_ = w
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146196
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	A = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if A&p != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146198
	C = Fn24810(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn24926(m, l0, C-l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146199
	e = Fn24937(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = e
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146202
	g = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	c = Fn24729(m, g, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146203
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-5335) < 2 {
		n = c
		goto c
	}
	r = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r != 0 {
		n = r
		goto c
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146207
	h = Fn24936(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146208
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	s = h
	i = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146210
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	d = Fn24729(m, j, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146211
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if uint32(Q+-5335) < 2 {
		k = d
		goto i
	}
	t = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	k = t
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146212
	S = Fn24918(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if k == S {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146213
	u = Fn536(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146214
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Fn764(m, u, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 146207
	l = Fn24936(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146208
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l != 0 {
		s = l
		i = i + 1
		goto h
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
	return
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146204
	X = Fn24918(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if n == X {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146205
	v = Fn537(m, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	Fn764(m, v, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146199
	o = Fn24937(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 146200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o != 0 {
		q = o
		f = f + 1
		goto f
	}
	goto b
	goto b
}
func Fn768(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, t, u, v, f, g, d, w, h, e, x, y, z, A int32
	var B, C, c, D, E, i, F, k, G, l, H, I, J, n, K, L int32
	var N, o, p, O, P, q, Q, R, j, S, T, U, V int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146278
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146279
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146280
	f = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	g = f
	d = 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w <= d {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146282
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto c
	}
	e = Fn24729(m, h, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146283
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e != 0 {
		goto h
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146284
	D = Fn24944(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146285
	i = Fn757(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146286
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	k = Fn24809(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146287
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	l = Fn536(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146288
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	I = Fn24896(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146289
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = Fn537(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	L = Fn24896(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = int32(uint32(k) >> 1)
	if I < L {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146291
	p = Fn537(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146292
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	Fn764(m, p, 0-o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146280
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j != 0 {
		g = j
		d = d + 1
		goto f
	}
c:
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146295
	T = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	Fn767(m, l0, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return
h:
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-5335) < 2 {
		c = e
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
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146293
	q = Fn536(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146294
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn764(m, q, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn881(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, g, h, d, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, c, au, av, aw int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, l, p, s, v, y, B, E, H, K, O, R, U, X, aa, ad
	_, _, _, _, _ = ag, aj, am, ap, as
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 143763
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if i&d != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143764
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = Fn24794(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143765
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = Fn24794(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143766
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn24794(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143767
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = Fn24794(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143768
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = Fn24794(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143769
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = Fn24794(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143770
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = Fn24794(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143771
	G = *(*int32)(unsafe.Add(a, _consts[13]))
	H = Fn24794(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143772
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	K = Fn24794(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143773
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	O = Fn24794(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143774
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	R = Fn24794(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143775
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	U = Fn24794(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143776
	W = *(*int32)(unsafe.Add(a, _consts[18]))
	X = Fn24794(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143777
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	aa = Fn24794(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143778
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
	ad = Fn24794(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143779
	af = *(*int32)(unsafe.Add(a, _consts[21]))
	ag = Fn24794(m, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143780
	ai = *(*int32)(unsafe.Add(a, _consts[22]))
	aj = Fn24794(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143781
	al = *(*int32)(unsafe.Add(a, _consts[23]))
	am = Fn24794(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143782
	ao = *(*int32)(unsafe.Add(a, _consts[24]))
	ap = Fn24794(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143783
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	as = Fn24794(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143784
	c = Fn22911(m, 82591976)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143785
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143786
	Fn22925(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn1101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, b, x, y, z, o, A, B, C, c, i, D, p, d, e int32
	var E, F, G, H, q, I, r, J, j, K, f, L, N, O, P, s int32
	var Q, t, k, g, R, S, T, U, V, W, h, l, X, Y, Z, n int32
	var aa, ab, u, ac, ad, ae int32
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138507
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if y&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138508
	o = Fn24853(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138509
	B = Fn24849(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < o {
		goto c
	}
	c = o
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138510
	i = Fn24864(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138512
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	p = i
	d = 0
g:
	e = Fn24721(m, p, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138514
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if H&-2 == 5442 {
		r = e
		goto h
	}
	q = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	r = q
h:
	J = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if J <= d {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138515
	j = Fn24864(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138517
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn24721(m, j, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138519
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if P&-2 == 5442 {
		t = f
		goto j
	}
	s = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	t = s
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138521
	k = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	g = Fn24729(m, k, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138522
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g != 0 {
		goto k
	}
	h = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138523
	l = Fn24882(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138524
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Y = Fn24913(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138525
	if l == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_s(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138510
	n = Fn24864(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138512
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n != 0 {
		p = n
		d = d + 1
		goto g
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
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138509
	u = c + 1
	ac = Fn24849(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if u <= ac {
		c = u
		goto f
	}
	goto c
k:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if uint32(U+-5333) < 2 {
		h = g
		goto d
	}
	V = Fn25607(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
	goto d
}
func Fn1272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, q, r, c, d, s, t, u, v, w, x, y int32
	var z, A, B, C, e, f, D, E, F, G, H, g, I, J, K, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, Y, i, j, k int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _, _ = y, B, P, S, aa, ad
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153137
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if p&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153138
	if l0 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if l1 <= r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153139
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn1283(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[26]))
	v = *(*int32)(unsafe.Add(a, _consts[27]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = d
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	y = Fn24794(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153141
	A = *(*int32)(unsafe.Add(a, _consts[29]))
	B = Fn24794(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153142
	e = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn1283(m, e, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	G = *(*int32)(unsafe.Add(a, _consts[27]))
	H = base.I32_div_s(l0-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = f
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = 89374408
	j = 153144
	k = 153143
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = Fn24794(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	ad = Fn24794(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = l1
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	m.G0 = b + 32
	return
a:
	return
d:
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153145
	g = Fn1284(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[26]))
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	N = base.I32_div_s(l0-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = g
	if g != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153146
	O = *(*int32)(unsafe.Add(a, _consts[30]))
	P = Fn24794(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153147
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	S = Fn24794(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153148
	h = Fn1284(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	X = *(*int32)(unsafe.Add(a, _consts[27]))
	Y = base.I32_div_s(l0-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = h
	if h != 0 {
		goto b
	}
	i = 89374416
	j = 153150
	k = 153149
	goto h
}
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, b, B, C, D, i, c, d, r, j, e, E, F, G, H int32
	var s, I, t, f, J, k, l, u, n, g, K, L, N, O, v, P int32
	var w, h, Q, o, p, x, R, S, q, y, T, U, V, W int32
	_ = z
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 153118
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	C = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if C&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
d:
	i = 0
	c = i
	d = i
	r = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153119
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153121
	j = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto a
	}
	e = Fn24721(m, j, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153123
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if H&-2 == 5438 {
		t = e
		goto f
	}
	s = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	t = s
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153124
	f = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153125
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J <= d {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153126
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153129
	if n == 0 {
		goto a
	}
	g = Fn24721(m, n, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153131
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if O&-2 == 5438 {
		w = g
		goto g
	}
	v = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if v == 0 {
		goto a
	}
	w = v
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153132
	h = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153133
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Q <= d {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32((h+15)&-4+c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153134
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153135
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153136
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	R = Fn1274(m, u, x, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	q = r + base.B2i32(R != 2)
	y = c + 4
	if y != 12 {
		c = y
		d = d + 1
		r = q
		goto e
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return base.B2i32(q == 3) | base.B2i32(q == T)
b:
	return 0
c:
	Fn22930(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn1687(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, c, s, t, u, v, w, d, x, y int32
	var z, e, A, f, B, C, D, E, F, G, g, H, I, J, K, L int32
	var N, h, i, O, P, Q, R, S, j, T, U, V, W, X, Y, Z int32
	var k int64
	_, _, _, _ = l, t, C, P
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2542620639236
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+108))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 593
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 2074469203968
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn25522(m, v+w<<3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 595
	if d == y {
		goto b
	}
	e = Fn1569(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 596
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 597
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, f, 16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 598
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	g = Fn1572(m, f, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	I = Fn1572(m, g, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 601
	K = Fn1573(m, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 602
	i = Fn22911(m, 82569200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 603
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, i, 16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 604
	j = Fn1572(m, i, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	U = Fn1572(m, j, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 607
	W = Fn1573(m, U)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = Y
		m.G0 = b + 48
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
c:
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	h = N
	goto d
}
func Fn1714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, o, x, y, z, p, A, B, i, C, D, e, c int32
	var E, j, F, G, d, H, I, k, q, g, l, r, s, J, K, L int32
	var h, t, N, O, P, n, f, Q, R, S int32
	_ = u
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if l0 != l1 {
		goto f
	}
	f = 1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 48
	return f
a:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22930(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = 0
	if l1 == o {
		f = o
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = y + z<<3
	A = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if uint32(A+-3) < 4294967294 {
		f = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 297
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if uint32(B+-3) < 4294967294 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = l1
	c = b + 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 299
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	E = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 62
	if j == E {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 300
	G = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == G {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != H {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	I = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 62
	if k == I {
		goto a
	}
	q = k
	g = 0
	l = -1
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	r = 1
	s = l + r
	J = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if J <= s {
		f = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 303
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K <= s {
		goto d
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32((d+13)&-2+g))))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 304
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 305
	t = l + 1
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if N <= t {
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32((h+13)&-2+g))))
	if L&65535 != O {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	P = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 62
	if n == P {
		goto a
	}
	q = n
	g = g + 2
	l = t
	goto i
g:
	i = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 298
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	e = i
	c = D
	goto h
c:
	return 0
e:
	f = 0
	goto b
}
func Fn1951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, d, z, A, e, B, c, C, l, D int32
	var f, E, n, F, g, G, H, I, J, K, h, L, o, N, O, P int32
	var p, i, j, Q, k, R, q, S, r, s, T, U, V, W int32
	_ = H
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 550
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 551
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	x = Fn1952(m, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 552
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto b
	}
	d = l0
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 553
	e = Fn1946(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 552
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		d = e
		goto e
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
	T = Fn1954(m, r, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return T
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 570
	k = Fn1949(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 571
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	q = Fn1703(m, l1, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 573
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if k == 0 {
		goto b
	}
	r = k
	s = q
	goto c
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 554
	c = Fn1569(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 556
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 557
	l = Fn1729(m, c, 46)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l < 0 {
		p = c
		i = l1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 558
	f = Fn1706(m, c, 0, l+1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 560
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	n = Fn1953(m, f, 46, 47)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 561
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	g = Fn22911(m, 82569200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 562
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, g, 16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 563
	h = Fn1572(m, g, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 565
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	o = Fn1572(m, h, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 566
	O = Fn1573(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = o
	i = O
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 567
	j = Fn1949(m, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 569
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	r = j
	s = i
	goto c
}
func Fn2388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, F, b, G, p, e, f, q, r, H, I, g, s, h, i, t int32
	var J, u, v, j, K, k, w, l, c, n, x, y, L, z, N, O int32
	var A, d, o, P, Q, R, B, C, S, D, T, U, V int32
	E = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	p = 1
	if l3 < p {
		h = E
		i = p
		goto d
	}
	e = (l2 + 15) & -4
	f = 0
	q = 1
e:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40304
	if l2 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40305
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H <= f {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I != 0 {
		goto f
	}
	g = q
g:
	s = f + 1
	if l3 != s {
		e = e + 4
		f = s
		q = g
		goto e
	}
	h = l3
	i = g
d:
	if l4 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40306
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if l2 == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40307
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J <= h {
		goto a
	}
	u = 0
	v = u - l4
	j = (l2 + 15) & -4
	K = *(*int32)(unsafe.Add(a, uint32(j+h<<2)))
	k = l1 + -1
	if k < 1 {
		d = u
		goto i
	}
	w = 31
	l = (l0 + 15) & -4
	c = 0
	n = j + l3<<2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l3 < 0 {
		goto a
	}
	x = l3 + c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y <= x {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40309
	if uint32(y) <= uint32(x+1) {
		goto a
	}
	z = n + 4
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40310
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40311
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(int64(N<<(uint(v&w)%32)) | int64(int32(uint32(L)>>(uint(l4&w)%32))))
	A = c + 1
	if k != A {
		l = l + 4
		c = A
		n = z
		goto j
	}
	d = k
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	o = d + l3
	if o < 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P <= o {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j+o<<2)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40313
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40314
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R <= d {
		goto a
	}
	if K<<(uint(v)%32) != 0 {
		goto k
	}
	B = i
l:
	*(*int32)(unsafe.Add(a, uint32((l0+15)&-4+d<<2))) = int32(uint32(Q) >> (uint(l4) % 32))
	D = B
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return D
a:
	Fn22930(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 0
	goto g
h:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40315
	Fn1608(m, l2, l3, l0, C, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	D = i
	goto m
k:
	B = 0
	goto l
c:
	return 0
}
func Fn3055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, z, A, k, B, C, c, e, D, E int32
	var f, F, l, G, d, H, I, J, g, K, L, N, n, o, O, P int32
	var Q, p, h, R, q, i, S, T, j, U, V, W int32
	var r, s int64
	_ = L
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if l1 == t {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 426 {
		goto f
	}
e:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50836
	z = Fn2893(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = z
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return j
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
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50837
	k = *(*int32)(unsafe.Add(a, _consts[34]))
	if k&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = k | 1
	Fn3056(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 50839
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == C {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50840
	if e < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= e {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+e<<2)))
	switch E + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50853
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == q {
		goto b
	}
	S = Fn2946(m, i, l1)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		j = S
		goto c
	}
a:
	return 0
i:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50851
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == p {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = R
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50841
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 82620576)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50842
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	l = Fn1583(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50843
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	d = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50844
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50845
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	g = Fn1572(m, d, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	L = Fn1572(m, g, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50848
	o = Fn1573(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50849
	Fn1605(m, f, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 50850
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3223(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, p, q, d, e, f, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, g, h, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = p, s, v, y, C, F, I, K, O, R, U, X, aa
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53680
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53681
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1571(m, c, 30)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53682
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	p = Fn1723(m, c, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	switch d + -87 {
	case 0:
		goto e
	case 1:
		goto b
	case 2:
		goto f
	default:
	}
	switch d + -99 {
	case 0, 2:
		goto g
	case 1:
		goto b
	default:
	}
	if d != 119 {
		goto b
	}
	e = 89349132
	f = 53683
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = Fn1723(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53686
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53687
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = Fn1626(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53696
	Z = *(*int32)(unsafe.Add(a, _consts[39]))
	aa = Fn1723(m, c, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53697
	ac = Fn1573(m, c)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		m.G0 = b + 32
		return ac
	}
a:
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch A + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53688
	B = *(*int32)(unsafe.Add(a, _consts[40]))
	C = Fn1723(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53689
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = Fn1626(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53690
	H = *(*int32)(unsafe.Add(a, _consts[38]))
	I = Fn1723(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53691
	K = Fn1626(m, c, 19)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53692
	N = *(*int32)(unsafe.Add(a, _consts[38]))
	O = Fn1723(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53693
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q < 4 {
		goto j
	}
	g = 89435908
k:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	R = Fn1572(m, c, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
g:
	e = 89348744
	f = 53685
	goto d
e:
	e = 89349136
	f = 53684
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53695
	W = *(*int32)(unsafe.Add(a, _consts[41]))
	X = Fn1723(m, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53694
	T = *(*int32)(unsafe.Add(a, _consts[42]))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
j:
	g = 89436004
	goto k
}
func Fn3416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, j, u, v, w, e, x, f, g, k, l, h, y int32
	var n, z, A, B, c, C, D, E, d, F, G, H, I, J, K, o int32
	var i, L, N, O, p, P, q, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	j = 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<(uint(j)%32))+116))
	e = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3430
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f < e {
		goto e
	}
	if f <= e {
		c = l1
		goto c
	}
	g = (l1+15)&-4 + e<<2
	k = f - e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3431
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if base.B2i32(-1 < e) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto f
	}
	c = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3436
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+224))
	d = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3437
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3438
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+108))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto g
	}
	o = -1
	i = (c + 15) & -4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3439
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+104))
	p = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3440
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3441
	q = o + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= q {
		goto d
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[26]))
	T = *(*int32)(unsafe.Add(a, _consts[27]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3438
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+108))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		o = q
		i = i + 4
		goto h
	}
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 32
	return c
a:
	return 0
d:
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3432
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = Fn1944(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3434
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	n = Fn1946(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3435
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	A = Fn2294(m, n, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
	goto c
}
func Fn3633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, b, B, e, c, C, f, D, E, d, F, o, p, i, j int32
	var g, G, q, H, I, J, K, L, r, s, N, t, u, k, l, h int32
	var O, v, P, Q, R, S, T, w, x, U, V, W, n, X, Y, Z int32
	var aa, ab int32
	var y int64
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e < z {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3340
	C = *(*int32)(unsafe.Add(a, _consts[43]))
	if l1 != 0 {
		goto e
	}
	f = C
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	D = Fn25510(m, 82571160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = Fn22907(m, D, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	o = 15
	p = -4
	i = (d + o) & p
	j = (c + o) & p
	g = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3341
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3342
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3343
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H <= g {
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	K = *(*int32)(unsafe.Add(a, _consts[27]))
	L = base.I32_div_s(d-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	r = 4
	s = g + 1
	if e != s {
		i = i + r
		j = j + r
		g = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3344
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3634(m, d, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 15
	u = -4
	k = (d + t) & u
	l = (c + t) & u
	h = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3345
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O <= h {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3347
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= h {
		goto b
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[26]))
	S = *(*int32)(unsafe.Add(a, _consts[27]))
	T = base.I32_div_s(c-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	w = 4
	x = h + 1
	if e != x {
		k = k + w
		l = l + w
		h = x
		goto j
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + 1
	m.G0 = b + 32
	return
b:
	Fn22930(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3348
	n = Fn22911(m, 82573472)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3349
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	Fn1610(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3350
	Fn22925(m, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = l1
	goto f
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3344
	Fn3634(m, d, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, b, D, o, g, p, q, r, s, t, u, h, E, F, G int32
	var c, H, i, f, e, I, J, v, j, K, w, d, L, k, l, N int32
	var x, O, y, P, Q, z, R, S, T, U, n, V, A, W, X, Y int32
	var Z, aa, ab int32
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	o = 1
	if l1 != 0 {
		goto e
	}
	g = o
f:
	if g <= 1073741823 {
		goto g
	}
	h = 1073741824
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2756
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+144))
	c = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2757
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto d
	}
	f = i
	e = 0
h:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if I <= e {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2758
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J <= e {
		goto b
	}
	v = (f+15)&-4 + e<<2
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2759
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K <= e {
		goto b
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if j == w {
		goto j
	}
	d = j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2760
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2761
	l = L & (h + -1)
	if l < 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= l {
		goto b
	}
	x = (c+15)&-4 + l<<2
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 0
	P = *(*int32)(unsafe.Add(a, _consts[26]))
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
	z = 2048
	R = base.I32_div_s(d-Q, z)
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	S = *(*int32)(unsafe.Add(a, _consts[26]))
	T = *(*int32)(unsafe.Add(a, _consts[27]))
	U = base.I32_div_s(c-T, z)
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	if k != 0 {
		d = k
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2757
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n != 0 {
		f = n
		e = e + 1
		goto h
	}
d:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if g != 0 {
		goto l
	}
	h = 16
	goto c
e:
	g = l1 << (uint(o) % 32)
	goto f
l:
	p = g + -1
	q = 1
	r = p>>(uint(q)%32) | p
	s = r>>2 | r
	t = s>>4 | s
	u = t>>8 | t
	h = u>>16 | u + q
	goto c
a:
	return
b:
	Fn22930(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = 0
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	X = *(*int32)(unsafe.Add(a, _consts[27]))
	Y = base.I32_div_s(l0-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2762
	Fn3912(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 32
	return
}
func Fn3977(m *base.Module, l0 int32) {
	a := m.M
	var F, G, b, H, j, I, J, K, w, g, c, L, x, y, e, k int32
	var z, l, h, N, A, d, n, o, i, O, P, Q, R, S, p, f int32
	var T, q, r, B, U, s, V, W, C, X, Y, Z, aa, ab, ac, t int32
	var u, v, ad, D, E, ae, af, ag, ah, ai, aj int32
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 230888851898371
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == F {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 53759
	J = Fn25510(m, 82667960)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = 1
	g = I<<(uint(w)%32) | w
	c = Fn22907(m, J, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y <= x {
		goto e
	}
	D = -1
	E = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[26]))
	ag = *(*int32)(unsafe.Add(a, _consts[27]))
	ah = base.I32_div_s(l0-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53766
	Fn3974(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	m.G0 = b + 32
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
e:
	e = x
	k = -1
	z = y
	l = g
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53760
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53761
	if e < 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if N <= e {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32((h+15)&-4+e<<2)))
	if A == 0 {
		t = k
		u = z
		v = l
		goto d
	}
	d = A
	n = k
	o = l
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53763
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+76))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53764
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	f = base.I32_rem_s(R&2147483647, g)
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 53765
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T <= f {
		goto c
	}
	if n < f {
		goto i
	}
	q = n
j:
	if f < o {
		goto k
	}
	r = o
l:
	B = (c+15)&-4 + f<<2
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	s = 0
	V = *(*int32)(unsafe.Add(a, _consts[26]))
	W = *(*int32)(unsafe.Add(a, _consts[27]))
	C = 2048
	X = base.I32_div_s(d-W, C)
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
	aa = base.I32_div_s(c-Z, C)
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	if p == s {
		goto m
	}
	d = p
	n = q
	o = r
	goto h
d:
	if e <= u {
		D = t
		E = v
		goto f
	}
	e = e + -1
	k = t
	z = u
	l = v
	goto g
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = q
	u = ac
	v = r
	goto d
c:
	Fn22930(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = f
	goto j
k:
	r = f
	goto l
}
func Fn5514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, c, g, ag, ah, ai, aj, d, ak int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12244
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[44]))
	if f&e != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = f | 1
	Fn5513(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
h:
	if l0 == 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12245
	l = Fn1709(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12246
	if l1 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12247
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	p = Fn2174(m, l1, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12248
	r = Fn1709(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12250
	t = Fn1702(m, l0, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn5743(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12253
	x = Fn1709(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn1702(m, l0, x+-1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn5743(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	c = 12255
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	ag = Fn1709(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn1706(m, l0, 1, ag+-1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = ai
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	m.G0 = b + 32
	return d
a:
	return 0
b:
	d = l0
	goto d
i:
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12256
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	E = Fn2174(m, l1, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12257
	G = *(*int32)(unsafe.Add(a, _consts[46]))
	H = Fn1952(m, l0, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12258
	J = *(*int32)(unsafe.Add(a, _consts[39]))
	K = Fn2169(m, l0, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		c = 12260
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12261
	N = *(*int32)(unsafe.Add(a, _consts[47]))
	O = Fn2174(m, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12262
	Q = *(*int32)(unsafe.Add(a, _consts[47]))
	R = Fn1952(m, l0, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12263
	T = *(*int32)(unsafe.Add(a, _consts[48]))
	U = Fn2169(m, l0, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		c = 12265
		goto e
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12266
	W = *(*int32)(unsafe.Add(a, _consts[49]))
	X = Fn2174(m, l1, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 12267
	Z = *(*int32)(unsafe.Add(a, _consts[49]))
	aa = Fn1952(m, l0, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12268
	ac = *(*int32)(unsafe.Add(a, _consts[49]))
	ad = Fn2169(m, l0, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	g = 12270
	goto j
}
func Fn6062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, o, b, p, k, q, r, s, t, u, v, w, x, c, y, l int32
	var z, A, B, C, D, f, E, F, G, H, d, I, J, K, L, N int32
	var O, g, P, Q, R, S, e, T, n, U, V, W, X, Y, h, Z int32
	var aa, ab, ac, i, ad, ae, af, ag, ah, ai, aj int32
	j = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 698404632002561
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 106054
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	k = Fn9665(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 106055
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	r = Fn6049(m, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	v = *(*int32)(unsafe.Add(a, _consts[26]))
	w = *(*int32)(unsafe.Add(a, _consts[27]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162611
	c = Fn4163(m, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162612
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = 0
	if c == l {
		f = l
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if 4294967293 < uint32(B+-5065) {
		f = c
		goto b
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
b:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	G = *(*int32)(unsafe.Add(a, _consts[27]))
	H = base.I32_div_s(l0-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162613
	d = Fn4163(m, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162614
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		g = j
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if uint32(L+-3061) < 2 {
		g = d
		goto c
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
c:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	R = *(*int32)(unsafe.Add(a, _consts[27]))
	S = base.I32_div_s(l0-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162615
	e = Fn4163(m, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162616
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	n = 0
	if e == n {
		h = n
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if 4294967293 < uint32(W+-5065) {
		h = e
		goto d
	}
	X = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = X
d:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[26]))
	ab = *(*int32)(unsafe.Add(a, _consts[27]))
	ac = base.I32_div_s(l0-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162617
	i = Fn22911(m, 82771552)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162618
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn6064(m, i, l1)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[26]))
		ah = *(*int32)(unsafe.Add(a, _consts[27]))
		ai = base.I32_div_s(l0-ah, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(af)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = aj
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn6335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, E, b, F, j, G, H, k, l, n, o, I, p, J, K, e int32
	var f, q, L, r, s, t, u, v, w, x, y, z, g, N, A, c int32
	var O, P, Q, R, S, B, T, C, U, V, d, W, X, h, Y, Z int32
	var D, aa, ab int32
	i = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	base.MemoryFill(m, b+20, i, int32(44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157742
	G = Fn12477(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		e = i
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 157743
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = Fn12279(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157745
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if l1 == 0 {
		goto b
	}
	J = Fn6741(m, l1, n, l, k, o, p, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157747
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	q = Fn6198(m, f, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157749
	if l1 == 0 {
		goto b
	}
	g = Fn6748(m, l1, z, y, q, x, w, v, u, e, t, s, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	A = 0
	base.MemoryFill(m, b+24, A, int32(40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157752
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == A {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+116))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 1 {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157754
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	T = 0
	C = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	U = Fn7361(m, g, B, T, C)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
e:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if W != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if X != 0 {
		goto c
	}
	D = d
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 64
	return D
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
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157755
	h = Fn22911(m, 82799344)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157756
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn6800(m, h, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = h
	goto f
}
func Fn6364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, t, b, u, v, w, x, y, z, c, h, A, i, B, C, D int32
	var d, E, e, F, j, G, k, H, I, l, J, n, K, o, p, L int32
	var N, q, O, r, P, Q, R, s, S, T, U, V int32
	var f int64
	g = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 322358770401286
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if l1 == g {
		c = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75056
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn18072(m, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75057
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75058
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	i = 0
	B = *(*int32)(unsafe.Add(a, _consts[51]))
	C = Fn15667(m, l3, B, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75059
	d = Fn22911(m, 83433288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75062
	e = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[52]))
	j = Fn17676(m, e, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75063
	k = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	Fn20993(m, d, j, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75064
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	I = *(*int32)(unsafe.Add(a, _consts[51]))
	l = Fn15667(m, l3, I, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75065
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = Fn20994(m, d, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = n
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75067
	p = Fn5530(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	N = *(*int32)(unsafe.Add(a, _consts[54]))
	q = Fn15667(m, l3, N, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75069
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = Fn12457(m, p, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75070
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if Q&1 != 0 {
		goto f
	}
	Fn6631(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75071
	s = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	S = Fn6047(m, c, r, s, o, h)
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 75066
	if c == 0 {
		goto b
	}
	o = i
	goto e
}
func Fn6377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, d, r, e, f, s, g, t, j, h, u, c, v int32
	var w, x, y, z, A, B, C, D, E, F, k, l, G, H, I, J int32
	var K, L, i, N, O, P, Q, R, S, T, U, V, W, X, Y, n int32
	var Z, aa int32
	_, _, _, _, _, _, _ = y, C, G, J, P, R, U
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 72186
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72187
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = Fn20804(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72188
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72189
	f = Fn20799(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72191
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = Fn19197(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72192
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72194
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == 0 {
		goto b
	}
	h = Fn15613(m, e, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72195
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72196
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72197
	x = *(*int32)(unsafe.Add(a, _consts[57]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72199
	A = Fn20800(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn1626(m, c, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72200
	E = Fn20800(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72201
	if E == 1 {
		goto d
	}
	k = 40884
e:
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	G = Fn1723(m, c, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 72202
	I = *(*int32)(unsafe.Add(a, _consts[59]))
	J = Fn1723(m, c, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72203
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	i = Fn15667(m, h, L, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72204
	O = *(*int32)(unsafe.Add(a, _consts[61]))
	P = Fn1723(m, c, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72205
	R = Fn1723(m, c, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 72206
	T = *(*int32)(unsafe.Add(a, _consts[62]))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72207
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	W = Fn1573(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = W
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return n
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
a:
	return 0
c:
	Y = *(*int32)(unsafe.Add(a, _consts[63]))
	n = Y
	goto g
d:
	k = 40880
	goto e
}
func Fn6509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, w, b, x, y, z, A, B, C, c, d, D, e, k, f, E int32
	var l, n, F, G, o, H, p, I, q, J, r, K, s, L, N, t int32
	var O, u, P, Q, g, R, S, T, h, U, V, W, X, v, Y, Z int32
	var i int64
	j = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 321186244329478
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if l1 == j {
		c = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if A&-2 == 1454 {
		c = l1
		goto c
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74783
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn6177(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74784
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74785
	e = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74787
	k = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if d == 0 {
		goto b
	}
	f = Fn12277(m, d, l3, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74788
	n = Fn5530(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74790
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	o = Fn15667(m, l3, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74791
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	p = Fn12457(m, n, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74792
	J = *(*int32)(unsafe.Add(a, _consts[65]))
	r = Fn15667(m, l3, J, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74793
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	s = Fn16560(m, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74794
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	N = *(*int32)(unsafe.Add(a, _consts[66]))
	t = Fn15667(m, l3, N, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74795
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	u = Fn16568(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74796
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	Q = *(*int32)(unsafe.Add(a, _consts[67]))
	g = Fn15667(m, l3, Q, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g == 0 {
		h = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	S = Fn18063(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74798
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	U = Fn6081(m, c, p, s, u, f, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = U
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 48
	return v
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
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74799
	W = Fn8461(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = W
	goto f
}
func Fn6575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, p, q, r, d, s, t, u, v int32
	var w, x, y, z, A, B, C, e, D, E, F, G, H, I, f, J int32
	var K, L, g, N, O, P, Q, R, S, T, h, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad int32
	_, _, _, _, _, _, _, _, _, _ = i, p, w, y, B, G, K, R, V, Y
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73229
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73230
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73231
	o = *(*int32)(unsafe.Add(a, _consts[68]))
	p = Fn1723(m, c, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73232
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73233
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	r = *(*int32)(unsafe.Add(a, _consts[69]))
	d = Fn15667(m, l2, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73234
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73235
	t = Fn1709(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73236
	v = *(*int32)(unsafe.Add(a, _consts[70]))
	w = Fn1723(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73237
	y = Fn1723(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73238
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[45]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73239
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn18072(m, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73241
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = *(*int32)(unsafe.Add(a, _consts[71]))
	G = Fn1723(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73243
	I = *(*int32)(unsafe.Add(a, _consts[72]))
	f = Fn15667(m, l2, I, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73244
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	K = Fn1723(m, c, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73245
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	O = Fn15667(m, l2, N, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73246
	Q = *(*int32)(unsafe.Add(a, _consts[73]))
	R = Fn1723(m, c, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73247
	T = *(*int32)(unsafe.Add(a, _consts[60]))
	h = Fn15667(m, l2, T, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73248
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	V = Fn1723(m, c, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73249
	X = *(*int32)(unsafe.Add(a, _consts[74]))
	Y = Fn1723(m, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73250
	aa = Fn1573(m, c)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ac
		m.G0 = b + 32
		return aa
	}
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
}
func Fn7143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, r, b, s, t, u, v, h, w, i, c, x, y, z, d, A int32
	var l, B, C, j, D, E, e, n, F, G, H, I, f, J, K, L int32
	var N, O, P, Q, o, R, S, T, U, g, V, p, W, X, Y, Z int32
	var aa, ab int32
	var q int64
	k = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 868545466466309
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+184))
	h = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202227
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	c = Fn3477(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202229
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(y < z) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202230
	d = Fn3478(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202231
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	l = 0
	if d == l {
		e = l
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(j+-7665) < 168 {
		goto d
	}
	if uint32(j+-7835) < 4294965232 {
		goto d
	}
	if 1785 < uint32(j+-5855) {
		e = d
		goto c
	}
d:
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202232
	n = Fn7139(m, l0, e, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202233
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+192))
	f = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l1, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202235
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+120))
	m.T0[N].(func(*base.Module, int32, int32))(m, f, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202229
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P < Q {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202236
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	o = Fn7140(m, l0, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202237
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+192))
	g = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l1, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202239
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	if g == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+120))
	m.T0[Y].(func(*base.Module, int32, int32))(m, g, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 48
	return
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
}
func Fn7830(m *base.Module) {
	a := m.M
	var s, t, b, u, k, v, w, e, x, f, y, l, z, A, n, o int32
	var B, p, C, q, c, D, E, F, G, g, H, h, I, d, J, r int32
	var K, L, N, O, P, i, Q, R, S, T, U int32
	var j int64
	_ = T
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 588148526546951
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	k = *(*int32)(unsafe.Add(a, _consts[75]))
	if k&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = k | 1
	Fn7830(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136940
	w = *(*int32)(unsafe.Add(a, _consts[76]))
	e = Fn5116(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136941
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn5127(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136942
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	l = Fn5133(m, e, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	A = *(*int32)(unsafe.Add(a, _consts[77]))
	n = -1
	o = Fn5102(m, A, 0, l, 1, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136944
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn5105(m, 4, 6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136945
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	q = 0
	c = Fn5107(m, q, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136946
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn5109(m, c, 48, 58)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136947
	Fn5109(m, c, 65, 71)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136948
	Fn5109(m, c, 97, 103)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136949
	g = Fn5120(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136950
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	h = Fn5138(m, p, g, -536870789)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136951
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	d = Fn5126(m, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136952
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	r = Fn5133(m, h, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136953
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	Fn5103(m, e, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 136954
	Fn5103(m, g, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136955
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn5103(m, h, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136956
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	P = *(*int32)(unsafe.Add(a, _consts[78]))
	i = Fn5116(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136957
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn5103(m, d, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136958
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn5103(m, i, f)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		T = 0
		*(*int32)(unsafe.Add(a, _consts[79])) = o
		U = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn8000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, Q, b, R, w, n, S, c, s, x, i, T, U, t, o, V int32
	var W, X, Y, Z, aa, u, y, p, ab, z, ac, ad, ae, j, af, ag int32
	var f, ah, v, ai, aj int32
	var A, B int64
	var ak, g, k, C, D, E, h, l, F, G, H, al, d, am, q, I float64
	var J, K, e, an, ao, r, L, N, O float64
	_ = P
	P = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 165914
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	w = 4
	*(*int32)(unsafe.Add(a, _consts[0])) = b + w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	n = Fn22907(m, 82492040, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = (n + 19) & -8
	A = 4639129828656676864
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	B = -4584242208198098944
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165916
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto b
	}
	x = s
	i = 0
l:
	T = Fn3754(m, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T <= i {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165918
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t == 0 {
		goto b
	}
	o = Fn3753(m, t, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165919
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o != 0 {
		goto n
	}
	u = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165920
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	p = Fn8007(m, l0, u, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165922
	if p == z {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+152))
	j = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, p, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165924
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	ak = Fn8130(m, l0, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = Fn8122(m, float64(148), ak, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165925
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(g, g) != 0 {
		D = g
		goto h
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), k), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	E = k
o:
	*(*float64)(unsafe.Add(a, uint32(c))) = E
	h = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_ne(h, h) != 0 {
		G = h
		goto i
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), l), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	H = l
p:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = H
	al = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165926
	if j == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	am = *(*float64)(unsafe.Add(a, uint32(j)+8))
	q = base.F64_add(al, am)
	if base.F64_ne(d, d) != 0 {
		J = d
		goto j
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(q, float64(0)) != 0 {
		goto e
	}
	K = q
q:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = K
	e = *(*float64)(unsafe.Add(a, uint32(c)+24))
	an = *(*float64)(unsafe.Add(a, uint32(f)+16))
	ao = *(*float64)(unsafe.Add(a, uint32(j)+16))
	r = base.F64_add(an, ao)
	if base.F64_ne(e, e) != 0 {
		N = e
		goto k
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto f
	}
	if base.F64_ne(r, float64(0)) != 0 {
		goto f
	}
	O = r
r:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165916
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if v != 0 {
		x = v
		i = i + 1
		goto l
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
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	m.G0 = b + 32
	return n
n:
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if uint32(Y+-1) < 2 {
		u = o
		goto g
	}
	Z = Fn25607(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = Z
	goto g
h:
	E = D
	goto o
c:
	if base.F64_le(g, k) != 0 {
		goto s
	}
	C = k
t:
	D = C
	goto h
s:
	C = g
	goto t
i:
	H = G
	goto p
d:
	if base.F64_le(h, l) != 0 {
		goto u
	}
	F = l
v:
	G = F
	goto i
u:
	F = h
	goto v
j:
	K = J
	goto q
e:
	if base.F64_ge(d, q) != 0 {
		goto w
	}
	I = q
x:
	J = I
	goto j
w:
	I = d
	goto x
k:
	O = N
	goto r
f:
	if base.F64_ge(e, r) != 0 {
		goto y
	}
	L = r
z:
	N = L
	goto k
y:
	L = e
	goto z
}
func Fn8019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, b, O, r, P, c, Q, R, s, d, S, T, U, n, V int32
	var W, X, Y, v, Z, t, u, o, aa, ab, ac, ad, j, ae, g, af int32
	var ag, ah, ai, aj int32
	var w, x, y int64
	var h, k, z, A, B, i, l, C, D, E, ak, e, al, p, F, G float64
	var H, f, am, an, q, I, J, K float64
	_ = L
	L = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 706328846663684
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	r = Fn22907(m, 82492040, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = (r + 19) & -8
	x = 4639129828656676864
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	y = -4584242208198098944
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, _consts[80]))
	if Q != R {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164458
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if s == 0 {
		goto b
	}
	d = Fn3477(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164459
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164460
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(T < U) == 0 {
		goto g
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164461
	n = Fn3478(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164463
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if 4294967293 < uint32(Y+-6843) {
		t = n
		goto m
	}
	v = Fn25607(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	t = v
m:
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164464
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	o = Fn8025(m, l0, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+152))
	j = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, o, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164467
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	g = Fn8026(m, b, t, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164468
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_ne(h, h) != 0 {
		A = h
		goto h
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), k), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	B = k
o:
	*(*float64)(unsafe.Add(a, uint32(c))) = B
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(i, i) != 0 {
		D = i
		goto i
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), l), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	E = l
p:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = E
	ak = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164469
	if j == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(c)+16))
	al = *(*float64)(unsafe.Add(a, uint32(j)+8))
	p = base.F64_add(ak, al)
	if base.F64_ne(e, e) != 0 {
		G = e
		goto j
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(p, float64(0)) != 0 {
		goto e
	}
	H = p
q:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = H
	f = *(*float64)(unsafe.Add(a, uint32(c)+24))
	am = *(*float64)(unsafe.Add(a, uint32(g)+16))
	an = *(*float64)(unsafe.Add(a, uint32(j)+16))
	q = base.F64_add(am, an)
	if base.F64_ne(f, f) != 0 {
		J = f
		goto k
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto f
	}
	if base.F64_ne(q, float64(0)) != 0 {
		goto f
	}
	K = q
r:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = K
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164460
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ag < ah {
		goto l
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 32
	return r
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
h:
	B = A
	goto o
c:
	if base.F64_le(h, k) != 0 {
		goto s
	}
	z = k
t:
	A = z
	goto h
s:
	z = h
	goto t
i:
	E = D
	goto p
d:
	if base.F64_le(i, l) != 0 {
		goto u
	}
	C = l
v:
	D = C
	goto i
u:
	C = i
	goto v
j:
	H = G
	goto q
e:
	if base.F64_ge(e, p) != 0 {
		goto w
	}
	F = p
x:
	G = F
	goto j
w:
	F = e
	goto x
k:
	K = J
	goto r
f:
	if base.F64_ge(f, q) != 0 {
		goto y
	}
	I = q
z:
	J = I
	goto k
y:
	I = f
	goto z
}
func Fn8406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, t, b, u, v, w, x, y, z, c, A, h, B, i, C, d int32
	var D, E, j, e, F, G, H, f, I, J, K, k, L, N, O, l int32
	var n, P, Q, o, R, S, T, U, p, V, W, X, Y, q, Z, aa int32
	var r, s int64
	_, _ = J, V
	g = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 290825120514052
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if l1 == g {
		c = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-1443) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67714
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67715
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	A = *(*int32)(unsafe.Add(a, _consts[81]))
	h = Fn15667(m, l3, A, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67717
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if c == 0 {
		goto b
	}
	i = Fn5511(m, c, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67719
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn5521(m, c, 1, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67720
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if E == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 67721
	e = Fn22911(m, 82569200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67722
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn1584(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67723
	H = *(*int32)(unsafe.Add(a, _consts[82]))
	f = Fn1572(m, e, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67725
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	J = Fn1572(m, f, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67726
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	k = Fn1573(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67727
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	N = Fn8458(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = N
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return q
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
	l = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67728
	n = Fn5530(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67729
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Q = *(*int32)(unsafe.Add(a, _consts[32]))
	o = Fn12457(m, n, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67730
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	S = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if S&1 != 0 {
		goto f
	}
	Fn5900(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67731
	U = 0
	p = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	V = Fn5516(m, c, l2, d, o, p, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 67732
	X = Fn8460(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = X
	goto e
}
func Fn8409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, s, e, t, u, v, h, i, w, x int32
	var j, y, f, z, d, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, k, O, P, l, Q, g, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab int32
	_, _, _, _, _, _, _ = n, w, F, H, L, O, W
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62998
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62999
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63000
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63001
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	s = *(*int32)(unsafe.Add(a, _consts[85]))
	e = Fn15667(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63003
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = Fn1702(m, e, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63004
	if u&-33 == 83 {
		goto c
	}
	h = 42120
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	w = Fn1723(m, c, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63005
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	y = *(*int32)(unsafe.Add(a, _consts[86]))
	f = Fn15667(m, l2, y, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63007
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn2179(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63008
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63009
	B = *(*int32)(unsafe.Add(a, _consts[87]))
	C = Fn1952(m, d, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63010
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	F = Fn1723(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63011
	H = Fn1723(m, c, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63012
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = *(*int32)(unsafe.Add(a, _consts[62]))
	k = J
f:
	O = Fn1723(m, c, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63015
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Q = *(*int32)(unsafe.Add(a, _consts[85]))
	g = Fn15667(m, l2, Q, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63017
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[89]))
	T = Fn2174(m, g, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63018
	V = *(*int32)(unsafe.Add(a, _consts[90]))
	W = Fn1723(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63019
	Y = Fn1573(m, c)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aa
		m.G0 = b + 32
		return Y
	}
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
c:
	h = 42116
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63013
	K = *(*int32)(unsafe.Add(a, _consts[91]))
	L = Fn1723(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63014
	k = d
	goto f
}
func Fn8448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, x, b, y, e, z, k, A, l, B, n, C, o, D, d, E int32
	var F, G, f, H, g, I, p, J, h, K, i, L, q, r, N, c int32
	var O, P, Q, R, j, S, s, t, u, T, U, V, W, X, Y int32
	var v int64
	_, _ = Q, T
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 283953172840452
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if l1 == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66114
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	e = Fn15667(m, l1, l2, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66115
	k = Fn15667(m, l1, l3, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66116
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = Fn5512(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66117
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	n = Fn15667(m, l1, l3, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66118
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	o = Fn5512(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66119
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	d = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66120
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66121
	G = *(*int32)(unsafe.Add(a, _consts[92]))
	f = Fn1572(m, d, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66123
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66125
	if g == p {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[93]))
	h = Fn1572(m, g, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66129
	if i == q {
		goto b
	}
	s = d
	t = i
	u = 66130
d:
	T = Fn1586(m, t, 39)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	V = Fn1573(m, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
	return V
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66131
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	r = Fn5512(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66132
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	c = Fn22911(m, 82569200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66133
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66134
	Q = Fn1586(m, c, 39)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66135
	j = Fn1572(m, c, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 66137
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	s = c
	t = j
	u = 66138
	goto d
a:
	return 0
}
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, s, e, t, u, v, h, i, w, x int32
	var j, y, f, z, d, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, k, O, P, l, Q, g, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab int32
	_, _, _, _, _, _, _ = n, w, F, H, L, O, W
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69340
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69341
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69342
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69343
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	s = *(*int32)(unsafe.Add(a, _consts[85]))
	e = Fn15667(m, l2, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69345
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = Fn1702(m, e, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69346
	if u&-33 == 83 {
		goto c
	}
	h = 42120
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	w = Fn1723(m, c, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69347
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	y = *(*int32)(unsafe.Add(a, _consts[86]))
	f = Fn15667(m, l2, y, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn2179(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69350
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69351
	B = *(*int32)(unsafe.Add(a, _consts[87]))
	C = Fn1952(m, d, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69352
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	F = Fn1723(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69353
	H = Fn1723(m, c, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69354
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = *(*int32)(unsafe.Add(a, _consts[62]))
	k = J
f:
	O = Fn1723(m, c, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69357
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Q = *(*int32)(unsafe.Add(a, _consts[85]))
	g = Fn15667(m, l2, Q, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69359
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[89]))
	T = Fn2174(m, g, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69360
	V = *(*int32)(unsafe.Add(a, _consts[90]))
	W = Fn1723(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69361
	Y = Fn1573(m, c)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aa
		m.G0 = b + 32
		return Y
	}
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
c:
	h = 42116
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69355
	K = *(*int32)(unsafe.Add(a, _consts[91]))
	L = Fn1723(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69356
	k = d
	goto f
}
func Fn8699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, v, b, w, x, y, z, A, B, c, C, d, D, i, j, E int32
	var e, F, G, H, I, f, k, J, g, K, l, n, L, o, p, q int32
	var N, O, r, P, s, Q, R, t, S, T, U, V int32
	var u int64
	h = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 360287626592260
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if l1 == h {
		c = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-1429) < 50 {
		c = l1
		goto c
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83887
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83888
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	d = Fn15667(m, l3, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83889
	i = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn13465(m, d, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83890
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83891
	e = Fn5765(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83892
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	G = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if G&1 != 0 {
		goto e
	}
	Fn13372(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83894
	I = 0
	f = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == I {
		goto b
	}
	k = Fn13370(m, f, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83896
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if e == 0 {
		goto b
	}
	g = Fn17680(m, e, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83898
	if g == l {
		goto b
	}
	n = Fn18016(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	p = n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83900
	q = Fn5530(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83901
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	O = *(*int32)(unsafe.Add(a, _consts[54]))
	r = Fn15668(m, l3, O, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83902
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = Fn12457(m, q, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83903
	Fn5772(m, c, l2, s, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 83904
	S = Fn8460(m)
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83899
	if c == o {
		goto b
	}
	p = j
	goto f
}
func Fn8705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, v, b, w, x, y, z, A, B, c, C, d, D, i, j, E int32
	var e, F, G, H, I, f, k, J, g, K, l, n, L, o, p, q int32
	var N, O, r, P, s, Q, R, t, S, T, U, V int32
	var u int64
	h = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 360871742144516
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if l1 == h {
		c = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-1429) < 50 {
		c = l1
		goto c
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84023
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84024
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	d = Fn15667(m, l3, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84025
	i = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn13465(m, d, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84026
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84027
	e = Fn5765(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84028
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	G = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if G&1 != 0 {
		goto e
	}
	Fn13372(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84030
	I = 0
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == I {
		goto b
	}
	k = Fn13370(m, f, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if e == 0 {
		goto b
	}
	g = Fn17680(m, e, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84034
	if g == l {
		goto b
	}
	n = Fn18016(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	p = n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84036
	q = Fn5530(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84037
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	O = *(*int32)(unsafe.Add(a, _consts[54]))
	r = Fn15668(m, l3, O, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84038
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = Fn12457(m, q, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84039
	Fn5776(m, c, l2, s, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84040
	S = Fn8460(m)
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84035
	if c == o {
		goto b
	}
	p = j
	goto f
}
func Fn8747(m *base.Module) {
	a := m.M
	var j, k, b, l, n, o, e, p, q, r, s, t, u, v, c, w int32
	var h, x, y, z, A, B, C, D, E, F, f, G, d, H, I, J int32
	var g, K, L, N, O, i, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
	_, _ = j, N
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84520
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = Fn25510(m, 82575928)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = Fn22907(m, n, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84521
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	r = Fn3469(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84522
	t = *(*int32)(unsafe.Add(a, _consts[101]))
	u = Fn15447(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84523
	c = Fn22911(m, 82882352)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84524
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = h | 1
	Fn8747(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84525
	y = *(*int32)(unsafe.Add(a, _consts[104]))
	z = *(*int32)(unsafe.Add(a, _consts[105]))
	A = Fn1952(m, y, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84526
	C = *(*int32)(unsafe.Add(a, _consts[104]))
	D = *(*int32)(unsafe.Add(a, _consts[106]))
	E = Fn2169(m, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84528
	f = Fn22911(m, 82573472)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84529
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	d = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84530
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84531
	J = *(*int32)(unsafe.Add(a, _consts[107]))
	g = Fn1572(m, d, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84533
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[104]))
	N = Fn1572(m, g, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84534
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn1573(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84535
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1605(m, f, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84536
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, f)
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84527
	S = *(*int32)(unsafe.Add(a, _consts[104]))
	T = Fn15447(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	X = *(*int32)(unsafe.Add(a, _consts[27]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[108])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return
}
func Fn8793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, e, r, s, t, u int32
	var v, w, x, f, y, z, A, B, C, D, E, d, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, g int32
	var Z, aa, ab, ac, ad, ae, af int32
	_, _, _, _, _, _, _, _, _, _, _ = h, o, s, v, z, C, H, J, Q, W, aa
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65685
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65686
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65687
	n = *(*int32)(unsafe.Add(a, _consts[109]))
	o = Fn1723(m, c, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65688
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65689
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[110]))
	e = Fn15667(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65690
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = Fn1723(m, c, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65691
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[111]))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65692
	x = *(*int32)(unsafe.Add(a, _consts[112]))
	f = Fn15668(m, l2, x, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65693
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = Fn1723(m, c, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65694
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	B = *(*int32)(unsafe.Add(a, _consts[45]))
	C = Fn1723(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65695
	E = *(*int32)(unsafe.Add(a, _consts[113]))
	d = Fn15667(m, l2, E, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	G = *(*int32)(unsafe.Add(a, _consts[114]))
	H = Fn1723(m, c, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65697
	J = Fn1723(m, c, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65698
	L = *(*int32)(unsafe.Add(a, _consts[51]))
	N = Fn15667(m, l2, L, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65699
	P = *(*int32)(unsafe.Add(a, _consts[115]))
	Q = Fn1723(m, c, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65700
	S = *(*int32)(unsafe.Add(a, _consts[60]))
	T = Fn15667(m, l2, S, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65701
	V = *(*int32)(unsafe.Add(a, _consts[116]))
	W = Fn1723(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65702
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	g = Fn15667(m, l2, Y, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65703
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	aa = Fn1723(m, c, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65704
	ac = Fn1573(m, c)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		m.G0 = b + 32
		return ac
	}
a:
	return 0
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
}
func Fn8893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, r, d, s, t, u, v, w, x, y int32
	var z, A, B, g, C, D, E, F, G, H, I, J, K, h, L, N int32
	var O, P, Q, R, e, f, S, T, U, i, V, j, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	var k int64
	_, _, _, _, _, _, _, _ = l, u, w, z, D, G, T, ab
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 362211771940868
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84335
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84336
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84337
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	r = *(*int32)(unsafe.Add(a, _consts[110]))
	d = Fn15667(m, l2, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84338
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	t = *(*int32)(unsafe.Add(a, _consts[117]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84339
	w = Fn1723(m, c, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84340
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84341
	B = *(*int32)(unsafe.Add(a, _consts[119]))
	g = Fn15667(m, l2, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84342
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	D = Fn1723(m, c, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84343
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = *(*int32)(unsafe.Add(a, _consts[62]))
	G = Fn1723(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84344
	I = *(*int32)(unsafe.Add(a, _consts[120]))
	J = Fn1736(m, I, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	e = 89358080
	f = 84345
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = Fn1723(m, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84349
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	V = *(*int32)(unsafe.Add(a, _consts[66]))
	j = Fn15667(m, l2, V, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84350
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	X = *(*int32)(unsafe.Add(a, _consts[121]))
	Y = Fn1736(m, X, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84351
	aa = *(*int32)(unsafe.Add(a, _consts[122]))
	ab = Fn1723(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84352
	ad = Fn1573(m, c)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		af = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = af
		m.G0 = b + 32
		return ad
	}
a:
	return 0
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84346
	h = 84348
	L = *(*int32)(unsafe.Add(a, _consts[123]))
	N = Fn1736(m, L, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		e = 89358088
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84347
	P = *(*int32)(unsafe.Add(a, _consts[124]))
	Q = Fn1736(m, P, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	e = 89358088
	f = h
	goto b
}
func Fn8899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, v, b, w, x, f, y, l, d, z, e, g, n, o, h, i int32
	var A, B, C, D, p, q, j, c, E, F, G, H, I, J, K, r int32
	var s, L, N, O, P, Q, R, S, T, t, u, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	_, _, _, _, _, _, _ = H, J, N, Q, S, U, X
	k = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 84409
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if l2 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84410
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	x = *(*int32)(unsafe.Add(a, _consts[125]))
	f = Fn15667(m, l2, x, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84412
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	l = 0
	d = Fn2190(m, f, 57600, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84413
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 1 {
		j = l
		goto c
	}
	g = (d + 15) & -4
	n = 0
	o = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84414
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84416
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn2179(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[126]))
	C = Fn1714(m, i, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = n + base.B2i32(C != 0)
	q = o + -1
	if q != 0 {
		g = g + 4
		n = p
		o = q
		goto d
	}
	j = p
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 84419
	c = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84420
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84421
	G = *(*int32)(unsafe.Add(a, _consts[127]))
	H = Fn1723(m, c, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 2 <= j {
		goto e
	}
	r = 89358140
	s = 84424
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = Fn1723(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84425
	P = *(*int32)(unsafe.Add(a, _consts[128]))
	Q = Fn1723(m, c, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84426
	S = Fn1626(m, c, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84427
	if e == 1 {
		goto g
	}
	t = 40884
h:
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	U = Fn1723(m, c, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84428
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = *(*int32)(unsafe.Add(a, _consts[129]))
	X = Fn1723(m, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84429
	Z = Fn1573(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 84422
	J = Fn1626(m, c, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = 89358136
	s = 84423
	goto f
g:
	t = 40880
	goto h
}
func Fn9082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, y, b, z, p, c, A, g, B, h, i, C, q, j, D, r int32
	var E, F, G, H, k, d, I, J, K, s, L, N, e, l, t, O int32
	var u, P, v, n, Q, w, R, S, x, T, U, V, W, f, X, Y int32
	o = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80371
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80372
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn21022(m, l1, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80374
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80375
	g = Fn20799(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80376
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn19197(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80377
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80379
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if h == 0 {
		goto b
	}
	j = Fn394(m, h, q, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80381
	if j == r {
		goto b
	}
	E = Fn403(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80382
	G = Fn20800(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80384
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	d = Fn5691(m, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80385
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto h
	}
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80386
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	t = Fn21021(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80388
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if l == 0 {
		goto b
	}
	u = Fn9065(m, l, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80390
	if e == v {
		goto b
	}
	n = Fn394(m, e, u, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80392
	if n == w {
		goto b
	}
	R = Fn403(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto i
	}
	x = 89438012
j:
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	f = T
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
	return f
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
	return 0
e:
	W = *(*int32)(unsafe.Add(a, _consts[130]))
	f = W
	goto c
f:
	V = *(*int32)(unsafe.Add(a, _consts[130]))
	f = V
	goto c
g:
	U = *(*int32)(unsafe.Add(a, _consts[131]))
	f = U
	goto c
h:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if base.B2i32(uint32(s+-4441) < 134)&base.B2i32(uint32(s+-4573) < 4294967182) != 0 {
		e = d
		goto d
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
	goto d
i:
	x = 89438004
	goto j
}
func Fn9189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, v, b, w, f, g, x, h, y, n, c, z, A, B, C, D int32
	var i, o, p, q, d, E, F, G, e, H, I, J, j, K, r, L int32
	var N, O, s, P, t, Q, R, u, S, T, U, V, k, W, X int32
	_, _ = I, N
	l = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 83500
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83501
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = Fn20799(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83503
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	h = Fn19197(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83504
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83506
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if f == 0 {
		goto b
	}
	c = Fn15613(m, f, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83507
	A = Fn20800(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83508
	C = Fn20800(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = C + -2
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83509
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if i == 1 {
		goto f
	}
	p = 40884
g:
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	d = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83510
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn1584(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83511
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	e = Fn1572(m, d, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83512
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83513
	I = Fn1626(m, e, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83514
	j = Fn1572(m, e, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83516
	if j == r {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[59]))
	N = Fn1572(m, j, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83517
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	s = Fn1573(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83519
	if o == t {
		goto b
	}
	Q = Fn9184(m, b, c, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = Q
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 48
	return k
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
e:
	V = *(*int32)(unsafe.Add(a, _consts[133]))
	k = V
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83521
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if u == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[134]))
	T = Fn9184(m, b, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = T
	goto d
f:
	p = 40880
	goto g
}
func Fn10317(m *base.Module) {
	a := m.M
	var l, n, b, o, c, p, q, r, s, t, u, v, w, d, x, y int32
	var z, A, B, e, C, D, E, F, G, f, H, I, J, K, L, g int32
	var N, O, P, Q, R, h, S, T, U, V, W, i, X, Y, Z, aa int32
	var ab, j, ac, ad, ae, af, ag, k, ah, ai, aj, ak, al, am int32
	_, _, _, _, _, _, _, _, _, _ = l, u, z, E, J, P, U, Z, ae, aj
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162943
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = Fn22911(m, 82645600)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162944
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162946
	if c == r {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[136]))
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	u = Fn3462(m, c, s, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162948
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[138]))
	y = *(*int32)(unsafe.Add(a, _consts[139]))
	z = Fn3462(m, d, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162950
	B = 0
	e = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[140]))
	D = *(*int32)(unsafe.Add(a, _consts[141]))
	E = Fn3462(m, e, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162952
	G = 0
	f = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == G {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	I = *(*int32)(unsafe.Add(a, _consts[143]))
	J = Fn3462(m, f, H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162954
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == L {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[144]))
	O = *(*int32)(unsafe.Add(a, _consts[145]))
	P = Fn3462(m, g, N, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162956
	R = 0
	h = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == R {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[146]))
	T = *(*int32)(unsafe.Add(a, _consts[147]))
	U = Fn3462(m, h, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162958
	W = 0
	i = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == W {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[148]))
	Y = *(*int32)(unsafe.Add(a, _consts[149]))
	Z = Fn3462(m, i, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162960
	ab = 0
	j = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == ab {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[150]))
	ad = *(*int32)(unsafe.Add(a, _consts[151]))
	ae = Fn3462(m, j, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162962
	ag = 0
	k = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == ag {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[152]))
	ai = *(*int32)(unsafe.Add(a, _consts[153]))
	aj = Fn3462(m, k, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn10364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, s, b, t, u, v, w, c, x, g, h, y, d, z, A, i int32
	var B, k, C, D, E, e, F, l, G, H, I, J, n, f, o, K int32
	var L, N, O, p, P, q, Q, R, S, T, U, V int32
	var r int64
	var W, X, Y float64
	j = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 800680688222213
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186424
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+184))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186426
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	h = Fn13895(m, g, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	d = Fn22911(m, 83039216)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186428
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	W = Fn10361(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186430
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == 0 {
		goto b
	}
	X = Fn13894(m, i, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186431
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(base.F64_add(W, X), float64(1))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = float64(3)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186432
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+192))
	e = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186434
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+120))
	m.T0[I].(func(*base.Module, int32, int32))(m, e, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186435
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if h == n {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	o = Fn12063(m, base.F64_add(Y, float64(8)))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186437
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+192))
	p = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l1, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186439
	if f == q {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+148))
	m.T0[S].(func(*base.Module, int32, int32))(m, f, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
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
func Fn10795(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var o, p, b, g, h, q, i, r, s, t, u, v, w, x, e, f int32
	var y, c, z, A, B, C, D, E, F, d, j, G, H, I, k, J int32
	var K int32
	var l, n int64
	_, _, _, _, _ = o, r, t, w, G
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l2 < 1 {
		k = g
		goto f
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 136713
	if l1 == h {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q < 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136714
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	r = Fn1723(m, l1, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136715
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = Fn1751(m, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if v != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136716
	w = Fn1586(m, l1, 32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136717
	if l3 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136718
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136719
	if f < 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y <= f {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136720
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch z + -1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if l2 == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136724
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= 1 {
		goto a
	}
	d = (c+15)&-4 + 4
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136727
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = Fn1723(m, l1, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = I
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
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
d:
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
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136726
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F <= 0 {
		goto a
	}
	d = (c + 15) & -4
	goto c
j:
	l = base.I64_rem_u_s(l2, int64(100))
	n = base.I64_rem_u_s(l2, int64(10))
	if n != 1 {
		goto e
	}
	if l == 11 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136721
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= 0 {
		goto a
	}
	d = (c + 15) & -4
	goto c
e:
	if 2 < uint64(n+-2) {
		goto l
	}
	if uint64(l+-15) < 18446744073709551613 {
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136722
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B <= 1 {
		goto a
	}
	d = (c+15)&-4 + 4
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136723
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= 2 {
		goto a
	}
	d = (c+15)&-4 + 8
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136725
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= 0 {
		goto a
	}
	d = (c + 15) & -4
	goto c
}
func Fn10931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, s, b, t, u, v, w, x, y, d, z, l, A, n, B, c int32
	var C, f, o, D, E, g, F, G, H, h, I, J, p, K, L, N int32
	var i, O, j, P, Q, R, q, k, S, T, U, V, W int32
	var r int64
	e = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 323831944183813
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if l1 == e {
		d = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if w&-2 == 1458 {
		d = l1
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75399
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75400
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	z = *(*int32)(unsafe.Add(a, _consts[110]))
	l = Fn15667(m, l3, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75401
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	n = Fn10755(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75402
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75403
	c = Fn22911(m, 82977672)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75405
	f = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	o = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if f == 0 {
		goto b
	}
	D = Fn17649(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	G = *(*int32)(unsafe.Add(a, _consts[27]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75407
	h = Fn22911(m, 82646704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75408
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Fn3419(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	K = *(*int32)(unsafe.Add(a, _consts[26]))
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if i == p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75409
	Fn10769(m, i, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	j = 0
	P = *(*int32)(unsafe.Add(a, _consts[26]))
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
	R = base.I32_div_s(d-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	k = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75411
	if k == j {
		goto b
	}
	Fn10770(m, k, q, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75412
	T = Fn8460(m)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = V
		m.G0 = b + 48
		return T
	}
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
func Fn10991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, h, w, n, c, x, y, e, z, A, B, i, C int32
	var j, D, f, E, o, F, G, p, H, q, I, J, K, L, k, N int32
	var d, O, P, Q, g, R, S, T, U, r, V, s, W, X, l, Y int32
	var Z, aa int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85739
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85740
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = Fn20799(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85741
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85742
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	c = Fn243(m, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85743
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn11842(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85745
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	i = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85747
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = Fn395(m, i, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85749
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn405(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85750
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85751
	o = 89438008
	F = Fn1709(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		l = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85752
	p = Fn1709(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85753
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85754
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if I == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J - p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85755
	Fn11842(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85756
	k = Fn10990(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85758
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	d = Fn3477(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85759
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85760
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(P < Q) == 0 {
		l = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85761
	g = Fn3478(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if uint32(U+-4737) < 102 {
		s = g
		goto g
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
	s = r
g:
	W = Fn11843(m, s, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto f
	}
	l = 89438004
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	m.G0 = b + 32
	return Z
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
a:
	return 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + p
	goto e
}
func Fn11045(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, A, b, B, g, h, q, r, e, d, f, C, s, c, D, E int32
	var i, t, F, j, u, G, H, k, I, J, K, L, l, v, N, O int32
	var n, w, P, o, x, y, Q, z, R, S, T, U int32
	_ = N
	p = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 561227671535621
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if g == p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130672
	if h == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130673
	e = *(*int32)(unsafe.Add(a, uint32(h)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130674
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	f = Fn10750(m, e, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130675
	if d == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130676
	c = Fn22911(m, 82978960)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn10778(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130679
	if i == 0 {
		goto b
	}
	Fn3828(m, i, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130681
	if j == 0 {
		goto b
	}
	Fn3923(m, j, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = 0
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	J = *(*int32)(unsafe.Add(a, _consts[27]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130683
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l == k {
		goto b
	}
	N = Fn3482(m, l, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130685
	if n == 0 {
		goto b
	}
	Fn3828(m, n, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130687
	if o == y {
		goto b
	}
	Fn3923(m, o, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 130688
	R = Fn10902(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 48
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
a:
	return 0
}
func Fn11216(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var j, t, b, u, c, g, k, l, v, w, x, y, z, d, h, n int32
	var i, A, o, B, C, D, E, F, p, G, q, H, I, J, K, e int32
	var L, r, N, O, P, Q, f, R, s, S, T, U, V, W, X int32
	var Y, Z float64
	j = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 664306886639619
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154672
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = Fn11777(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154674
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+100))
	Y = m.T0[y].(func(*base.Module, int32, int32) float64)(m, c, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154675
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154676
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	i = Fn11777(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154678
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	o = Fn11790(m, i, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154680
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+100))
	Z = m.T0[E].(func(*base.Module, int32, int32) float64)(m, d, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 154681
	p = Fn13825(m, base.F64_sub(Z, Y))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154682
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = Fn11215(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154683
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154684
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+192))
	e = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l1, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154685
	r = Fn12062(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154687
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if e == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+192))
	f = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154689
	if f == s {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+120))
	m.T0[U].(func(*base.Module, int32, int32))(m, f, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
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
func Fn11346(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, e, u, v, w, c, x, f, y, z, A, j, B int32
	var C, D, k, g, E, F, G, d, H, h, I, J, K, l, L, N int32
	var O, n, P, Q, R, S, T, U, V, o, W, X, i, Y, Z, aa int32
	var p, ab, ac, ad, ae int32
	var q int64
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 551392196427781
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	e = Fn22911(m, 82509904)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128382
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	v = Fn25510(m, 82509136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn22907(m, v, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	f = Fn22911(m, 82509392)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128384
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	z = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn413(m, f, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	B = *(*int32)(unsafe.Add(a, _consts[26]))
	C = *(*int32)(unsafe.Add(a, _consts[27]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(j)
	k = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128385
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	g = Fn22911(m, 82510416)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128386
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	F = Fn25510(m, 82509136)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn22907(m, F, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128387
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	h = Fn22911(m, 82509392)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128388
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	J = *(*int32)(unsafe.Add(a, _consts[155]))
	Fn413(m, h, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	L = *(*int32)(unsafe.Add(a, _consts[26]))
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	O = base.I32_div_s(d-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(l)
	n = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128389
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	P = *(*int32)(unsafe.Add(a, _consts[156]))
	Q = Fn11342(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[26]))
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	V = base.I32_div_s(d-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128390
	o = Fn409(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128391
	Fn425(m, g, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = 0
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128392
	p = Fn409(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128393
	ac = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn419(m, e, ac, p)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		m.G0 = b + 48
		return e
	}
a:
	return 0
}
func Fn11419(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, e, u, v, w, c, x, f, y, z, A, j, B int32
	var C, D, k, g, E, F, G, d, H, h, I, J, K, l, L, N int32
	var O, n, P, Q, R, S, T, U, V, o, W, X, i, Y, Z, aa int32
	var p, ab, ac, ad, ae int32
	var q int64
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 551525340413957
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	e = Fn22911(m, 82509904)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128413
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	v = Fn25510(m, 82509136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn22907(m, v, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128414
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	f = Fn22911(m, 82509392)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128415
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	z = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn413(m, f, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	B = *(*int32)(unsafe.Add(a, _consts[26]))
	C = *(*int32)(unsafe.Add(a, _consts[27]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(j)
	k = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128416
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	g = Fn22911(m, 82510416)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128417
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	F = Fn25510(m, 82509136)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn22907(m, F, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128418
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	h = Fn22911(m, 82509392)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128419
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	J = *(*int32)(unsafe.Add(a, _consts[155]))
	Fn413(m, h, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	L = *(*int32)(unsafe.Add(a, _consts[26]))
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	O = base.I32_div_s(d-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(l)
	n = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128420
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	P = *(*int32)(unsafe.Add(a, _consts[156]))
	Q = Fn11342(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[26]))
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	V = base.I32_div_s(d-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128421
	o = Fn409(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128422
	Fn425(m, g, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = 0
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128423
	p = Fn409(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128424
	ac = *(*int32)(unsafe.Add(a, _consts[159]))
	Fn419(m, e, ac, p)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		m.G0 = b + 48
		return e
	}
a:
	return 0
}
func Fn11628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, s, b, t, u, v, w, x, y, c, z, A, B, f, C, d int32
	var k, D, E, F, G, H, l, I, J, K, n, g, L, o, N, p int32
	var O, h, P, q, Q, i, R, S, T, U, V, W int32
	var e, r int64
	j = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 548342769647624
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if l2 == j {
		c = j
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-6021) < 8 {
		c = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127672
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127673
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if base.B2i32(uint32(B+-6635) < 2) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	d = l3
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127674
	k = Fn10760(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127675
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127676
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+192))
	m.T0[G].(func(*base.Module, int32, int32))(m, c, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127677
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != 0 {
		goto g
	}
	n = 0
h:
	if n == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127678
	g = Fn22911(m, 82975344)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127680
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	o = Fn10764(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127681
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	p = Fn5765(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127682
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	h = Fn22911(m, 82977928)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127683
	q = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	Fn10762(m, h, c, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127684
	Fn10707(m, g, o, p, d, h, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127685
	Fn10761(m, l1, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127686
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	T = Fn8460(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return T
e:
	f = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127673
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	d = f
	goto f
g:
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	n = base.B2i32(uint32(K+-6021) < 8)
	goto h
}
func Fn12166(m *base.Module, l0 int32, l1 int32) int32 {
	q := m.M
	var a, h, b, i, c, j, k, d, l, n, o, e, f, g, p int32
	a = *(*int32)(unsafe.Add(q, uint32(l1)+16))
	h = -28
	b = -2
	i = -4
	c = -10
	j = -6
	k = -70
	d = -142
	l = -8
	n = -88
	o = -42
	e = -12
	f = -14
	g = -22
	p = -20
	return base.B2i32(uint32(a+-1415) < 6894) & base.B2i32(uint32(a+-1432) < 4294967291) & (base.B2i32(uint32(a+-1462) < uint32(h)) & base.B2i32(uint32(a+-1839) < 4294966921)) & (base.B2i32(uint32(a+-1843) < uint32(b)) & base.B2i32(uint32(a+-2051) < uint32(b))) & (base.B2i32(uint32(a+-2183) < 4294967166) & base.B2i32(uint32(a+-3705) < 4294965776)) & (base.B2i32(uint32(a+-3769) < 4294967234) & base.B2i32(uint32(a+-4049) < 4294967018)) & (base.B2i32(uint32(a+-4359) < 4294966988) & base.B2i32(uint32(a+-4381) < uint32(i))) & (base.B2i32(uint32(a+-4579) < 4294967100) & base.B2i32(uint32(a+-4591) < uint32(c))) & (base.B2i32(uint32(a+-4601) < uint32(j)) & base.B2i32(uint32(a+-4605) < uint32(b))) & (base.B2i32(uint32(a+-4647) < 4294967256) & base.B2i32(uint32(a+-4719) < uint32(k))) & (base.B2i32(uint32(a+-4865) < uint32(d)) & base.B2i32(uint32(a+-4875) < uint32(l))) & (base.B2i32(uint32(a+-5019) < uint32(d)) & base.B2i32(uint32(a+-5109) < uint32(n))) & (base.B2i32(uint32(a+-5607) < 4294966800) & base.B2i32(uint32(a+-5689) < 4294967216)) & (base.B2i32(uint32(a+-5703) < uint32(l)) & base.B2i32(uint32(a+-5711) < uint32(b))) & base.B2i32(uint32(a&-9+-5717) < uint32(b)) & (base.B2i32(uint32(a+-5771) < uint32(o)) & base.B2i32(uint32(a+-6061) < 4294967090)) & (base.B2i32(uint32(a+-6529) < 4294966832) & base.B2i32(uint32(a+-6763) < 4294967064)) & (base.B2i32(uint32(a+-6819) < 4294967246) & base.B2i32(uint32(a+-6835) < uint32(e))) & (base.B2i32(uint32(a+-6857) < 4294967278) & base.B2i32(uint32(a+-6873) < uint32(f))) & (base.B2i32(uint32(a+-6901) < uint32(g)) & base.B2i32(uint32(a+-6915) < uint32(c))) & (base.B2i32(uint32(a+-6925) < uint32(b)) & base.B2i32(uint32(a+-6955) < uint32(h))) & (base.B2i32(uint32(a+-7069) < uint32(k)) & base.B2i32(uint32(a+-7073) < uint32(b))) & (base.B2i32(uint32(a+-7191) < 4294967180) & base.B2i32(uint32(a+-7203) < uint32(c))) & (base.B2i32(uint32(a+-7221) < 4294967280) & base.B2i32(uint32(a+-7247) < 4294967272)) & (base.B2i32(uint32(a+-7341) < 4294967204) & base.B2i32(uint32(a+-7363) < uint32(p))) & (base.B2i32(uint32(a+-7377) < uint32(e)) & base.B2i32(uint32(a+-7391) < uint32(i))) & (base.B2i32(uint32(a+-7403) < uint32(c)) & base.B2i32(uint32(a+-7431) < 4294967270)) & (base.B2i32(uint32(a+-7447) < uint32(c)) & base.B2i32(uint32(a+-7455) < uint32(j))) & (base.B2i32(uint32(a+-7483) < uint32(g)) & base.B2i32(uint32(a+-7627) < uint32(d))) & (base.B2i32(uint32(a+-7641) < uint32(e)) & base.B2i32(uint32(a+-7707) < uint32(o))) & (base.B2i32(uint32(a+-7717) < uint32(b)) & base.B2i32(uint32(a+-7741) < uint32(g))) & (base.B2i32(uint32(a+-7797) < uint32(p)) & base.B2i32(uint32(a+-7813) < uint32(f))) & (base.B2i32(uint32(a+-7817) < uint32(b)) & base.B2i32(uint32(a+-7833) < uint32(f))) & (base.B2i32(uint32(a+-8039) < uint32(n)) & base.B2i32(uint32(a+-8043) < uint32(b))) & base.B2i32(uint32(a+-8307) < 4294967034)
}
func Fn12317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, w, b, x, j, f, y, z, k, A, B, C, l, D, E, F int32
	var d, n, c, G, H, o, I, J, K, p, L, h, N, O, q, P int32
	var Q, R, r, S, T, U, e, s, g, V, W, t, X, Y, Z, u int32
	var aa, ab, ac, v, ad, ae int32
	_, _, _ = z, H, W
	i = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93565
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	j = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93566
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	f = Fn17681(m, l1, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		d = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93567
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+100))
	l = m.T0[C].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93568
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	E = Fn12312(m, l0, k, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93569
	n = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	c = Fn17681(m, l1, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93570
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+100))
	p = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93572
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if d == 0 {
		goto b
	}
	h = Fn12312(m, d, o, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93573
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	q = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+100))
	r = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93575
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if h == 0 {
		goto b
	}
	T = Fn12312(m, h, q, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93576
	s = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	g = Fn17681(m, l1, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g == 0 {
		v = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93577
	W = 0
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+100))
	u = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93579
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if e == 0 {
		goto b
	}
	ab = Fn12312(m, e, t, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = ab
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 48
	return v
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
	return 0
}
func Fn12682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, b, D, n, E, F, j, d, G, H, I, f, J, o, K int32
	var e, p, L, N, g, q, O, P, h, Q, R, S, T, U, k, V int32
	var W, X, Y int32
	var r int64
	var s, t, u, c, Z, v, aa, i, w, x, l, y, z, A float64
	_ = B
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 791077141348356
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	n = Fn22911(m, 83221928)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184188
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	Fn15926(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184190
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	d = Fn3477(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184191
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184192
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H < I {
		goto f
	}
	s = float64(0)
	z = s
	A = s
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 184200
	k = Fn22911(m, 83101624)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184201
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn13485(m, k, A, z)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = X
		m.G0 = b + 32
		return k
	}
a:
	return 0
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
f:
	t = float64(0)
	u = t
	c = t
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184193
	f = Fn3478(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184195
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	e = *(*int32)(unsafe.Add(a, uint32(o+K<<3)+16))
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
		g = f
		q = o
		goto i
	}
c:
	p = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	g = p
	q = N
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184196
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(q+O<<3)+152))
	h = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184198
	Z = *(*float64)(unsafe.Add(a, uint32(h)+16))
	R = Fn12683(m, l0, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184199
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	v = float64(8)
	aa = *(*float64)(unsafe.Add(a, uint32(h)+8))
	i = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_s(R), v), v), float64(2)), aa)
	if base.F64_ne(c, c) != 0 {
		x = c
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto d
	}
	l = i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184192
	y = base.F64_add(u, Z)
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if T < U {
		u = y
		c = l
		goto h
	}
	z = y
	A = l
	goto g
e:
	l = x
	goto j
d:
	if base.F64_ge(c, i) != 0 {
		goto k
	}
	w = i
l:
	x = w
	goto e
k:
	w = c
	goto l
}
func Fn13067(m *base.Module) {
	a := m.M
	var i, j, b, k, d, l, n, o, p, e, q, r, s, t, f, u int32
	var v, w, x, g, y, z, A, B, c, C, D, E, F, G, H, I int32
	var J, K, L, N, O, h, P, Q, R, S int32
	_, _ = i, L
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161817
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = Fn22911(m, 83082208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161818
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[168]))
	o = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn13064(m, d, 2048, 1854, 434, 67, 1536, n, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161819
	e = Fn22911(m, 83082208)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161820
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = *(*int32)(unsafe.Add(a, _consts[168]))
	s = *(*int32)(unsafe.Add(a, _consts[171]))
	Fn13064(m, e, 2048, 1854, 434, 67, 1536, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161821
	f = Fn22911(m, 83082208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161822
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[168]))
	w = *(*int32)(unsafe.Add(a, _consts[173]))
	Fn13064(m, f, 2048, 1854, 434, 67, 1536, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161823
	g = Fn22911(m, 83082208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	z = *(*int32)(unsafe.Add(a, _consts[168]))
	A = *(*int32)(unsafe.Add(a, _consts[175]))
	Fn13064(m, g, 2048, 1854, 434, 67, 1536, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161825
	c = Fn22911(m, 83082464)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161826
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	D = *(*int32)(unsafe.Add(a, _consts[177]))
	E = Fn1709(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = base.I32_rem_s(E, int32(3))
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161827
	H = *(*int32)(unsafe.Add(a, _consts[178]))
	I = Fn1709(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I&3 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	L = 0
	*(*int32)(unsafe.Add(a, _consts[179])) = c
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	O = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	m.G0 = b + 32
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161828
	h = Fn22911(m, 82587408)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161829
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Q = *(*int32)(unsafe.Add(a, _consts[180]))
	Fn1605(m, h, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161830
	Fn22925(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13302(m *base.Module, l0 int32) {
	a := m.M
	var n, t, b, u, f, v, g, d, w, x, y, z, o, A, p, h int32
	var B, C, D, q, E, i, c, F, G, H, e, I, J, K, L, r int32
	var N, s, j, O, P, Q, k, R, S, T, U, V, l, W, X, Y int32
	var Z int32
	n = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 463560115224578
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	f = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == n {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if v < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107933
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn3618(m, g, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107935
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-5559) {
		p = d
		goto d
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
d:
	h = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107937
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[181]))
	C = Fn1714(m, h, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if C == q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107938
	Fn13300(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107943
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	c = Fn3477(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107944
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107945
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(G < H) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107946
	e = Fn3478(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107948
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if 4294967293 < uint32(L+-5559) {
		s = e
		goto h
	}
	r = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	s = r
h:
	j = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107950
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[181]))
	P = Fn1714(m, j, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 107951
	k = Fn22911(m, 82587408)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107952
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1610(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107953
	Fn22925(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107939
	l = Fn22911(m, 82587408)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107940
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	X = *(*int32)(unsafe.Add(a, _consts[182]))
	Fn1605(m, l, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107941
	Fn22925(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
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
a:
	return
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return
}
func Fn13644(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, f, x, k, l, y, n, h, d, z, A, B, o int32
	var g, C, p, D, E, F, G, H, c, i, I, q, r, J, j, K int32
	var e, s, L, N, O, P, Q int32
	var t int64
	var R, S, T, U, V, W, X, Y float64
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 399075476242437
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	f = Fn22911(m, 83044768)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92918
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	Fn12146(m, f, l, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92920
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == n {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92921
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92922
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(A < B) == 0 {
		goto d
	}
	o = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92923
	g = Fn3478(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	p = 0
	if g == p {
		c = p
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967293 < uint32(F+-6267) {
		c = g
		goto c
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
c:
	if o&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92925
	i = Fn22907(m, 82492040, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92926
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if c == 0 {
		goto b
	}
	q = (i + 19) & -8
	R = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(q))) = R
	S = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = S
	r = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92927
	Fn12147(m, f, i, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92928
	j = Fn22907(m, 82492040, 6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if c == 0 {
		goto b
	}
	e = (j + 19) & -8
	T = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(e))) = T
	U = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = U
	V = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = V
	W = *(*float64)(unsafe.Add(a, uint32(c)+48))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = W
	X = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = X
	Y = *(*float64)(unsafe.Add(a, uint32(c)+64))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92930
	s = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	Fn12147(m, f, j, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92922
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if N < O {
		o = 1
		goto e
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 48
	return f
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
func Fn13715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, s, t, u, c, v, w, x, y, d, z, A, B int32
	var f, C, D, E, F, G, H, I, J, e, K, L, N, O, i, P int32
	var j, k, Q, R, S, l, T, g, U, h, V, W, X, Y int32
	var Z, n, aa, o float64
	_ = D
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 174268
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174269
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+164))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174271
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	d = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174272
	Z = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	n = float64(1)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	f = Fn13716(m, Z, n, n, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174274
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 800594788876289
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+120))
	m.T0[H].(func(*base.Module, int32, int32))(m, l1, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174276
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+148))
	m.T0[N].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174277
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	i = Fn12395(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = i
	k = 174278
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+192))
	l = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174280
	aa = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	o = float64(1)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	h = Fn13717(m, aa, o, o, g, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174282
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	Fn13718(m, h, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 48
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = d
	k = 174279
	goto e
}
func Fn14187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, B, b, s, h, C, i, D, E, F, G, H, d, I, j, J int32
	var k, K, l, L, t, n, N, O, P, e, Q, f, R, u, v, S int32
	var T, U, o, V, p, W, q, X, Y, w, Z int32
	var c, g, x, y, r, z float64
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 440491845877763
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == A {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if C != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102562
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if D == 0 {
		w = s
		goto f
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 102563
	Fn14185(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102564
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102565
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+184))
	d = m.T0[H].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102567
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	c = Fn14113(m, j, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102569
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	g = Fn14113(m, k, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		y = c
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
	r = g
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102571
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	z = Fn14116(m, l, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102572
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == t {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+44))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, _consts[185]))
	if N != P {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102573
	e = Fn22911(m, 83039216)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102574
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = r
	u = e
	v = 102575
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+192))
	o = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l1, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102580
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	Fn14106(m, p, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102582
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	Fn14106(m, q, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = Y
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = w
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
a:
	return
d:
	r = y
	goto g
c:
	if base.F64_ge(c, g) != 0 {
		goto j
	}
	x = g
k:
	y = x
	goto d
j:
	x = c
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102576
	f = Fn22911(m, 83039216)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 102577
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = z
	u = f
	v = 102578
	goto i
}
func Fn14363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, v, b, w, k, e, x, y, z, q, r, A, l, c, B, f int32
	var C, D, E, n, F, G, H, g, I, s, J, K, L, t, N, h int32
	var u, O, o, P, i, Q, R, j, S, T, U, V, W, X, Y, Z int32
	var aa, d, ab, ac int32
	_, _ = T, V
	p = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if l2 == p {
		d = p
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100625
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto d
	}
	e = Fn3383(m, k, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100626
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if base.B2i32(uint32(q+-809) < 3091)&base.B2i32(uint32(q+-3896) < 4294964241) != 0 {
		l = e
		goto e
	}
	r = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	l = r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100627
	c = Fn2179(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100628
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100629
	f = Fn1732(m, c, 58)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == -1 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100630
	D = Fn1706(m, c, 0, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = D
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100631
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+128))
	g = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100632
	if g == s {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if uint32(L+-1) < 2 {
		h = g
		goto g
	}
	t = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	h = t
g:
	if f == -1 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100633
	u = Fn1703(m, c, f+1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100634
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	o = Fn14505(m, l0, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if o == 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100635
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	i = Fn22911(m, 82569200)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1584(m, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100637
	j = Fn1572(m, i, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100638
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100639
	T = Fn1586(m, j, 58)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100640
	V = Fn1572(m, j, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100641
	X = Fn1573(m, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return d
d:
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100642
	Z = Fn14505(m, l0, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
	goto b
}
func Fn14795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, x, b, y, j, r, k, z, A, B, c, C, s, D, E, e int32
	var f, F, G, H, I, t, J, l, n, K, d, L, N, O, u, g int32
	var P, Q, R, S, T, U, o, p, V, W, h, X, Y, i, Z, aa int32
	var v, ab, ac int32
	var w int64
	q = 0
	x = m.G0
	b = x - 64
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 565037307527174
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 457280873037825
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 4
	k = Fn3712(m, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131560
	if k == A {
		goto b
	}
	c = Fn3477(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131561
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131562
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(D < E) == 0 {
		v = s
		goto d
	}
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131563
	f = Fn3478(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131565
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if 4294967293 < uint32(I+-6249) {
		l = f
		goto f
	}
	t = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	l = t
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131566
	n = Fn14743(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131568
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if n == 0 {
		goto b
	}
	d = Fn3477(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131569
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131570
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(N < O) == 0 {
		i = e
		goto g
	}
	u = e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131571
	g = Fn3478(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131572
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g != 0 {
		goto i
	}
	o = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131574
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if p == 0 {
		goto b
	}
	V = Fn14740(m, p, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131570
	if V == l1 {
		goto j
	}
	h = u
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X < Y {
		u = h
		goto h
	}
	i = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131562
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z < aa {
		e = i
		goto e
	}
	v = i
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 64
	return v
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
i:
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if 4294967293 < uint32(S+-6041) {
		o = g
		goto c
	}
	T = Fn25607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = T
	goto c
j:
	h = l
	goto k
}
func Fn14816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, w, b, x, h, l, y, d, z, n, o, A, B, C, p, D int32
	var i, E, F, G, c, H, I, J, K, L, N, O, P, Q, e, R int32
	var S, T, U, q, V, f, W, r, s, X, t, j, Y, Z, k, aa int32
	var ab, ac, u, g, ad, ae int32
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 611693537263618
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	l = Fn2054(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142423
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if h == 0 {
		goto b
	}
	d = Fn3383(m, h, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142424
	o = 1
	if d == n {
		g = o
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-862) < 26 {
		i = d
		goto f
	}
	p = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p == 0 {
		g = o
		goto c
	}
	i = p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142425
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+224))
	c = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 142426
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142427
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+108))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	g = 1
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return g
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
i:
	g = 0
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142428
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+104))
	e = m.T0[Q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142430
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+32))
	if U == 83717680 {
		f = e
		goto j
	}
	q = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	f = q
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142431
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W <= 0 {
		goto d
	}
	r = (f + 15) & -4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142432
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if X <= 1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if l3 != s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142434
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	Y = Fn14818(m, j, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
k:
	if l2 != t {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142436
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	aa = Fn14818(m, k, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
l:
	u = 0
m:
	if base.B2i32(l3 < s)|base.B2i32(t < l2)|u != 0 {
		goto g
	}
	goto i
e:
	u = 1
	goto m
d:
	Fn22930(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, r, b, s, c, t, u, v, d, w, x, y, z, l, A, B int32
	var C, D, e, E, F, G, H, I, f, J, n, K, L, N, O, g int32
	var P, o, Q, R, S, T, h, U, i, j, p, V, W, X, Y, Z int32
	var aa, ab int32
	var q float64
	k = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99909
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99910
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+164))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99912
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+96))
	l = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99914
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if c == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+184))
	e = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99915
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+192))
	f = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99917
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if e == 0 {
		goto b
	}
	n = Fn12321(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99919
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+192))
	g = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99920
	o = Fn12180(m, float64(0))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99922
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if g == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+192))
	h = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99923
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99925
	if j == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	p = Fn15064(m, j, q, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99927
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if h == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+120))
	m.T0[Y].(func(*base.Module, int32, int32))(m, h, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 32
	return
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
}
func Fn15317(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var z, A, b, B, f, C, D, g, E, d, i, j, h, F, r, G int32
	var H, I, k, J, s, c, K, e, l, t, L, u, N, v, O, w int32
	var x, P, n, Q, R, o, y, S, p, T, U int32
	var q int64
	z = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 587087669624839
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	f = Fn22911(m, 83110224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136693
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn13628(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136694
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		p = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if E < 1 {
		p = f
		goto c
	}
	d = f
	i = 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136696
	if j == 0 {
		goto b
	}
	h = Fn24721(m, j, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136697
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h != 0 {
		goto e
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136698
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
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 48
	return p
f:
	p = o
	goto c
e:
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if base.B2i32(I&-2 == 5414) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136698
	c = h
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if K < 4 {
		o = d
		goto i
	}
	e = 0
	l = d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136699
	t = Fn15318(m, c, e, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136700
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = Fn15318(m, c, e+1, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136701
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	v = Fn15318(m, c, e+2, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136702
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	w = e + 3
	x = Fn15318(m, c, w, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136704
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	if l == 0 {
		goto b
	}
	n = Fn13630(m, l, t, u, v, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136698
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e+6 < R {
		e = w
		l = n
		goto j
	}
	o = n
i:
	y = i + 1
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if y < S {
		d = o
		i = y
		goto d
	}
	goto f
g:
	k = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136698
	if k == s {
		goto b
	}
	c = k
	goto h
}
func Fn15971(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, z, e, f, A, d, B, C, D, p, E, g, F, G int32
	var H, I, h, J, i, K, j, L, q, N, O, r, s, c, P, k int32
	var Q, R, l, S, T, n, U, V, W, X, t, o, Y, u, Z, aa int32
	var v, ab, ac int32
	var w int64
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 579403973132293
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == x {
		goto b
	}
	f = Fn15759(m, e, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134904
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134906
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(D+-1) < 2 {
		g = d
		goto c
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
	g = p
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134907
	F = *(*int32)(unsafe.Add(a, _consts[87]))
	G = Fn1714(m, g, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto d
	}
	I = 0
	h = *(*int32)(unsafe.Add(a, _consts[186]))
	if h == I {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134918
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	t = h
f:
	o = Fn5061(m, t, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134920
	if o == u {
		goto b
	}
	Z = Fn5022(m, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		v = 0
		goto g
	}
d:
	v = 1
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 48
	return v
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134908
	J = *(*int32)(unsafe.Add(a, _consts[187]))
	i = Fn5116(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134909
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	j = Fn5127(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	q = Fn5133(m, i, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134911
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	O = *(*int32)(unsafe.Add(a, _consts[188]))
	r = 0
	s = -1
	c = Fn5102(m, O, r, q, r, s, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134912
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	k = Fn5114(m, 60)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134913
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	Fn5103(m, i, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134914
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	S = *(*int32)(unsafe.Add(a, _consts[189]))
	T = *(*int32)(unsafe.Add(a, _consts[190]))
	n = Fn5117(m, S, T, 1, 2, l, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134915
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	Fn5103(m, k, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134916
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn5103(m, n, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134918
	if c == X {
		goto b
	}
	t = c
	goto f
}
func Fn16044(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, u, h, e, v, w, x, y, c, z, i int32
	var A, B, C, D, E, F, G, H, f, I, J, K, L, N, j, k int32
	var O, l, g, n, P, Q, R, S, o, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af int32
	var p int64
	_, _ = q, W
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 524634550173700
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	d = Fn22911(m, 82646704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122152
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn3419(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122154
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	e = Fn5579(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122156
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+224))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122157
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122158
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+108))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122159
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+104))
	f = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122160
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122161
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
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
	return 0
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return d
f:
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if base.B2i32(uint32(N+-4977) < 2) == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	g = f
	n = j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122162
	P = Fn5544(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n != P {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122163
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	R = Fn16033(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122164
	o = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	T = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if T&1 != 0 {
		goto j
	}
	Fn5900(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
j:
	V = *(*int32)(unsafe.Add(a, _consts[191]))
	if o == V {
		goto d
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122166
	if d == 0 {
		goto b
	}
	W = Fn3413(m, d, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122158
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+108))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto e
	}
	goto c
g:
	k = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122161
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if k == 0 {
		goto b
	}
	g = k
	n = l
	goto h
}
func Fn16137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, z, k, A, c, g, d, B, l, n, C, D, o, e int32
	var h, i, E, F, p, q, G, r, s, t, f, H, I int32
	var j int64
	var u, J, K, L, N, v, w, O float64
	_ = x
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 779622463569926
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	k = *(*int32)(unsafe.Add(a, _consts[192]))
	if k&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[192])) = k | 1
	Fn16080(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181521
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181522
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181524
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto a
	}
	d = Fn16144(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181525
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181526
	u = Fn16145(m, c, n, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if D == o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181527
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181528
	J = *(*float64)(unsafe.Add(a, uint32(e)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h == 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(h)+16))
	v = base.F64_sub(J, K)
f:
	w = base.F64_abs(v)
	if c == d {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181531
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181532
	E = Fn16144(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == E {
		goto h
	}
	if base.F64_gt(u, float64(1.5)) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181533
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	O = Fn16145(m, d, q, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if base.F64_gt(O, float64(1.5)) != 0 {
		f = 1
		goto c
	}
i:
	f = 3
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 48
	return f
b:
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181529
	if e == 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181530
	if i == 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(i)+8))
	v = base.F64_sub(L, N)
	goto f
g:
	if base.F64_le(w, float64(1.5)) != 0 {
		goto j
	}
	s = 2
k:
	if base.F64_gt(u, float64(1.5)) != 0 {
		goto l
	}
	t = 4
m:
	f = t
	goto c
h:
	if base.F64_gt(w, float64(1.5)) != 0 {
		goto n
	}
	r = 4
o:
	f = r
	goto c
n:
	r = 2
	goto o
j:
	s = 0
	goto k
l:
	t = s
	goto m
}
func Fn16997(m *base.Module, l0 int32) {
	a := m.M
	var w, x, b, y, e, z, A, r, B, f, d, C, D, E, c, g int32
	var s, h, F, i, j, G, k, H, t, I, J, l, u, n, K, o int32
	var L, p, q, N, v, O, P, Q, R int32
	_ = C
	w = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 642814870290434
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 642149150359553
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if e == w {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if A == z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149668
	r = Fn16986(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149669
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149671
	d = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[193]))
	E = *(*int32)(unsafe.Add(a, _consts[194]))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if base.B2i32(d == D)|base.B2i32(d == E) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149672
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149674
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if g == 0 {
		goto a
	}
	h = Fn16998(m, g, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149676
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	j = Fn16991(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149677
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn16991(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149679
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto a
	}
	t = Fn15501(m, k, base.F64_convert_i32_s(r))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149681
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if j == 0 {
		goto a
	}
	Fn15496(m, j, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 48
	return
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
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149682
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149684
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if l == 0 {
		goto a
	}
	n = Fn16999(m, l, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149685
	o = Fn16991(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149687
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto a
	}
	q = Fn16991(m, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149689
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto a
	}
	v = Fn15501(m, q, base.F64_convert_i32_s(r))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149691
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if o == 0 {
		goto a
	}
	Fn15496(m, o, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn17278(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, x, b, y, z, g, A, c, B, C, D, l, e, n, d, h int32
	var E, r, F, G, H, I, J, f, K, L, N, O, P, Q, R, s int32
	var S, t, T, u, U, i, o, j, V, W, v, X, p, w, Y, Z int32
	var q, aa, ab, ac int32
	_ = V
	k = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 648759105028100
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if l0 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151052
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = Fn22907(m, 82492552, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151053
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82646704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151054
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D < 1 {
		p = k
		w = 0
		goto e
	}
	l = 0
	e = l
	n = l
	d = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151055
	h = Fn3618(m, l0, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151056
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	r = 0
	if h == r {
		f = r
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if 4294967247 < uint32(H+-6457) {
		f = h
		goto c
	}
	I = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151057
	K = Fn17238(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto g
	}
	if f == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if 4294967293 < uint32(P+-6453) {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151058
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Q = Fn17279(m, l0, c, n, g, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151059
	s = Fn2054(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151061
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if c == 0 {
		goto b
	}
	i = Q + e
	o = s
	j = 0
d:
	V = Fn3413(m, c, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = d + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v < X {
		e = i
		n = j
		d = v
		goto f
	}
	p = i
	w = j
e:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 151068
	Y = Fn17279(m, l0, c, w, g, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151069
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	q = Fn22911(m, 83268024)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Y + p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return q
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151065
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn2054(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151067
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if c == 0 {
		goto b
	}
	i = e
	o = u
	j = 1
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151062
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn2054(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151064
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if c != 0 {
		i = e
		o = t
		j = n
		goto d
	}
	goto b
	goto b
}
func Fn17306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, b, A, e, f, B, k, C, c, D, E, F, g, l, G int32
	var n, H, o, p, d, I, q, r, J, h, K, i, s, L, j, N int32
	var t, O, u, v, P, w, Q, R, S, T int32
	var x int64
	var U, V, W float64
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 650618825867269
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == y {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151486
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	U = Fn15477(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151487
	k = Fn12062(m, U)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151489
	if l1 == 0 {
		goto b
	}
	c = Fn16962(m, l1, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151490
	E = Fn17303(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151491
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	l = Fn17304(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151493
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if g == H {
		goto b
	}
	p = 0
	d = Fn18014(m, g, l, o, p, n, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151494
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151495
	r = Fn13004(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151497
	h = Fn16958(m, d, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151498
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	s = Fn13004(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151500
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	if i == 0 {
		goto b
	}
	j = Fn16975(m, i, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151502
	if j == t {
		goto b
	}
	V = Fn15477(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151503
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	if h == u {
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	v = Fn12063(m, base.F64_add(V, base.F64_mul(W, float64(-0.5))))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151506
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	w = Fn16962(m, c, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	Fn16971(m, d, w, 0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn18617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32) int32 {
	a := m.M
	var ag, ah, b, ai, aj, y, q, i, d, ak, z, al, A, r, s, B int32
	var am, an int32
	var C int64
	var D, e, E, f, t, F, G, H, I, J, K, c, ao, ap, aq, ar float64
	var g, as, L, N, O, u, j, k, P, Q, R, S, v, h, T, l float64
	var at, U, n, o, V, au, W, X, av, Y, Z, aa, ab, aw, w, p float64
	var ac, ax, ad, ae, x, af float64
	_ = ag
	ag = 0
	ah = m.G0
	b = ah - 32
	m.G0 = b
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 746813208395780
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	D = math.Float64frombits(uint64(0x7ff0000000000000))
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	e = base.F64_abs(l4)
	if base.F64_eq(e, D) != 0 {
		c = D
		goto a
	}
	E = math.Float64frombits(uint64(0x7ff0000000000000))
	f = base.F64_abs(l5)
	if base.F64_eq(f, E) != 0 {
		c = E
		goto a
	}
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	t = f
e:
	if base.F64_gt(t, float64(3.273390607896142e+150)) != 0 {
		goto f
	}
	if base.F64_lt(t, float64(3.054936363499605e-151)) == 0 {
		goto g
	}
	F = float64(4.149515568880993e+180)
	G = base.F64_mul(e, F)
	H = base.F64_mul(f, F)
	c = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(G, G), base.F64_mul(H, H))), float64(2.409919865102884e-181))
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173882
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173883
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	if l0 == 0 {
		goto b
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 173884
	if l3 == 0 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	ar = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173885
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	if l1 == 0 {
		goto b
	}
	y = 0
	g = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	as = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = base.F64_add(base.F64_sub(g, as), float64(-30))
	if base.F64_le(L, base.F64_add(g, float64(30))) == y {
		B = y
		goto h
	}
	N = float64(0.5)
	O = base.F64_add(aq, base.F64_mul(ap, N))
	u = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	j = base.F64_div(l5, c)
	k = base.F64_div(l4, c)
	P = base.F64_add(ao, base.F64_mul(ar, N))
	Q = base.F64_add(base.F64_mul(k, base.F64_sub(P, g)), base.F64_mul(j, base.F64_sub(O, u)))
	R = base.F64_add(u, base.F64_mul(j, Q))
	S = base.F64_add(g, base.F64_mul(k, Q))
	q = 0
	v = float64(1.7976931348623157e+308)
	h = u
	T = g
	l = L
i:
	at = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	U = base.F64_add(base.F64_sub(h, at), float64(-30))
	if base.F64_le(U, base.F64_add(h, float64(30))) == 0 {
		s = q
		ad = v
		ae = h
		x = T
		goto j
	}
	i = q
	n = U
	o = v
	V = h
k:
	au = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	W = float64(0.5)
	X = base.F64_add(base.F64_sub(P, base.F64_add(S, S)), base.F64_add(l, base.F64_mul(au, W)))
	av = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	Y = base.F64_add(base.F64_sub(O, base.F64_add(R, R)), base.F64_add(n, base.F64_mul(av, W)))
	Z = base.F64_abs(base.F64_sub(base.F64_mul(k, Y), base.F64_mul(j, X)))
	aa = base.F64_add(base.F64_abs(base.F64_add(base.F64_mul(k, X), base.F64_mul(j, Y))), base.F64_add(Z, Z))
	if base.F64_ge(aa, o) != 0 {
		r = i
		w = o
		p = V
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173886
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn22911(m, 83102656)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173887
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 173888
	z = Fn18618(m, d, l1, l7, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if z != 0 {
		goto m
	}
	ab = o
n:
	if z != 0 {
		goto o
	}
	A = i
p:
	aw = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	r = A
	w = ab
	p = aw
l:
	ac = base.F64_add(n, float64(2))
	if base.F64_le(ac, base.F64_add(p, float64(30))) != 0 {
		i = r
		n = ac
		o = w
		V = p
		goto k
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	s = r
	ad = w
	ae = p
	x = ax
j:
	af = base.F64_add(l, float64(2))
	if base.F64_le(af, base.F64_add(x, float64(30))) != 0 {
		q = s
		v = ad
		h = ae
		T = x
		l = af
		goto i
	}
	B = s
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 32
	return B
f:
	I = float64(2.409919865102884e-181)
	J = base.F64_mul(e, I)
	K = base.F64_mul(f, I)
	c = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(J, J), base.F64_mul(K, K))), float64(4.149515568880993e+180))
	goto a
d:
	t = e
	goto e
g:
	c = base.F64_sqrt(base.F64_add(base.F64_mul(l4, l4), base.F64_mul(l5, l5)))
	goto a
b:
	Fn22909(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
m:
	ab = aa
	goto n
o:
	A = d
	goto p
}
func Fn19063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, b, A, B, C, D, k, E, F, G, c, l, n, H, d int32
	var I, e, o, p, q, J, r, f, s, K, g, L, t, u, N, v int32
	var h, w, i, O, x, P, Q, R, S, T, U, V, W, X, Y int32
	var j int64
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 725024839303175
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = int32(*(*uint8)(unsafe.Add(a, _consts[196])))
	if B&1 != 0 {
		goto c
	}
	Fn19065(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168809
	Fn18404(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	F = *(*int32)(unsafe.Add(a, _consts[27]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168810
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168812
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if c == 0 {
		goto b
	}
	n = Fn17649(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168813
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	d = Fn19066(m, l, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168814
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168816
	o = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if d == 0 {
		goto b
	}
	q = Fn17974(m, d, o, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168818
	r = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	s = Fn17649(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168819
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	g = Fn19067(m, r, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168821
	if g == t {
		goto b
	}
	u = Fn18016(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168822
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	w = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	i = Fn19064(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	x = Fn17999(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	if h == 0 {
		goto b
	}
	Q = Fn12503(m, h, q, u, v, w, x)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[26]))
		U = *(*int32)(unsafe.Add(a, _consts[27]))
		V = base.I32_div_s(l0-U, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Q
		W = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = W
		X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X
		m.G0 = b + 48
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
func Fn19146(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, e, o, p, h, q, i, r, f, d, s, j, t int32
	var u, c, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, g, Y int32
	var Z, aa, ab, ac, ad, ae int32
	_, _ = W, Y
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 571900665266179
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == k {
		goto c
	}
	o = Fn3474(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 133157
	h = *(*int32)(unsafe.Add(a, _consts[198]))
	if h&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = h | 1
	Fn19142(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133159
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == r {
		goto c
	}
	d = Fn5061(m, f, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 133160
	if d == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133161
	t = Fn5018(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133162
	c = Fn5012(m, d, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133163
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133164
	w = *(*int32)(unsafe.Add(a, _consts[200]))
	x = Fn1952(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133165
	z = *(*int32)(unsafe.Add(a, _consts[201]))
	A = Fn1952(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133166
	C = *(*int32)(unsafe.Add(a, _consts[202]))
	D = Fn1952(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133167
	F = *(*int32)(unsafe.Add(a, _consts[203]))
	G = Fn1952(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133168
	I = *(*int32)(unsafe.Add(a, _consts[204]))
	J = Fn1952(m, c, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133169
	L = *(*int32)(unsafe.Add(a, _consts[205]))
	N = Fn1952(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133170
	P = *(*int32)(unsafe.Add(a, _consts[206]))
	Q = Fn1952(m, c, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133171
	S = *(*int32)(unsafe.Add(a, _consts[207]))
	T = Fn1952(m, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133172
	V = *(*int32)(unsafe.Add(a, _consts[208]))
	W = Fn1952(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 133161
	aa = Fn5018(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto g
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.G0 = b + 32
	return ad
c:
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
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 133174
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	Y = Fn3413(m, g, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn19854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, D, b, n, o, p, c, E, F, q, j, r, f, g, G, H int32
	var I, J, K, d, L, N, O, P, h, Q, s, R, t, e, S, u int32
	var T, v, U, w, V, W, x, X, Y, Z, y, aa, ab, ac, z, A int32
	var k, B, C, ad, l, ae, af int32
	var ag int64
	i = 0
	D = m.G0
	b = D - 208
	m.G0 = b
	n = -1
	o = i
	p = i
	c = i
f:
	if n == 1 {
		f = o
		g = p
		goto g
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 180
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	r = b + 8
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	f = E
	g = b + 184
g:
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 13554
	if l4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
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
	ac = int32(m.ExcTag)
	ag = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ac == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	Fn95(m, x, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 208
	return y
i:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(W)+164))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if f != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 13562
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	X = *(*int32)(unsafe.Add(a, _consts[209]))
	Y = Fn19912(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = Y
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 13555
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+100))
	d = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l4, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 13558
	if d == 0 {
		s = c
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if uint32(P+-1775) < 2 {
		t = d
		e = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	h = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if h != 0 {
		t = h
		e = h
		goto d
	}
	s = h
n:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = s
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 13559
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	u = Fn1925(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 13560
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	v = Fn2181(m, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 13561
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	w = Fn19912(m, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = w
	y = w
	goto c
k:
	z = int32(ag)
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	B = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if C == 0 {
		goto e
	}
	if B == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad == B {
		goto o
	}
	l = 0
p:
	if l != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+204))
		n = l
		o = A
		p = g
		c = ae
		goto f
	}
	Fn95(m, k, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l = C
	goto p
}
func Fn20517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, q, b, r, d, s, t, u, v, c, w, x, h, i, y, z int32
	var j, A, B, C, k, D, l, E, F, G, H, I, J, K, L, e int32
	var N, O, n, P, Q, R, S, T, U, f, V, g, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	var o int64
	_, _ = p, W
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 540835166814212
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	d = Fn22911(m, 83410952)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125924
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l4 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	t = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if t == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125925
	u = Fn25510(m, 82575928)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = Fn22907(m, u, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125926
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if x <= 0 {
		goto b
	}
	h = (l4 + 15) & -4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125927
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	y = Fn20518(m, b, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	A = *(*int32)(unsafe.Add(a, _consts[26]))
	B = *(*int32)(unsafe.Add(a, _consts[27]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(j)
	k = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125928
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if D <= 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125929
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	E = Fn20518(m, b, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	I = *(*int32)(unsafe.Add(a, _consts[27]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	f = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125933
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn20472(m, d, l1, l2, l3, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125935
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto c
	}
	W = Fn4289(m, g, l1, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22930(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125930
	K = Fn25510(m, 82575928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = Fn22907(m, K, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125931
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if O <= 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32((l4+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125932
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	P = Fn20518(m, b, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[26]))
	T = *(*int32)(unsafe.Add(a, _consts[27]))
	U = base.I32_div_s(e-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = P
	f = e
	goto e
f:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[26]))
	aa = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = base.I32_div_s(l0-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d
	goto g
}
func Fn20587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, b, u, h, d, v, w, x, y, c, z, A, B, C, D int32
	var E, F, G, H, e, I, J, K, L, k, N, f, O, g, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, l, i, aa, ab, ac, n, ad int32
	var ae, af int32
	var o, ag, p, ah, q, r, s float64
	j = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 423427940810754
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == j {
		goto b
	}
	d = Fn4076(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98589
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+224))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 98590
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98591
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+108))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	r = float64(0)
f:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l1 == l {
		n = 98595
		s = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98592
	i = Fn22911(m, 82573472)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98593
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1610(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98594
	Fn22925(m, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	ad = Fn12062(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	m.G0 = b + 32
	return ad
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
e:
	o = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98596
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+104))
	e = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98598
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if 4294967275 < uint32(L+-5011) {
		f = e
		goto h
	}
	k = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	f = k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98599
	ag = Fn20505(m, f, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = base.F64_add(o, ag)
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98600
	g = Fn20506(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98602
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+112))
	ah = m.T0[S].(func(*base.Module, int32, int32) float64)(m, g, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 98591
	q = base.F64_add(p, ah)
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+108))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		r = q
		goto f
	}
	o = q
	goto g
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	n = 98603
	s = p
	goto c
	goto d
}
func Fn20767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, o, b, p, q, r, s, t, u, d, v, f, w, c, x, y int32
	var z, A, B, g, C, D, k, E, F, l, G, H, I, J, K, L int32
	var N, O, P, e, Q, R, S, h, T, U, V, n, W, X, Y, i int32
	var Z, aa int32
	_ = U
	j = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77715
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l1 == j {
		d = j
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 1466 {
		d = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77716
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77717
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	v = *(*int32)(unsafe.Add(a, _consts[210]))
	f = Fn15667(m, l3, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77719
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	c = Fn20624(m, d, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77720
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+112))
	g = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77721
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	k = Fn15667(m, l3, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77722
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	F = *(*int32)(unsafe.Add(a, _consts[211]))
	l = Fn15667(m, l3, F, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77723
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+128))
	m.T0[J].(func(*base.Module, int32, int32, int32))(m, c, l, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77724
	L = Fn8460(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = L
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return i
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77726
	e = Fn22911(m, 82569200)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77727
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77728
	S = *(*int32)(unsafe.Add(a, _consts[212]))
	h = Fn1572(m, e, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77730
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	U = Fn1572(m, h, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77731
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	n = Fn1573(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77732
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	X = Fn8458(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77725
	O = Fn8458(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = O
	goto d
}
func Fn21030(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, f, w, g, x, h, i, y, j, z, k int32
	var A, B, C, o, D, E, F, l, G, H, p, I, c, J, K, L int32
	var N, d, O, P, Q, R, S, q, T, U, V, n, W, X, Y, Z int32
	var aa, e, ab, ac int32
	_, _ = L, U
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44881
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	u = Fn20800(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 2 {
		e = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44882
	f = Fn20799(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44884
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = Fn19197(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44885
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44886
	i = Fn21020(m, l0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44888
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = Fn19197(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44889
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44891
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if h == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[213]))
	B = Fn2169(m, h, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		e = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44893
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if k == o {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[213]))
	E = Fn1714(m, k, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		e = l0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44894
	l = Fn20799(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44896
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[214]))
	p = Fn19306(m, l, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44897
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	c = Fn22911(m, 82646704)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44898
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44900
	if c == 0 {
		goto b
	}
	L = Fn3413(m, c, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44902
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+116))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44904
	q = Fn3496(m, d, 2, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44906
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	U = Fn3482(m, c, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44907
	n = Fn22911(m, 83434128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
	aa = base.I32_div_s(n-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	e = n
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return e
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
func Fn21247(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var y, z, b, A, B, C, D, h, E, i, F, l, n, G, j, k int32
	var H, d, I, J, K, o, L, e, N, c, O, f, P, p, Q, q int32
	var R, S, T, U, g, V, r, W, X, Y, Z, aa, ab int32
	var s, t, u, v, w, x float64
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 161936
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = int32(*(*uint8)(unsafe.Add(a, _consts[215])))
	if B&1 != 0 {
		goto g
	}
	Fn18312(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161938
	D = 0
	h = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == D {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = Fn18234(m, h, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161940
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if i == 0 {
		goto b
	}
	n = Fn18001(m, i, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161942
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	k = Fn17680(m, j, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161944
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+176))
	o = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161946
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if k == 0 {
		goto b
	}
	e = Fn18274(m, k, l1, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161947
	c = Fn22911(m, 83102656)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if base.F64_ne(l2, l2) != 0 {
		t = l2
		goto e
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(l4, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), l4), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	u = l4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161948
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161949
	f = Fn22911(m, 83102656)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.F64_ne(l2, l2) != 0 {
		w = l2
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), l2), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(l4, float64(0)) != 0 {
		goto d
	}
	x = l4
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161950
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = l5
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161951
	p = Fn13858(m, c, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161952
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = Fn12025(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161954
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if e == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+192))
	g = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161956
	if g == r {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+120))
	m.T0[Y].(func(*base.Module, int32, int32))(m, g, p)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aa
		m.G0 = b + 32
		return
	}
a:
	return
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
	u = t
	goto h
c:
	if base.F64_le(l2, l4) != 0 {
		goto j
	}
	s = l4
k:
	t = s
	goto e
j:
	s = l2
	goto k
f:
	x = w
	goto i
d:
	if base.F64_ge(l2, l4) != 0 {
		goto l
	}
	v = l4
m:
	w = v
	goto f
l:
	v = l2
	goto m
}
func Fn21604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, F, b, G, H, I, q, J, K, j, L, N, e, r, O, s int32
	var P, Q, R, S, T, U, g, V, W, X, d, Y, Z, aa, k, t int32
	var ab, ac, ad, ae, af, u, v, w, l, ag, ah, ai, x, c, aj, ak int32
	var al, am, an, ao, ap, aq, n, ar, as, at, o, y, au, av, aw, ax int32
	var ay int32
	var h, p, z, A, f, B, C, D, i, az, aA, aB, aC float32
	_, _, _ = E, W, av
	E = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94522
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	H = Fn21533(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94523
	if l1 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94524
b:
	Fn22909(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	av = Fn21517(m, o, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ax
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94536
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94537
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = Fn22911(m, 83469880)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94538
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	ah = 0
	ai = m.G0
	x = 16
	c = ai - x
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 863795232636928
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	ak = Fn21535(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201119
	al = Fn21535(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201120
	am = Fn21535(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201121
	an = Fn21535(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201123
	i = float32(255)
	az = Fn21532(m, base.F32_div(base.F32_convert_i32_s(ak), i))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201124
	aA = Fn21532(m, base.F32_div(base.F32_convert_i32_s(al), i))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201125
	aB = Fn21532(m, base.F32_div(base.F32_convert_i32_s(am), i))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201126
	aC = Fn21532(m, base.F32_div(base.F32_convert_i32_s(an), i))
	a = m.M
	Fn21531(m, l, ah, az, aA, aB, aC)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ao
	m.G0 = c + x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94539
	Fn21596(m, l0, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94540
	Fn21591(m, l0, w, v, u)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94542
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[217]))
	as = Fn21519(m, n, ar)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		o = as
		y = 94544
		goto c
	}
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q+J<<3)+16))
	if uint32(K+-4539) < 4294967294 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	e = l1
	r = q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94525
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 3
	P = *(*int32)(unsafe.Add(a, uint32(r+O<<(uint(s)%32))+100))
	h = m.T0[P].(func(*base.Module, int32) float32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94526
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<(uint(s)%32))+104))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94527
	g = Fn22911(m, 83457880)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94528
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	p = base.F32_convert_i32_s(T)
	W = 0
	X = m.G0
	d = X - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 408640368410624
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	z = float32(1)
	if base.F32_gt(h, z) != 0 {
		goto h
	}
	A = h
i:
	if base.F32_lt(h, float32(0)) != 0 {
		goto j
	}
	f = A
k:
	B = float32(1)
	if base.F32_gt(p, B) != 0 {
		goto l
	}
	C = p
m:
	if base.F32_lt(p, float32(0)) != 0 {
		goto n
	}
	D = C
o:
	Fn21531(m, g, 1, f, f, f, D)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(g)+28)) = f
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94529
	Fn21596(m, l0, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94531
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	t = Fn21524(m, k, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94533
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	ac = *(*int32)(unsafe.Add(a, _consts[218]))
	ad = Fn21519(m, t, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = ad
	y = 94535
	goto c
f:
	j = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94524
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	e = j
	r = N
	goto g
h:
	A = z
	goto i
j:
	f = float32(0)
	goto k
l:
	C = B
	goto m
n:
	D = float32(0)
	goto o
}
func Fn22202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, t, b, u, n, o, v, h, w, x, i, y, z, A, j int32
	var e, B, C, D, E, F, k, l, G, p, f, d, H, I, J, K int32
	var L, g, c, q, N, O, P, Q, R int32
	_ = s
	r = l1
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207302
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = *(*int32)(unsafe.Add(a, _consts[219]))
	if o&n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[219])) = o | 1
	Fn22200(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207304
	h = Fn22911(m, 82645600)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn3393(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	y = *(*int32)(unsafe.Add(a, _consts[26]))
	z = *(*int32)(unsafe.Add(a, _consts[27]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if l3&-5 != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207306
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207307
	j = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	e = Fn22907(m, 82492552, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[26]))
	E = *(*int32)(unsafe.Add(a, _consts[27]))
	F = base.I32_div_s(l0-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	if j < 1 {
		goto b
	}
	k = (e + 15) & -4
	l = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G <= l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	p = l + 1
	if j != p {
		k = k + 4
		l = p
		goto g
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return
a:
	return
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207309
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207310
	f = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	d = Fn22907(m, 82492552, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	K = *(*int32)(unsafe.Add(a, _consts[27]))
	L = base.I32_div_s(l0-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if f < 1 {
		goto b
	}
	g = (d + 15) & -4
	c = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207311
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = c + -1
	if q < 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N <= q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	if f <= c {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207312
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O <= c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
i:
	if c+1 < f {
		g = g + 8
		c = c + 2
		goto h
	}
	goto b
	goto b
}
func Fn22619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, w, i, x, f, y, z, A, c, B, C, D, j int32
	var E, g, F, G, H, o, I, J, K, L, N, O, p, P, Q int32
	var R, S float64
	var h, k, l, T, U, q, V, W, r, X, Y, Z, aa, s, ab, ac float32
	var n, ad, d, e, ae, af, ag, ah float32
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207284
	i = Fn22911(m, 83504256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207286
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	c = m.T0[A].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207287
	if c == 0 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	h = *(*float32)(unsafe.Add(a, uint32(c)+28))
	k = base.F32_neg(h)
	l = float32(0)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	switch C + -1 {
	case 0:
		goto g
	case 1:
		n = k
		goto d
	case 2:
		q = l
		goto e
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	default:
		d = k
		e = l
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207288
	Fn22620(m, i, c, R, e, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = i
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return p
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207289
	j = Fn22911(m, 83504256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207291
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+100))
	o = m.T0[H].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207293
	S = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	ae = *(*float32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = Fn22243(m, J, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 207294
	ag = *(*float32)(unsafe.Add(a, uint32(l0)+48))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = Fn22243(m, L, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn22620(m, j, o, S, base.F32_mul(ae, af), base.F32_mul(ag, ah))
	a = m.M
	O = m.ExcPending
	if O == 0 {
		p = j
		goto p
	}
a:
	return 0
d:
	ad = *(*float32)(unsafe.Add(a, uint32(c)+20))
	d = n
	e = ad
	goto b
o:
	ac = *(*float32)(unsafe.Add(a, uint32(c)+24))
	n = base.F32_mul(base.F32_sub(ac, h), float32(0.5))
	goto d
n:
	aa = *(*float32)(unsafe.Add(a, uint32(c)+20))
	s = float32(0.5)
	ab = *(*float32)(unsafe.Add(a, uint32(c)+24))
	d = base.F32_mul(base.F32_sub(ab, h), s)
	e = base.F32_mul(aa, s)
	goto b
m:
	Z = *(*float32)(unsafe.Add(a, uint32(c)+24))
	d = base.F32_mul(base.F32_sub(Z, h), float32(0.5))
	e = l
	goto b
l:
	Y = *(*float32)(unsafe.Add(a, uint32(c)+20))
	d = float32(0)
	e = base.F32_mul(Y, float32(0.5))
	goto b
k:
	X = *(*float32)(unsafe.Add(a, uint32(c)+20))
	d = float32(0)
	e = X
	goto b
j:
	r = float32(0)
	d = r
	e = r
	goto b
i:
	W = *(*float32)(unsafe.Add(a, uint32(c)+24))
	n = W
	goto d
e:
	V = *(*float32)(unsafe.Add(a, uint32(c)+24))
	d = V
	e = q
	goto b
h:
	U = *(*float32)(unsafe.Add(a, uint32(c)+20))
	q = base.F32_mul(U, float32(0.5))
	goto e
g:
	T = *(*float32)(unsafe.Add(a, uint32(c)+20))
	d = k
	e = base.F32_mul(T, float32(0.5))
	goto b
}
func Fn23152(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d, e int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a < 0 {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(b, _consts[220])))
	if uint32(a) < 1073741824 {
		goto a
	}
	if c&255 != 0 {
		goto a
	}
b:
	return int32(uint32(a^-1)>>30) & 1
a:
	if c&255 != 0 {
		goto c
	}
	d = -2147483648
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d | a
	Fn23157(m, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto e
	}
	return 1
c:
	d = -1073741824
	goto d
e:
	return 0
}
func Fn23490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, w, b, x, j, y, z, A, B, C, D, E, F, G, e, k int32
	var H, l, n, o, I, d, J, K, f, L, g, N, O, P, Q, R int32
	var S, p, q, T, c, U, V, W, X, h, Y, Z, aa, ab, r, ac int32
	var i, ad, s, ae, af int32
	var t, u int64
	_, _, _, _ = v, O, W, aa
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 29609
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	j = *(*int32)(unsafe.Add(a, _consts[221]))
	if j&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[221])) = j | 1
	Fn23481(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29610
	if l0 != 0 {
		goto e
	}
	e = 0
c:
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29611
	k = Fn24357(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29613
	if k < 0 {
		goto g
	}
	l = 8
h:
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	t = base.I64_extend_i32_s(k)
	u = t >> 63
	o = Fn2084(m, t^u-u, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29614
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	d = Fn22911(m, 82569200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29615
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29616
	f = Fn1572(m, d, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29618
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29620
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	O = Fn1572(m, g, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 29621
	Q = Fn1573(m, d)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 32
		return Q
	}
a:
	return 0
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29622
	p = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	q = Fn24180(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29623
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	c = Fn22911(m, 82569200)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29625
	W = Fn1586(m, c, 39)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29626
	h = Fn1572(m, c, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29628
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[223]))
	aa = Fn1572(m, h, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29629
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	r = Fn1573(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29630
	i = Fn24163(m, p, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29632
	if i == s {
		goto b
	}
	Fn22925(m, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn2063(m, 82587664, A+B<<3)
	a = m.M
	if C != z {
		e = 1
		goto c
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = Fn1887(m, 82582520, E+F<<3)
	a = m.M
	e = base.B2i32(G != D)
	goto c
g:
	l = 3400
	goto h
}
func Fn23517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, t, u, d, v, w, x, y, z, A, B int32
	var C, D, g, E, F, G, c, H, I, h, i, J, K, L, N, O int32
	var j, P, Q, R, k, S, T, U, l, n, V, W, X, o, Y, e int32
	var Z, aa, ab, ac int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36599
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	f = *(*int32)(unsafe.Add(a, _consts[221]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[221])) = f | 1
	Fn23481(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36600
	t = Fn25510(m, 82575928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = Fn22907(m, t, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36601
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	x = *(*int32)(unsafe.Add(a, _consts[225]))
	Fn23485(m, x, l3, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36603
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	if l3 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[224]))
	A = Fn3917(m, l3, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if A != 0 {
		goto d
	}
	l = l2
	n = 36614
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	V = Fn23487(m, l1, l)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = X
		m.G0 = b + 32
		return V
	}
a:
	return 0
f:
	Fn22925(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn22930(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36611
	o = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Y = *(*int32)(unsafe.Add(a, _consts[226]))
	e = Fn24163(m, o, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36613
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto f
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36604
	if l2 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36605
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	D = *(*int32)(unsafe.Add(a, _consts[225]))
	g = 1
	Fn23484(m, D, l2, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36606
	F = Fn25510(m, 82571160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = Fn22907(m, F, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36607
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I <= 0 {
		goto g
	}
	h = 15
	i = -4
	J = *(*int32)(unsafe.Add(a, uint32((l2+h)&i)))
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[26]))
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	j = (c + h) & i
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36609
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	P = *(*int32)(unsafe.Add(a, _consts[224]))
	Q = Fn4067(m, l3, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 0
	S = *(*int32)(unsafe.Add(a, _consts[26]))
	T = *(*int32)(unsafe.Add(a, _consts[27]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = c
	n = 36610
	goto e
}
func Fn23568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, v, b, w, j, x, y, k, z, A, B, c, C, D, E, F int32
	var l, e, G, f, g, n, o, p, H, q, I, J, K, r, h, L int32
	var N, O, P, Q, R, S, T, i, U, V, W, X, s, Y, Z, aa int32
	var t, ab, d, ac, ad, ae, af, ag, ah, ai, aj int32
	_ = u
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 36887
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	j = *(*int32)(unsafe.Add(a, _consts[221]))
	if j&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[221])) = j | 1
	Fn23481(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36888
	y = *(*int32)(unsafe.Add(a, _consts[227]))
	k = 1
	Fn23484(m, y, l2, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36889
	A = Fn25510(m, 82575928)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = Fn22907(m, A, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[228]))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, _consts[229]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = F - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if l < 1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (c + 15) & -4
	g = G
	n = l
e:
	o = 4
	p = g + o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	q = n + -1
	if q != 0 {
		f = f + o
		g = p
		n = q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36890
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	I = *(*int32)(unsafe.Add(a, _consts[227]))
	Fn23485(m, I, l3, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 36891
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36892
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K <= 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	h = Fn23496(m, l1, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36894
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36895
	N = *(*int32)(unsafe.Add(a, _consts[228]))
	O = Fn3917(m, l3, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36897
	Q = *(*int32)(unsafe.Add(a, _consts[228]))
	R = Fn4067(m, l3, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = R
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36898
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	U = *(*int32)(unsafe.Add(a, _consts[229]))
	V = Fn3917(m, l3, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36900
	X = *(*int32)(unsafe.Add(a, _consts[229]))
	s = Fn4067(m, l3, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36901
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	Z = Fn24206(m, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		t = 1
		goto j
	}
i:
	t = 0
j:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 36902
	Fn24200(m, h, l1, i, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36903
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = Fn22911(m, 83686488)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 36904
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
		ad = 0
		ae = *(*int32)(unsafe.Add(a, _consts[26]))
		af = *(*int32)(unsafe.Add(a, _consts[27]))
		ag = base.I32_div_s(d-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
		ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, _consts[0])) = ah
		m.G0 = b + 48
		return d
	}
a:
	return 0
f:
	Fn22930(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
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
g:
	T = *(*int32)(unsafe.Add(a, _consts[230]))
	i = T
	goto h
}
func Fn23742(m *base.Module, l0 int32) int64 {
	a := m.M
	var p, q, b, r, s, t, u, v, w, x, h, i, y, c, z, A int32
	var B, C, d, D, E, F, G, j, H, e, I, k, J, K, L, N int32
	var f, O, l, P, Q, R, S, g, T, n, U, V int32
	var W, o int64
	_, _ = B, F
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l0 == p {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if u&-2 == 738 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-2153) < 2 {
		goto f
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32956
	h = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn24180(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32957
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32958
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32959
	B = Fn1586(m, c, 39)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32960
	d = Fn1572(m, c, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32962
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[223]))
	F = Fn1572(m, d, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32963
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn1573(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32964
	e = Fn24163(m, h, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32966
	if e == k {
		goto b
	}
	Fn22925(m, e)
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
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return o
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32969
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if base.B2i32(S&-2 == 738) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32971
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	n = l0
h:
	W = int64(*(*int32)(unsafe.Add(a, uint32(n)+8)))
	o = W
	goto c
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32967
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if base.B2i32(uint32(N+-2153) < 2) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32968
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	l = l0
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	o = base.I64_extend_i32_u(base.B2i32(P != 0))
	goto c
a:
	return 0
i:
	f = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32968
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	l = f
	goto j
g:
	g = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32971
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	n = g
	goto h
}
func Fn23842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, p, b, q, f, g, j, r, s, k, c, t, u, l, v, w int32
	var x, y, z, n, d, A, B, C, e, D, E, F, G, H, I, o int32
	var J, h, K, L, N, O int32
	var P, Q int64
	_, _ = E, H
	i = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37548
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37549
	if l2 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint32(g+-1) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if g == 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37552
f:
	k = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37553
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	c = Fn23762(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37554
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37555
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= 0 {
		goto c
	}
	l = (c + 19) & -8
	P = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37556
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= 1 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37557
	w = Fn23761(m, f, P, Q)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return w
g:
	Fn22925(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37558
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	n = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	d = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37559
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37560
	C = *(*int32)(unsafe.Add(a, _consts[231]))
	e = Fn1572(m, d, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37561
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37562
	E = Fn1626(m, e, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37563
	G = *(*int32)(unsafe.Add(a, _consts[232]))
	H = Fn1572(m, e, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37564
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn1573(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37565
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	h = Fn24163(m, n, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37567
	if h != 0 {
		goto g
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37550
	j = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37551
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn23745(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37552
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s <= 0 {
		goto c
	}
	goto f
a:
	return 0
}
func Fn23922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, y, c, z, d, k, A, l, e, B, C, D, g, E int32
	var h, F, n, G, H, I, o, f, J, K, L, i, N, j, O, p int32
	var P, Q, R, q, r, s, t, u, S, T, U, V, W, X int32
	var v int64
	_, _ = H, Q
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 86169928859652
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if l0 == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20064
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20065
	if l1 < 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= l1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 < k {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if A+k <= l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20066
	l = *(*int32)(unsafe.Add(a, _consts[233]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	e = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20067
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20068
	D = *(*int32)(unsafe.Add(a, _consts[234]))
	g = Fn1572(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20070
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20072
	if h == n {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[235]))
	H = Fn1572(m, h, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 20074
	r = e
	s = 20073
	t = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	u = Fn1573(m, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	T = Fn24163(m, t, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return T
c:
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20075
	o = *(*int32)(unsafe.Add(a, _consts[236]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	f = Fn22911(m, 82569200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20076
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20077
	L = *(*int32)(unsafe.Add(a, _consts[237]))
	i = Fn1572(m, f, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20079
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = Fn1572(m, i, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20081
	if j == p {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[238]))
	Q = Fn1572(m, j, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		q = 20083
		r = f
		s = 20082
		t = o
		goto e
	}
a:
	return 0
}
func Fn24044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, s, t, i, u, f, v, w, j, x, g int32
	var y, z, k, A, h, B, C, D, E, F, G int32
	var d, c, l, H, e float64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34835
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, _consts[239]))
	Fn23967(m, q, l2, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34836
	d = Fn23956(m, l2, 0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34837
	c = Fn23956(m, l2, 1, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto f
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34838
	i = *(*int32)(unsafe.Add(a, _consts[240]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	u = *(*int32)(unsafe.Add(a, _consts[241]))
	f = Fn24163(m, i, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	Fn22925(m, f)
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
	if base.F64_lt(d, float64(0)) == 0 {
		goto b
	}
	if base.F64_ne(c, c) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34841
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34842
	if base.F64_eq(c, base.F64_nearest(c)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34843
	j = *(*int32)(unsafe.Add(a, _consts[240]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	x = *(*int32)(unsafe.Add(a, _consts[241]))
	g = Fn24163(m, j, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	Fn22925(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = float64(1)
	if base.F64_eq(c, float64(0)) != 0 {
		e = l
		goto d
	}
	if base.F64_eq(d, float64(1)) != 0 {
		e = l
		goto d
	}
	if base.F64_ne(d, float64(-1)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34846
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		e = float64(1)
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34847
	H = Fn1564(m, d, c)
	a = m.M
	e = H
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34848
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34849
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34850
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34851
	k = *(*int32)(unsafe.Add(a, _consts[242]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	A = *(*int32)(unsafe.Add(a, _consts[243]))
	h = Fn24163(m, k, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34853
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto c
	}
	Fn22925(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34854
	D = Fn1980(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return D
}
func Fn24179(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, v, w, x, y, z, A, B, h, i, C, c, D int32
	var E, F, d, G, H, I, j, k, J, e, K, l, L, N, O, P int32
	var f, Q, n, R, S, T, U, g, V, o, W, p, X, Y int32
	var q, r int64
	_ = H
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if l0 == s {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if x&-2 == 738 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-2153) < 2 {
		goto f
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30479
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	h = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = Fn24180(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30480
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30481
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30482
	F = *(*int32)(unsafe.Add(a, _consts[244]))
	d = Fn1572(m, c, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30484
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	H = Fn1572(m, d, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30485
	k = Fn1573(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30486
	e = Fn24163(m, h, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30488
	if e == l {
		goto b
	}
	Fn22925(m, e)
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
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
	return p
e:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30491
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if base.B2i32(U&-2 == 738) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30492
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	o = l0
h:
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = W
	goto c
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30489
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if base.B2i32(uint32(P+-2153) < 2) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30490
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	n = l0
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	p = base.B2i32(R != 0)
	goto c
a:
	return 0
i:
	f = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30490
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	n = f
	goto j
g:
	g = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30492
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	o = g
	goto h
}
func Fn24183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, z, i, j, d, A, B, C, k, D int32
	var E, l, n, c, o, F, G, e, H, I, J, p, f, q, K, L int32
	var N, O, P, r, Q, g, R, S, T, s, U, h, V, W, X, Y int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39639
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = int32(*(*uint8)(unsafe.Add(a, _consts[245])))
	if w&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39640
	y = *(*int32)(unsafe.Add(a, _consts[246]))
	Fn24093(m, l2, 0, 1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39641
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39642
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i <= 0 {
		goto e
	}
	j = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-2533) {
		l = d
		n = i
		goto f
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
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = k
	n = E
f:
	c = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 2 {
		e = -1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39645
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	F = Fn24179(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39648
	if c == 0 {
		goto b
	}
	H = Fn3474(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
	if -1 < e {
		f = e
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = J + e
	if p < 0 {
		goto c
	}
	f = p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q <= f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39651
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39652
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn23673(m, l1, base.I64_extend_i32_u(q-f))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39653
	L = Fn3624(m, c, f)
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
j:
	Fn22925(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39657
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	s = *(*int32)(unsafe.Add(a, _consts[247]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	U = *(*int32)(unsafe.Add(a, _consts[248]))
	h = Fn24163(m, s, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39659
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		goto j
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39654
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	r = *(*int32)(unsafe.Add(a, _consts[247]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Q = *(*int32)(unsafe.Add(a, _consts[249]))
	g = Fn24163(m, r, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39656
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	Fn22925(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, i, z, A, B, f, d, C, D, E, j int32
	var F, k, g, G, H, e, I, J, K, l, L, n, h, c, N, O int32
	var P, o, p, Q, R, q, S, T, r, U, V, s, W, X, Y, Z int32
	var aa int32
	var t, ab int64
	_ = u
	u = 0
	t = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 170535971454980
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = int32(*(*uint8)(unsafe.Add(a, _consts[245])))
	if x&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39707
	i = 1
	z = *(*int32)(unsafe.Add(a, _consts[250]))
	Fn24093(m, l2, i, i, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39708
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39709
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B <= 0 {
		goto c
	}
	f = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39711
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-2533) {
		k = d
		goto e
	}
	j = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
e:
	g = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39712
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	ab = int64(*(*int32)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39713
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39714
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn23673(m, l1, ab)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39715
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H <= 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39717
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if 4294967293 < uint32(K+-2533) {
		n = e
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
	n = l
f:
	h = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39719
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto b
	}
	c = Fn3477(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39720
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39721
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(O < P) == 0 {
		s = 0
		goto g
	}
	o = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39722
	p = Fn3478(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39723
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R <= 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39724
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	S = Fn24187(m, p, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39721
	r = S + o
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U < V {
		o = r
		goto h
	}
	s = r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39725
	W = Fn2054(m, s)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = Y
		m.G0 = b + 32
		return W
	}
a:
	return 0
c:
	Fn22930(m)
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
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, b, A, B, C, D, E, c, F, G, H, I, n, e, J int32
	var f, g, o, p, q, K, r, L, N, s, O, P, Q, R, S, T int32
	var U, h, t, d, i, V, W, X, Y, Z, aa, ab, j, u, v, ac int32
	var ad, w, k, l, ae, x, af, ag, ah, ai int32
	_ = y
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 39367
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	B = int32(*(*uint8)(unsafe.Add(a, _consts[245])))
	if B&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39368
	D = Fn25510(m, 82575928)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = Fn22907(m, D, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[251]))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = *(*int32)(unsafe.Add(a, _consts[252]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	I = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = I - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if n < 1 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (c + 15) & -4
	g = J
	o = n
f:
	p = 4
	q = g + p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	r = o + -1
	if r != 0 {
		f = f + p
		g = q
		o = r
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39369
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	L = *(*int32)(unsafe.Add(a, _consts[253]))
	Fn23995(m, l3, L, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 39370
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39372
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	if l3 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[251]))
	P = Fn3917(m, l3, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39374
	R = *(*int32)(unsafe.Add(a, _consts[251]))
	S = Fn4067(m, l3, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39377
	i = h
j:
	V = *(*int32)(unsafe.Add(a, _consts[252]))
	W = Fn3917(m, l3, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto k
	}
	w = -1
	k = i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39383
	l = Fn24092(m, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39384
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39385
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	af = Fn24099(m, x, k, w, 1)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, _consts[0])) = ah
		m.G0 = b + 48
		return af
	}
a:
	return 0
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	ac = Fn24179(m, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = ac
	k = u
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39381
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = ab
	u = d
	v = 39382
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39375
	t = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if s != 2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39377
	if l3 == 0 {
		goto b
	}
	i = d
	goto j
h:
	U = *(*int32)(unsafe.Add(a, _consts[230]))
	h = U
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39379
	Y = *(*int32)(unsafe.Add(a, _consts[252]))
	Z = Fn4067(m, l3, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Z
	u = i
	v = 39380
	goto c
}
func Fn24307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, b, A, B, C, D, E, c, F, G, H, I, n, e, J int32
	var f, g, o, p, q, K, r, L, N, s, O, P, Q, R, S, T int32
	var U, h, t, d, i, V, W, X, Y, Z, aa, ab, j, u, v, ac int32
	var ad, w, k, l, ae, x, af, ag, ah, ai int32
	_ = y
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 39339
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	B = int32(*(*uint8)(unsafe.Add(a, _consts[245])))
	if B&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39340
	D = Fn25510(m, 82575928)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = Fn22907(m, D, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[251]))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = *(*int32)(unsafe.Add(a, _consts[252]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	I = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = I - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if n < 1 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (c + 15) & -4
	g = J
	o = n
f:
	p = 4
	q = g + p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	r = o + -1
	if r != 0 {
		f = f + p
		g = q
		o = r
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	L = *(*int32)(unsafe.Add(a, _consts[254]))
	Fn23995(m, l3, L, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 39342
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39344
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	if l3 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[251]))
	P = Fn3917(m, l3, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39346
	R = *(*int32)(unsafe.Add(a, _consts[251]))
	S = Fn4067(m, l3, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39349
	i = h
j:
	V = *(*int32)(unsafe.Add(a, _consts[252]))
	W = Fn3917(m, l3, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto k
	}
	w = -1
	k = i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39355
	l = Fn24092(m, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39356
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	af = Fn24099(m, x, k, w, 0)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, _consts[0])) = ah
		m.G0 = b + 48
		return af
	}
a:
	return 0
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	ac = Fn24179(m, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = ac
	k = u
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39353
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = ab
	u = d
	v = 39354
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39347
	t = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if s != 2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39349
	if l3 == 0 {
		goto b
	}
	i = d
	goto j
h:
	U = *(*int32)(unsafe.Add(a, _consts[230]))
	h = U
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39351
	Y = *(*int32)(unsafe.Add(a, _consts[252]))
	Z = Fn4067(m, l3, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Z
	u = i
	v = 39352
	goto c
}
func Fn24345(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, t, f, u, v, w, x, y, g, k, l int32
	var h, i, d, z, A, B, C, D, E, j, F, G, H, I, n, J int32
	var K, L, N, O, o, e, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	_, _, _, _, _, _ = x, F, H, K, V, X
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26505
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26506
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26508
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	u = Fn3474(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26509
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[255]))
	x = Fn1723(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26510
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if k+-1 < 0 {
		goto c
	}
	l = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26512
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = l + -1
	d = Fn3618(m, h, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26514
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto f
	}
	j = 0
d:
	F = Fn1723(m, c, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26515
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	H = Fn1586(m, c, 10)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < i {
		l = i
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26516
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = Fn24341(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26517
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	K = Fn1723(m, c, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26518
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 113833813213185
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	e = Fn24343(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26519
	if e == Q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26520
	S = Fn1708(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26521
	U = *(*int32)(unsafe.Add(a, _consts[31]))
	V = Fn1723(m, c, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26522
	X = Fn1723(m, c, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26523
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Z = Fn1573(m, c)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ab
		m.G0 = b + 48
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
f:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-1) < 2 {
		j = d
		goto d
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = D
	goto d
}
func Fn25170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, aZ, w, a0, x, a1, j, Q, a2, a3, R, S, r, a4, y, z int32
	var T, A, d, B, U, C, a5, V, W, X, f, Y, k, s, a6, a7 int32
	var a8, a9, ba, e, Z, t, aa, bb, bc, bd, be, bf, p, ab, c, bg int32
	var D, g, bh, E, F, ac, ad, ae, af, ag, bi, bj, ah, ai, u, aj int32
	var ak, bk, al, am, an, bl, bm, ao, ap, l, aq, G, bn, ar, as, at int32
	var bo, au, av, aw, bp, bq, br, bs, H, b, h, i, bt, I, J, K int32
	var ax, ay, az, aA, aB, bu, bv, aC, aD, v, aE, aF, bw, aG, aH, aI int32
	var bx, by, aJ, aK, n, aL, L, bz, aM, aN, aO, bA, aP, aQ, aR, bB int32
	var bC, o, q, aS, aT, N, aU, O, bD, aV, aW, aX, aY int32
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	w = aZ + l4*3
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	x = 1
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(P+a0<<(uint(x)%32)))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(w+x))))
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(P+a2<<(uint(x)%32)))))
	R = Q + a3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S != 0 {
		goto h
	}
	z = 0
i:
	if 9 < uint32(j) {
		goto j
	}
	A = l1
	d = l2 - j
g:
	if d < 1 {
		f = z
		goto k
	}
	B = A
	U = d
	C = z
l:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(l0+C))) = uint8(a5)
	V = 1
	W = C + V
	X = U + -1
	if X != 0 {
		B = B + V
		U = X
		C = W
		goto l
	}
	f = W
k:
	Y = Q + a1
	switch j + -10 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	switch j + -21 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aT == 0 {
		aY = f
		goto q
	}
	N = Y + 1
	aU = aT
	O = f
r:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(l0+O))) = uint8(bD)
	aV = 1
	aW = O + aV
	aX = aU + -1
	if aX != 0 {
		N = N + aV
		aU = aX
		O = aW
		goto r
	}
	aY = aW
q:
	return aY
h:
	r = 0
s:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(R+1+r))))
	*(*uint8)(unsafe.Add(a, uint32(l0+r))) = uint8(a4)
	y = r + 1
	if S != y {
		r = y
		goto s
	}
	z = y
	goto i
j:
	if 8 < uint32((j+-12)&255) {
		A = l1
		d = l2
		goto g
	}
	T = j + -11
	A = l1 + T
	d = l2 - T
	goto g
p:
	if d < 1 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+l4<<1))))
	H = bs & 65535
	b = l0 + (f - d)
	h = d
t:
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if i < 0 {
		goto u
	}
	bt = (i + H) & 127
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bt)
	q = 1
d:
	aS = h - q
	if 0 < aS {
		b = b + q
		h = aS
		goto t
	}
	goto a
o:
	c = l0 + (f - d)
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(bg+l4<<1))))
	g = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if g < 0 {
		goto v
	}
	bh = (g + D) & 127
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bh)
e:
	goto a
n:
	if d < 1 {
		goto a
	}
	e = l0 + (f - d)
	Z = d
w:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 191 < uint32(t) {
		goto x
	}
	aa = 1
	if 25 < uint32((t+-97)&255) {
		p = aa
		goto f
	}
	bb = t & 95
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bb)
	p = aa
f:
	ab = Z - p
	if 0 < ab {
		e = e + p
		Z = ab
		goto w
	}
	goto a
m:
	k = l0 + (f - d)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 191 < uint32(s) {
		goto y
	}
	if 25 < uint32((s+-97)&255) {
		goto a
	}
	a6 = s & 95
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(a6)
	goto a
y:
	if !(223 < uint32(s)) {
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
		a8 = a7 ^ 32
		*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(a8)
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	ba = a9 ^ 5
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(ba)
	goto a
x:
	if !(223 < uint32(t)) {
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
		bd = bc ^ 32
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bd)
		p = 2
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bf = be ^ 5
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bf)
	p = 3
	goto f
v:
	if uint32(g) < 4294967232 {
		goto c
	}
	E = D&32767 - D&32768 + 16777216
	F = g & 255
	if 4294967263 < uint32(g) {
		goto z
	}
	if !(d < 2) {
		ac = 6
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		ae = 63
		af = F<<(uint(ac)%32)&1984 | ad&ae + E
		ag = 192
		bi = af&ae | ad&ag
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bi)
		bj = int32(uint32(af)>>(uint(ac)%32))&31 | ag
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bj)
		goto e
	}
c:
	goto e
z:
	if 4294967279 < uint32(g) {
		goto A
	}
	if d < 3 {
		goto c
	}
	ah = 12
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	u = 63
	aj = F<<(uint(ah)%32)&61440 + E + ai&u
	ak = 192
	bk = aj&u | ai&ak
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bk)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	am = 6
	an = aj + al&u<<(uint(am)%32)
	bl = int32(uint32(an)>>(uint(am)%32))&u | al&ak
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bl)
	bm = int32(uint32(an)>>(uint(ah)%32))&15 | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bm)
	goto e
A:
	if 4294967287 < uint32(g) {
		goto c
	}
	if d < 4 {
		goto c
	}
	ao = 18
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	l = 63
	aq = F<<(uint(ao)%32)&1835008 + E + ap&l
	G = 192
	bn = aq&l | ap&G
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bn)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	as = 6
	at = aq + ar&l<<(uint(as)%32)
	bo = int32(uint32(at)>>(uint(as)%32))&l | ar&G
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bo)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	av = 12
	aw = at + au&l<<(uint(av)%32)
	bp = int32(uint32(aw)>>(uint(av)%32))&l | au&G
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bp)
	bq = int32(uint32(aw)>>(uint(ao)%32))&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bq)
	goto c
u:
	I = 1
	if uint32(i) < 4294967232 {
		o = I
		goto b
	}
	J = H&32767 - H&32768 + 16777216
	K = i & 255
	if 4294967263 < uint32(i) {
		goto B
	}
	if h < 2 {
		o = I
		goto b
	}
	ax = 6
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	az = 63
	aA = K<<(uint(ax)%32)&1984 | ay&az + J
	aB = 192
	bu = aA&az | ay&aB
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bu)
	bv = int32(uint32(aA)>>(uint(ax)%32))&31 | aB
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bv)
	q = 2
	goto d
b:
	q = o
	goto d
B:
	if 4294967279 < uint32(i) {
		goto C
	}
	if h < 3 {
		o = h
		goto b
	}
	aC = 12
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	v = 63
	aE = K<<(uint(aC)%32)&61440 + J + aD&v
	aF = 192
	bw = aE&v | aD&aF
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bw)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aH = 6
	aI = aE + aG&v<<(uint(aH)%32)
	bx = int32(uint32(aI)>>(uint(aH)%32))&v | aG&aF
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bx)
	by = int32(uint32(aI)>>(uint(aC)%32))&15 | 224
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(by)
	q = 3
	goto d
C:
	if 4294967287 < uint32(i) {
		o = I
		goto b
	}
	if h < 4 {
		o = h
		goto b
	}
	aJ = 18
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	n = 63
	aL = K<<(uint(aJ)%32)&1835008 + J + aK&n
	L = 192
	bz = aL&n | aK&L
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bz)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aN = 6
	aO = aL + aM&n<<(uint(aN)%32)
	bA = int32(uint32(aO)>>(uint(aN)%32))&n | aM&L
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bA)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aQ = 12
	aR = aO + aP&n<<(uint(aQ)%32)
	bB = int32(uint32(aR)>>(uint(aQ)%32))&n | aP&L
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bB)
	bC = int32(uint32(aR)>>(uint(aJ)%32))&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bC)
	o = 4
	goto b
}
