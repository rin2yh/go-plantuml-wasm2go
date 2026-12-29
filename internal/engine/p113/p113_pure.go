package p113

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p112"
	"math"
	"unsafe"
)

func Fn908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, c, u, v, d, w, j, x, y, z, A int32
	var e, B, C, D, E, F, g, G, H, k, I, J, K, L, N, O int32
	var l, P, Q, R, S, T, U, V, W, X, Y, Z, aa, f, ab, h int32
	var ac, ad, ae, i, af, ag, ah, n, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar int32
	var o int64
	_, _, _, _ = p, x, R, T
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 514803370033156
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119863
	c = Fn22911(m, 82553200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119864
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1344(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119865
	d = Fn24780(m, l3, 58)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119866
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = 0
	x = Fn24759(m, d, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119867
	z = Fn25510(m, 82571160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = Fn22907(m, z, 3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = base.I32_div_s(e-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	g = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119868
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	G = Fn24753(m, d, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(e-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119869
	if l1 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119870
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+112))
	l = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119871
	Fn1346(m, c, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 119872
	R = Fn24759(m, d, 0, 58)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119873
	T = Fn24753(m, d, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
d:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = base.I32_div_s(c-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119878
	ao = Fn1538(m, c)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aq
		m.G0 = b + 32
		return ao
	}
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119874
	Z = Fn25510(m, 82571160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Fn22907(m, Z, 3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = 0
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = base.I32_div_s(f-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(h)
	i = (f + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119875
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119876
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+112))
	n = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119877
	Fn1346(m, c, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, b, x, y, z, A, k, B, C, D, E, F, g, h, G int32
	var d, H, I, J, K, L, N, c, O, l, P, n, Q, e, R, S int32
	var i, o, T, U, p, V, q, W, f, X, Y, j, r, Z, aa, ab int32
	var s, ac, ad, ae, af, ag int32
	var t int64
	var u, ah, ai float64
	_, _ = T, Z
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 601492989935621
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	z = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if z&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140047
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140048
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	B = Fn735(m, l1, k, 8, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140049
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn1135(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140050
	E = Fn24857(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		goto f
	}
	u = base.F64_convert_i32_s(B)
	g = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140051
	h = Fn24821(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140053
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	d = Fn24729(m, h, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140054
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d != 0 {
		goto h
	}
	c = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140055
	Fn1135(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140056
	l = Fn24848(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140057
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = Fn24848(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140058
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	e = Fn24820(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140059
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140060
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S <= 3 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32((e+15)&-4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140061
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140062
	ah = *(*float64)(unsafe.Add(a, uint32(i)+16))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	T = Fn1026(m, l, n, base.F64_add(ah, u), o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140063
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	p = Fn24869(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140064
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	q = Fn24869(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140065
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	f = Fn24820(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140066
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140067
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y <= 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32((f+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140068
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140069
	ai = *(*float64)(unsafe.Add(a, uint32(j)+16))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	Z = Fn1026(m, p, q, base.F64_add(ai, u), r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140070
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn1031(m, l0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140050
	s = g + 1
	ac = Fn24857(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if s <= ac {
		g = s
		goto g
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 48
	return
a:
	return
d:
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
h:
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-5331) < 2 {
		c = d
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
}
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, z, o, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, p, Q, R, S, k, T, U, V, e int32
	var W, X, Y, Z, aa, q, ab, r, d, s, ac, l, n, f, ad, g int32
	var h, ae, af, ag, i, t, ah, j, ai, aj, ak, al, c, am int32
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 138224
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if x&1 != 0 {
		goto h
	}
	Fn25031(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138225
	if l0 == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if z != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138226
	o = Fn24880(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138227
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	B = Fn24880(m, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == B {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 138228
	D = Fn24880(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138229
	F = Fn24880(m, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138230
	H = Fn24927(m, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 7 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138231
	J = Fn24908(m, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		goto e
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138232
	L = Fn24927(m, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 7 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138233
	O = Fn24908(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 1 {
		goto e
	}
f:
	c = 1
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 32
	return c
a:
	return 0
e:
	c = 0
	goto b
g:
	Fn22930(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138236
	k = Fn24864(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138238
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138239
	U = Fn24810(m, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = Fn24721(m, k, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138241
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+16))
	if aa&-2 == 5442 {
		r = e
		goto k
	}
	q = Fn25607(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	r = q
k:
	d = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if d == 0 {
		c = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138242
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	s = Fn24847(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138243
	if s != 0 {
		goto l
	}
	l = l3
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if s != 0 {
		goto n
	}
	n = l2
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	f = Fn24897(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138244
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn24897(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f < 0 {
		c = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af <= f {
		c = g
		goto b
	}
	if h < 0 {
		c = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ag <= h {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138245
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == t {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138246
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ah <= f {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32((i+15)&-4+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138247
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138248
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ai <= h {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32((j+15)&-4+h<<2)))
	c = base.B2i32(aj != 0)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138234
	p = Fn24880(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138235
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	R = Fn24880(m, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if p != R {
		goto f
	}
	goto d
l:
	l = l2
	goto m
n:
	n = l3
	goto o
}
func Fn1280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, b, H, I, J, K, j, h, d, k, e, L, s, c, l int32
	var i, t, f, N, u, v, n, w, O, o, x, y, P, Q, g, z int32
	var R, A, p, B, S, q, C, D, T, U, r, V, W, X int32
	var E int64
	F = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 657499363475461
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	J = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if J&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153087
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153088
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = h
	k = h << 2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153089
	e = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if d < L {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c = s
	l = s << 2
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153090
	i = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if c <= t {
		r = t
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153091
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153092
	if c < 1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if N < c {
		goto b
	}
	u = -4
	v = (f+15)&u + l
	n = *(*int32)(unsafe.Add(a, uint32(v+u)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153093
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if n == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153094
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O <= c {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153095
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if o == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153096
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153097
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	P = Fn1274(m, w, x, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P != 2 {
		c = c + -1
		l = l + -4
		goto i
	}
	r = c + 0
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return r
c:
	return 0
b:
	Fn22930(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = d + 0
	goto d
h:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153098
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153099
	if h < -1 {
		goto b
	}
	z = d + 1
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R <= z {
		goto b
	}
	A = (g+15)&-4 + k
	p = *(*int32)(unsafe.Add(a, uint32(A+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if p == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	if h < 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if S <= d {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153102
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if q == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153103
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153104
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	T = Fn1274(m, B, C, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if T != 1 {
		d = z
		k = k + 4
		goto g
	}
	goto e
	goto e
}
func Fn1569(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, b, l, n, x, o, p, q, g, h, i, y, f, z, A int32
	var j, B, C, D, E, F, G, k, H, d, I, J, K, L, N, O int32
	var P, Q, R, S, c, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, r, s, ai, aj, e, ak, al, am, an, ao, t, u int32
	var ap int32
	_, _, _, _, _ = C, Q, U, X, ad
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&1 == v {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = l
	u = x
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	m.G0 = b + 48
	return u
c:
	Fn22909(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n | 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if p == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		e = q
		goto b
	}
f:
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if h == g {
		e = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 508
	i = Fn25522(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto c
	}
	f = Fn1569(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	A = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if A != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 511
	j = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, j, 16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 513
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	k = Fn1572(m, j, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 515
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto c
	}
	d = Fn1572(m, k, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 517
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 13344463388672
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+136))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, d, L, 59)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	r = d
	s = 518
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ai = Fn1573(m, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
b:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = base.I32_div_s(l0-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = ao
	u = e
	goto e
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 519
	c = Fn22911(m, 82569200)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 12618613915648
	Fn1571(m, c, 16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 521
	X = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 13344463388672
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+136))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, 91)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 522
	ag = Fn1572(m, c, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = ag
	s = 523
	goto h
}
func Fn1921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, R, b, t, S, j, T, u, v, w, x, y, U, g, d, V int32
	var z, W, X, Y, Z, aa, k, ab, c, ac, l, h, A, B, C, f int32
	var ad, ae, af, ag, ah, D, ai, E, F, aj, G, e, H, I, n, o int32
	var J, p, q, ak, K, L, al, am, r, s, i, N, an, O, P, ao int32
	var ap int32
	_ = Q
	Q = 0
	R = m.G0
	b = R - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if 34 < uint32(l1+-2) {
		O = t
		P = -1
		goto g
	}
	S = 0
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	if j == S {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13235
	e = j
c:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H < 2 {
		i = -1
		goto d
	}
	I = (e + 15) & -4
	n = int32(uint32(H)>>1) + -1
	o = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13236
	J = n + o
	p = base.I32_div_s(J, int32(2))
	if J < -1 {
		goto b
	}
	q = p << 1
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ak <= q {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(I+q<<2)))
	if K < l0 {
		goto j
	}
	if l0 < K {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13237
	L = q | 1
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al <= L {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+L<<2)))
	i = am
d:
	if i < l1 {
		goto l
	}
	N = -1
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = an
	P = N
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return P
b:
	Fn22930(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = 0
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	if u != 0 {
		w = u
		goto n
	}
	v = 82592240
	*(*int32)(unsafe.Add(a, _consts[7])) = v
	w = v
n:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13224
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if y == x {
		g = T
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	g = U
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13225
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn22911(m, 83516632)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13227
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if g == 0 {
		goto e
	}
	z = Fn1707(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13228
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = base.I32_div_s(d-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13229
	k = Fn22929(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13230
	c = Fn22907(m, 82492552, k<<1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if k < 1 {
		goto p
	}
	l = 0
	h = (c + 15) & -4
	A = k
	B = l
	C = l
	f = l
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13231
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	ad = Fn22931(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13232
	af = Fn22931(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13233
	if f == -2147483648 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah <= f {
		goto b
	}
	D = ad + C
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13234
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai <= f+1 {
		goto b
	}
	E = af + B
	*(*int32)(unsafe.Add(a, uint32(h+4))) = E
	F = A + -1
	if F != 0 {
		h = h + 8
		A = F
		B = E
		C = D
		f = f + 2
		goto q
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13235
	e = c
	goto c
a:
	return 0
p:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13235
	if c == G {
		goto e
	}
	e = c
	goto c
r:
	i = -1
	goto d
f:
	if s <= r {
		n = r
		o = s
		goto i
	}
	goto r
j:
	r = n
	s = p + 1
	goto f
k:
	r = p + -1
	s = o
	goto f
l:
	N = i
	goto m
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, P, b, Q, l, R, s, S, T, f, U, g, t, h, u, v int32
	var n, c, V, W, i, w, X, x, y, Y, z, A, B, o, e, p int32
	var d, q, C, Z, j, aa, ab, D, ac, ad, ae, k, E, F, af, r int32
	var ag, G, H, ah, ai, I, J, aj, ak, al, am, an int32
	var K, ao, L, N int64
	O = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33813
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l1 == O {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33814
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = Fn1709(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33815
	s = Fn1702(m, l1, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33816
	T = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == T {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33817
	if l2 < 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U <= l2 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+l2<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33818
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	h = base.B2i32(s == 45)
	u = l - h
	v = base.I32_div_s(u, g)
	n = u - v*g
	c = Fn22907(m, 82492552, v+base.B2i32(n != t))
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33819
	W = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == W {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33820
	if uint32(l2) < 2 {
		goto b
	}
	w = l2 + -2
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X <= w {
		goto b
	}
	if l <= h {
		H = 0
		goto e
	}
	x = 15
	y = -4
	Y = *(*int32)(unsafe.Add(a, uint32((i+x)&y+w<<2)))
	z = (c + x) & y
	if n != 0 {
		goto f
	}
	A = g
g:
	o = h
	p = A + h
	q = 0
	B = o
	e = p
	d = q
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33821
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	C = Fn1706(m, l1, B, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33822
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	j = Fn2050(m, C, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33823
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	if D&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = D | 1
	Fn2308(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33824
	ad = Fn2309(m, c, c, d, Y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if j == 0 {
		r = j
		goto d
	}
	if d == 0 {
		r = j
		goto d
	}
	k = z
	E = -1
	K = base.I64_extend_i32_u(j)
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33825
	F = E + 1
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af <= F {
		goto b
	}
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	L = K + ao
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(L)
	N = int64(uint64(L) >> 32)
	if N == 0 {
		goto k
	}
	if 1 < uint32(d) {
		k = k + 4
		E = F
		K = 1
		goto j
	}
k:
	r = base.I32_wrap_i64(N)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33826
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag <= d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z+d<<2))) = ad + r
	G = d + 1
	if e < l {
		o = e
		p = e + g
		q = G
		B = o
		e = p
		d = q
		goto h
	}
	H = G
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33827
	if l0 != 0 {
		goto l
	}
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
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	if s == 45 {
		goto m
	}
	I = 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	J = 0
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	al = base.I32_div_s(l0-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33828
	Fn2310(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 32
	return
b:
	Fn22930(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	A = n
	goto g
m:
	I = -1
	goto n
}
func Fn2344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, b, E, g, e, f, c, p, q, r, F, s, t, G, H int32
	var I, l, n, J, K, L, N, u, j, O, v, k, P, Q, R, S int32
	var T, U, w, x, V, W, h, o, d, X, Y, Z, aa, ab, ac, ad int32
	var i, ae, af int32
	var y, z, A, B int64
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33834
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	if l1 == C {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == 0 {
		i = l0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f+c == 2 {
		goto i
	}
	if c == f {
		goto j
	}
	if c <= f {
		goto d
	}
	if e == g {
		goto e
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33837
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	V = Fn2347(m, x, c, w, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
	o = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33840
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	d = Fn22911(m, 82594000)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33841
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33842
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = -2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = base.I32_div_s(d-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33843
	Fn2310(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = d
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return i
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
g:
	Fn22930(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33849
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	S = Fn2343(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = S
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33844
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33845
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if O <= 0 {
		goto g
	}
	y = int64(*(*uint32)(unsafe.Add(a, uint32((j+15)&-4))))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33846
	if k == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33847
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if P <= 0 {
		goto g
	}
	z = int64(*(*uint32)(unsafe.Add(a, uint32((k+15)&-4))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33848
	if g < 0 {
		goto l
	}
	A = 0 - z
m:
	if e < 0 {
		goto n
	}
	B = y
o:
	Q = Fn2315(m, A+B)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = Q
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if e != g {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33838
	J = Fn2346(m, n, f, l, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = J
q:
	h = u
	o = 0 - g
	goto f
r:
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	i = I
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33836
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	G = Fn2346(m, t, c, s, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	o = e
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33835
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = Fn2345(m, p, q, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r == -1 {
		goto d
	}
	if e != g {
		goto k
	}
	if r == 0 {
		goto r
	}
	goto e
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33839
	L = Fn2347(m, n, f, l, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = L
	goto q
l:
	A = z
	goto m
n:
	B = 0 - y
	goto o
}
func Fn2367(m *base.Module, l0 int32) float64 {
	a := m.M
	var p, B, b, C, g, f, D, E, F, h, G, i, H, j, I, q int32
	var k, J, K, r, L, N, c, d, l, n, O, P, s, Q, R, S int32
	var T, U, V, W int32
	var X, t, o, u, v, w, x int64
	var y, z, A, e float64
	p = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58160
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	if l0 == p {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g < 2 {
		goto h
	}
	if g != 2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58161
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58162
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D <= 1 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32((f+15)&-4)+4))
	if E < 1 {
		goto f
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58163
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	X = Fn2312(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = base.F64_convert_i64_s(X)
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return e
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
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < T {
		goto k
	}
	A = math.Float64frombits(uint64(0xfff0000000000000))
l:
	e = A
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58164
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	h = Fn2357(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn2311(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58167
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn2357(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	q = i + -54
	k = Fn2324(m, j, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58171
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	t = Fn2312(m, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = t & 9007199254740991
	r = i + -1
	if r != 1023 {
		goto g
	}
	u = o + -9007199254740990
	if 1 < uint64(u) {
		goto g
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1:
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < L {
		goto n
	}
	y = float64(-1.7976931348623157e+308)
o:
	e = y
	goto c
i:
	if 32 < uint32(g) {
		goto j
	}
	goto f
a:
	return float64(0)
g:
	v = 3
	if t&v == v {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = q >> 5
	if d < 1 {
		goto p
	}
	l = (c + 15) & -4
	n = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58173
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= n {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if P != 0 {
		goto e
	}
	s = n + 1
	if d != s {
		l = l + 4
		n = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58175
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= d {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	if R<<(uint(22-i)%32) == 0 {
		w = o
		goto s
	}
e:
	w = o + 2
s:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S < 0 {
		goto t
	}
	x = 0
u:
	e = base.F64_reinterpret_i64(int64(uint64(w)>>1) | (base.I64_extend_i32_u(r)<<52+4607182418800017408)&9218868437227405312 | x)
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < N {
		goto v
	}
	z = math.Float64frombits(uint64(0xfff0000000000000))
w:
	e = z
	goto c
n:
	y = float64(1.7976931348623157e+308)
	goto o
v:
	z = math.Float64frombits(uint64(0x7ff0000000000000))
	goto w
p:
	if d != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58174
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	goto r
t:
	x = int64(-9223372036854775807 - 1)
	goto u
k:
	A = math.Float64frombits(uint64(0x7ff0000000000000))
	goto l
}
func Fn2372(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, n, x, i, y, z, A, e, B, C, D, E, j int32
	var F, G, o, f, H, c, I, J, K, L, d, p, N, O, P, Q int32
	var q, R, S, T, U, V, W, h, X, Y, r, Z, aa, s, t, ab int32
	var ac, ad, ae, af, ag, ah, ai, k, aj, ak, al, am, l, an, ao int32
	var ap, g, aq int64
	_, _, _, _, _, _, _, _, _ = u, K, O, R, T, V, X, Z, ac
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		l = n
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x < 32 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21840
	i = Fn2336(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21842
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 145552146694144
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	e = Fn2373(m, i, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E == C {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21843
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = Fn2336(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21844
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21845
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if e == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21846
	f = Fn1709(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21847
	ap = int64(*(*int32)(unsafe.Add(a, uint32(l0)+32)))
	c = Fn22911(m, 82569200)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21848
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21849
	K = Fn1723(m, c, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if G < 0 {
		goto g
	}
	d = 1
h:
	g = base.I64_extend_i32_s(f) - (ap + base.I64_extend_i32_u(d))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p < 1 {
		goto e
	}
	if g < -6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if -1 < g {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21850
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	O = Fn1585(m, c, d+-1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21851
	Q = 0
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	R = Fn1850(m, c, d+1, q, Q, base.I32_wrap_i64(g)^-1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21858
	ae = Fn1573(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = ae
j:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = base.I32_div_s(l0-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	l = k
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 48
	return l
b:
	Fn22909(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21859
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = Fn2374(m, aq, ag)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		k = ah
		goto j
	}
a:
	return 0
g:
	d = 2
	goto h
e:
	if f-d < 1 {
		h = f
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21853
	V = Fn1844(m, c, d, 46)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = f + 1
k:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 21854
	X = Fn1844(m, c, h, 69)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if g < 1 {
		s = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21855
	r = h + 1
	Z = Fn1844(m, c, r, 43)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = r
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21856
	t = Fn2085(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21857
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	ac = Fn1585(m, c, s+1, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 21852
	T = Fn1844(m, c, f-p, 46)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2397(m *base.Module) {
	a := m.M
	var y, z, b, A, d, B, C, n, e, D, f, g, o, p, q, E int32
	var r, h, F, s, G, t, i, H, j, k, u, v, w, I, x, J int32
	var c, l int64
	_ = y
	y = 0
	z = m.G0
	b = z - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 249864017412096
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 304
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = A
	d = Fn22907(m, 82492552, 37)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+288))) = 5
	c = 25769803782
	*(*int64)(unsafe.Add(a, uint32(b+280))) = c
	*(*int64)(unsafe.Add(a, uint32(b+272))) = c
	*(*int64)(unsafe.Add(a, uint32(b+264))) = c
	*(*int64)(unsafe.Add(a, uint32(b+256))) = c
	*(*int64)(unsafe.Add(a, uint32(b+248))) = c
	*(*int64)(unsafe.Add(a, uint32(b+240))) = c
	*(*int64)(unsafe.Add(a, uint32(b+232))) = c
	l = 30064771079
	*(*int64)(unsafe.Add(a, uint32(b+224))) = l
	*(*int64)(unsafe.Add(a, uint32(b+216))) = l
	*(*int64)(unsafe.Add(a, uint32(b+208))) = l
	*(*int64)(unsafe.Add(a, uint32(b+200))) = 30064771080
	*(*int64)(unsafe.Add(a, uint32(b+192))) = 34359738376
	*(*int64)(unsafe.Add(a, uint32(b+184))) = 34359738377
	*(*int64)(unsafe.Add(a, uint32(b+176))) = 38654705674
	*(*int64)(unsafe.Add(a, uint32(b+168))) = 47244640267
	*(*int64)(unsafe.Add(a, uint32(b+160))) = 55834574863
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 81604378655
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = -1
	C = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = C - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + 144
	if n < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = D
	o = n
c:
	p = 4
	q = g + p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	r = o + -1
	if r != 0 {
		f = f + p
		g = q
		o = r
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 58177
	h = Fn22907(m, 82492552, 35)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+136))) = 60466176
	*(*int64)(unsafe.Add(a, uint32(b+128))) = 7895290742280804416
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 5546812691760283648
	*(*int64)(unsafe.Add(a, uint32(b+112))) = 3811799285703616576
	*(*int64)(unsafe.Add(a, uint32(b+104))) = 2554746711075000320
	*(*int64)(unsafe.Add(a, uint32(b+96))) = 1663958330364243520
	*(*int64)(unsafe.Add(a, uint32(b+88))) = 1048576000191102976
	*(*int64)(unsafe.Add(a, uint32(b+80))) = 635809302002666048
	*(*int64)(unsafe.Add(a, uint32(b+72))) = 7735616382075355136
	*(*int64)(unsafe.Add(a, uint32(b+64))) = 3839149886435867776
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 1762391181087473664
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 733835429315789056
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 3503536769467482112
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 920664384502155776
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 1663958331129069568
	s = 16
	*(*int64)(unsafe.Add(a, uint32(b+s))) = 8492553695053993984
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 5242880001073741824
	*(*int64)(unsafe.Add(a, uint32(b))) = 4991874992313466880
	G = m.G0
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = G - s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	if t < 1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = (h + 15) & -4
	k = H
	u = t
e:
	v = 4
	w = k + v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	x = u + -1
	if x != 0 {
		j = j + v
		k = w
		u = x
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, _consts[9])) = h
	J = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 320
	return
a:
	return
}
func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, aU, b, aV, i, l, j, F, g, G, aW, n, H, aX, I, aY int32
	var d, h, aZ, J, K, c, a0, L, N, o, a1, O, P, a2, a3, Q int32
	var R, S, a4, T, U, p, a5, V, W, a6, a7, X, Y, q, a8, e int32
	var a9, Z, aa, r, ba, ab, ac, bb, bc, ad, ae, af, bd, ag, ah, s int32
	var be, ai, aj, bf, bg, ak, al, t, am, bh, an, ao, u, bi, ap, aq int32
	var bj, bk, ar, as, at, bl, au, av, v, bm, aw, ax, bn, bo, ay, az int32
	var w, bp, f, bq, aA, aB, x, br, aC, aD, bs, bt, aE, aF, aG, bu int32
	var aH, aI, y, bv, aJ, aK, bw, bx, aL, aM, z, aN, A, aO, B, by int32
	var bz, C, aP, bA, bB, bC, aQ, bD, D, aR, bE, aS, bF, aT, k, bG int32
	var bH, bI, bJ int32
	_, _ = bB, bG
	E = 0
	aU = m.G0
	b = aU - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 428839599603716
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if l1 == E {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if i == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99849
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99850
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 99851
	G = 0
	aW = m.G0
	n = aW - 16
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 123488899694592
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(aX)))
	if I == G {
		d = G
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	d = aY
A:
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99852
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	h = Fn23069(m, g, F)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	if J != 0 {
		c = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99853
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	K = 83631536
	*(*int32)(unsafe.Add(a, _consts[14])) = K
	c = K
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99854
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	a0 = Fn25614(m, h)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L < 1 {
		goto d
	}
	N = L
	o = 0
C:
	a1 = base.I32_rem_u_s(a0+o, N)
	O = c + 4 + a1<<3
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	a3 = Fn25615(m, a2, h)
	a = m.M
	if a3 != 0 {
		goto D
	}
	Q = o + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R <= Q {
		goto d
	}
	N = R
	o = Q
	goto C
a:
	Fn22909(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = bI
	m.G0 = b + 32
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 99867
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99868
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bG = Fn1723(m, l2, k)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	goto m
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 99866
	aQ = 0
	bD = m.G0
	D = bD - 16
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 123488899694592
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	bE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if aS == aQ {
		aT = aQ
		goto E
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = bF
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = aR
	k = aT
	goto e
z:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 99869
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99870
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bB = Fn1586(m, l2, 164)
	a = m.M
	bC = m.ExcPending
	if bC == 0 {
		goto m
	}
c:
	return
n:
	A = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if A == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 99862
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if aO != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99864
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99858
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	bh = Fn25614(m, g)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an < 1 {
		goto f
	}
	ao = an
	u = 0
G:
	bi = base.I32_rem_u_s(bh+u, ao)
	ap = c + 4 + bi<<3
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aq)))
	bk = Fn25615(m, bj, g)
	a = m.M
	if bk != 0 {
		goto H
	}
	ar = u + 1
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as <= ar {
		goto f
	}
	ao = as
	u = ar
	goto G
p:
	if S == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99855
	a4 = Fn25614(m, h)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T < 1 {
		goto g
	}
	U = T
	p = 0
I:
	a5 = base.I32_rem_u_s(a4+p, U)
	V = c + 4 + a5<<3
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	a7 = Fn25615(m, a6, h)
	a = m.M
	if a7 != 0 {
		goto J
	}
	X = p + 1
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y <= X {
		goto g
	}
	U = Y
	p = X
	goto I
d:
	S = 0
	goto p
D:
	S = O
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99856
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	a9 = Fn25614(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z < 1 {
		goto h
	}
	aa = Z
	r = 0
K:
	ba = base.I32_rem_u_s(a9+r, aa)
	ab = e + 4 + ba<<3
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	bc = Fn25615(m, bb, d)
	a = m.M
	if bc != 0 {
		goto L
	}
	ad = r + 1
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae <= ad {
		goto h
	}
	aa = ae
	r = ad
	goto K
r:
	if q == 0 {
		e = 0
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = a8
	goto q
g:
	q = 0
	goto r
J:
	q = V
	goto r
s:
	if af == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99857
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bd = Fn25614(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag < 1 {
		goto i
	}
	ah = ag
	s = 0
M:
	be = base.I32_rem_u_s(bd+s, ah)
	ai = e + 4 + be<<3
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	bg = Fn25615(m, bf, d)
	a = m.M
	if bg != 0 {
		goto N
	}
	ak = s + 1
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if al <= ak {
		goto i
	}
	ah = al
	s = ak
	goto M
h:
	af = 0
	goto s
L:
	af = ab
	goto s
t:
	if t != 0 {
		aN = t
		goto n
	}
	goto b
i:
	t = 0
	goto t
N:
	t = ai
	goto t
u:
	if at == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99859
	bl = Fn25614(m, g)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au < 1 {
		goto j
	}
	av = au
	v = 0
O:
	bm = base.I32_rem_u_s(bl+v, av)
	aw = c + 4 + bm<<3
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ax)))
	bo = Fn25615(m, bn, g)
	a = m.M
	if bo != 0 {
		goto P
	}
	ay = v + 1
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az <= ay {
		goto j
	}
	av = az
	v = ay
	goto O
f:
	at = 0
	goto u
H:
	at = ap
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99860
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bq = Fn25614(m, d)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if aA < 1 {
		goto k
	}
	aB = aA
	x = 0
Q:
	br = base.I32_rem_u_s(bq+x, aB)
	aC = f + 4 + br<<3
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aD)))
	bt = Fn25615(m, bs, d)
	a = m.M
	if bt != 0 {
		goto R
	}
	aE = x + 1
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF <= aE {
		goto k
	}
	aB = aF
	x = aE
	goto Q
w:
	if w == 0 {
		f = am
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = bp
	goto v
j:
	w = 0
	goto w
P:
	w = aw
	goto w
x:
	if aG == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99861
	bu = Fn25614(m, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if aH < 1 {
		goto l
	}
	aI = aH
	y = 0
S:
	bv = base.I32_rem_u_s(bu+y, aI)
	aJ = f + 4 + bv<<3
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aK)))
	bx = Fn25615(m, bw, d)
	a = m.M
	if bx != 0 {
		goto T
	}
	aL = y + 1
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= aL {
		goto l
	}
	aI = aM
	y = aL
	goto S
k:
	aG = 0
	goto x
R:
	aG = aC
	goto x
y:
	if z == 0 {
		goto b
	}
	aN = z
	goto n
l:
	z = 0
	goto y
T:
	z = aJ
	goto y
F:
	B = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99864
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	if B == 0 {
		goto a
	}
	by = Fn1708(m, B)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	if by != 0 {
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 99865
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if aP == C {
		k = C
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aP)))
	k = bA
	goto e
}
func Fn3302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, b, r, s, t, u, v, w, g, x, y, h, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, i, N, O, j, P, Q int32
	var R, S, T, k, U, V, l, W, X, Y, Z, c, aa, d, ab, ac int32
	var ad, ae, af int32
	var n, o, p, e, ag, ah int64
	_, _, _ = y, D, O
	f = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56072
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l1 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56073
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+136))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56074
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	if g&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = g | 1
	Fn3285(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56075
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+132))
	n = m.T0[B].(func(*base.Module, int32, int32) int64)(m, l1, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = n + -1
	if 1 < uint64(o) {
		goto g
	}
	switch base.I32_wrap_i64(o) {
	default:
	case 1:
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56079
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	if i&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = i | 1
	Fn2850(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56080
	O = 0
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+132))
	e = m.T0[R].(func(*base.Module, int32, int32) int64)(m, l1, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56081
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	if k&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = k | 1
	Fn2873(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56083
	V = 0
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == V {
		goto c
	}
	if e&3 != 0 {
		goto d
	}
	ag = base.I64_rem_s(e, int64(400))
	ah = base.I64_rem_s(e, int64(100))
	if ah != 0 {
		goto k
	}
	if ag != 0 {
		goto d
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56084
	W = Fn3372(m, 1, 91)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = W
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 48
	return c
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56086
	d = Fn22911(m, 82644576)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56087
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	ac = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn1605(m, d, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56088
	Fn22925(m, d)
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56078
	J = Fn3372(m, 1, 91)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if 18446744073709551613 < uint64(n+-5) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56076
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 240797341450240
	p = 1
	F = Fn3374(m, p, p, 90, 92)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56077
	H = Fn3372(m, 1, 92)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56085
	Y = Fn3372(m, 1, 90)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto b
}
func Fn3576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, b, F, g, p, q, l, r, s, t, u, G, H, I, J int32
	var K, L, v, h, e, i, j, f, N, w, x, O, P, Q, R, S int32
	var y, c, T, z, A, U, B, V, W, X, C, Y, d, k, Z, aa int32
	var ab, ac, ad, ae, af, n, ag, o, ah, ai, aj, ak, al int32
	D = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 812208380444675
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if l0 == D {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189108
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = q + 1
	if l <= p {
		v = g
		h = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189109
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	r = base.I32_div_s(p*3, int32(2))
	if r < l {
		goto f
	}
	s = r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189110
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = Fn3577(m, t, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(l0-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = u
	h = L
e:
	if 1 <= h {
		goto h
	}
	d = v
	k = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189118
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189119
	if k < 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(Z <= k) {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[2]))
		ac = *(*int32)(unsafe.Add(a, _consts[3]))
		ad = base.I32_div_s(d-ac, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(aa)
		*(*int32)(unsafe.Add(a, uint32((d+15)&-4+k<<2))) = l1
		ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		n = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + n
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag + n
		m.G0 = b + 32
		return n
	}
c:
	Fn22930(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 189120
	o = Fn22911(m, 82572704)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189121
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	Fn1610(m, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189122
	Fn22925(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = l
	goto g
a:
	return 0
h:
	e = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189111
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189112
	f = int32(uint32(e+-1) >> 1)
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N <= f {
		goto c
	}
	w = f << 2
	x = *(*int32)(unsafe.Add(a, uint32((i+15)&-4+w)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if j == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+104))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= -1 {
		goto k
	}
	C = e
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Y
	k = C
	goto i
k:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189115
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189116
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T <= f {
		goto c
	}
	z = (c + 15) & -4
	A = *(*int32)(unsafe.Add(a, uint32(z+w)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U <= e {
		goto c
	}
	B = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = base.I32_div_s(c-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(z+e<<2))) = A
	if f != 0 {
		e = f
		goto j
	}
	C = B
	goto l
}
func Fn5085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, u, b, v, e, w, x, y, z, l, A, c, B, C, D, g int32
	var E, n, o, F, G, H, I, J, p, K, L, q, r, N, O, P int32
	var h, d, Q, R, S, f, T, s, U, V, W, X, Y, i, t, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, j, ai, aj int32
	_, _, _, _, _, _, _ = G, I, K, O, aa, ae, ag
	k = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9042
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9043
	e = Fn3383(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9044
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-862) < 26 {
		j = e
		goto d
	}
	l = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		j = l
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9045
	c = Fn22911(m, 82646704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9046
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn3419(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9047
	if l0 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch D + -1 {
	case 0, 1:
		goto g
	case 2:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9069
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if c == 0 {
		goto b
	}
	ae = Fn3413(m, c, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9070
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	ag = Fn3462(m, l1, l0, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = c
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 48
	return j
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
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9060
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h == 0 {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9061
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9062
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(R < S) == 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9063
	f = Fn3478(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9065
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	s = 0
	if f == s {
		i = s
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if 4294967293 < uint32(W+-2893) {
		i = f
		goto e
	}
	X = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
e:
	t = Fn5085(m, i, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9067
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if c == 0 {
		goto b
	}
	aa = Fn3482(m, c, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9062
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ac < ad {
		goto i
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9048
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if E != 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9049
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = Fn5085(m, n, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9051
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if c == 0 {
		goto b
	}
	G = Fn3482(m, c, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9053
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	I = Fn3413(m, c, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9055
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if c == p {
		goto b
	}
	K = Fn3413(m, c, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9056
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	r = Fn5085(m, q, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9058
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	O = Fn3482(m, c, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, v, b, w, n, c, x, o, y, z, A, p, d, g, q, B int32
	var C, r, D, e, E, F, h, G, H, I, i, J, K, L, j, N int32
	var O, P, s, k, Q, f, R, S, T, l, U, V, W, t, X, Y int32
	var Z, aa int32
	var ab, ac, ad, ae int64
	_ = V
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137919
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if l1 == u {
		goto b
	}
	if l3|l2 < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n < l2 {
		goto c
	}
	if n-l2 < l3 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	ab = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137921
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137922
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == p {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if g != 0 {
		goto f
	}
	s = -2
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137924
	k = Fn22911(m, 82746040)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137925
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	f = Fn22911(m, 82569200)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137926
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137927
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	l = Fn1572(m, f, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137929
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	V = Fn1626(m, l, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137930
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn1573(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137931
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	Fn1605(m, k, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137932
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, k)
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
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137933
	j = Fn22911(m, 82746040)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137934
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn1610(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137935
	Fn22925(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137940
	i = Fn22911(m, 82572448)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137941
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn1610(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137942
	Fn22925(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137937
	h = Fn22911(m, 82587408)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137938
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1610(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137939
	Fn22925(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137923
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	q = Fn193(m, g, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	switch q {
	case 0:
	case 1:
		goto i
	case 2:
		goto j
	default:
		s = q
		goto g
	}
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if D == 0 {
		goto k
	}
	if x&255 != 0 {
		goto h
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137936
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E + base.I32_wrap_i64(ad-ac)
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	ae = *(*int64)(unsafe.Add(a, uint32(e)+48))
	m.G0 = b + 32
	return base.I32_wrap_i64(ae - ab)
i:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	goto d
j:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(C)
	goto d
a:
	return 0
}
func Fn5888(m *base.Module) {
	a := m.M
	var o, p, b, q, e, r, s, n, t, u, v, f, w, x, y, z int32
	var A, B, g, C, D, E, F, G, H, h, I, J, K, L, N, O int32
	var i, P, Q, R, S, T, U, j, V, W, X, Y, Z, aa, k, ab int32
	var ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, ao, l, ap int32
	var aq, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105953
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	e = Fn22911(m, 82764168)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105954
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[23]))
	n = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(e-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[24])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105955
	f = Fn22911(m, 82764168)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105956
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(f-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, _consts[26])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105957
	g = Fn22911(m, 82764168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105958
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	D = *(*int32)(unsafe.Add(a, _consts[27]))
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(g-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105959
	h = Fn22911(m, 82764168)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105960
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	J = *(*int32)(unsafe.Add(a, _consts[29]))
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = base.I32_div_s(h-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, _consts[30])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105961
	i = Fn22911(m, 82764168)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105962
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Q = *(*int32)(unsafe.Add(a, _consts[31]))
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = base.I32_div_s(i-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, _consts[32])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105963
	j = Fn22911(m, 82764168)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105964
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	W = *(*int32)(unsafe.Add(a, _consts[33]))
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = base.I32_div_s(j-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	*(*int32)(unsafe.Add(a, _consts[34])) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105965
	k = Fn22911(m, 82764168)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	ac = *(*int32)(unsafe.Add(a, _consts[35]))
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = base.I32_div_s(k-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, _consts[36])) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105967
	d = Fn22911(m, 82764168)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105968
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ai = *(*int32)(unsafe.Add(a, _consts[37]))
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = base.I32_div_s(d-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, _consts[38])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105969
	an = Fn25510(m, 82764168)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = Fn22907(m, an, 8)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[24]))
		as = *(*int32)(unsafe.Add(a, _consts[2]))
		at = *(*int32)(unsafe.Add(a, _consts[3]))
		au = base.I32_div_s(l-at, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(as+au))) = uint8(aq)
		c = (l + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(c))) = ar
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
		*(*int32)(unsafe.Add(a, _consts[39])) = l
		av = *(*int32)(unsafe.Add(a, _consts[26]))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
		aw = *(*int32)(unsafe.Add(a, _consts[28]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
		ax = *(*int32)(unsafe.Add(a, _consts[30]))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
		ay = *(*int32)(unsafe.Add(a, _consts[32]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
		az = *(*int32)(unsafe.Add(a, _consts[34]))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
		aA = *(*int32)(unsafe.Add(a, _consts[36]))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
		aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aB
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, r, s, t, u, g, v, w, x, y int32
	var z, A, d, B, C, D, E, F, G, h, H, I, J, e, K, L int32
	var N, O, P, Q, R, f, S, T, U, i, j, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var k int64
	_, _, _, _, _, _, _, _, _ = l, s, w, z, E, I, Q, W, Z
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 316942816641028
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73795
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73796
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	s = Fn1723(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73797
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73798
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	g = Fn15667(m, l2, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73799
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	w = Fn1723(m, c, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73800
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	y = *(*int32)(unsafe.Add(a, _consts[42]))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73801
	d = Fn18072(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73802
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73803
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73804
	D = *(*int32)(unsafe.Add(a, _consts[43]))
	E = Fn1723(m, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73805
	G = *(*int32)(unsafe.Add(a, _consts[44]))
	h = Fn15667(m, l2, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73806
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	I = Fn1723(m, c, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn18128(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73808
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	L = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if L&1 != 0 {
		goto d
	}
	Fn6631(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, _consts[46]))
	if e == O {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73809
	P = *(*int32)(unsafe.Add(a, _consts[47]))
	Q = Fn1723(m, c, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73810
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73811
	S = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if S&1 != 0 {
		goto e
	}
	Fn4157(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73813
	U = 0
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if f == U {
		goto b
	}
	j = Fn2186(m, f, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73814
	W = Fn1723(m, c, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73815
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Y = *(*int32)(unsafe.Add(a, _consts[50]))
	Z = Fn1723(m, c, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73816
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[51]))
	ac = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6386(m, c, l2, ab, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 73817
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
	af = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn6386(m, c, l2, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 73818
	ah = Fn1573(m, c)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aj
		m.G0 = b + 32
		return ah
	}
a:
	return 0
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
}
func Fn6924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, p, b, q, e, r, s, t, c, u, v, w, x, y, z, A int32
	var B, C, D, f, E, F, G, H, I, J, d, K, L, N, i, O int32
	var P, Q, j, R, S, T, U, V, W, X, k, Y, l, Z, g, n int32
	var aa, ab, ac, ad, o, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap int32
	_ = P
	h = 0
	p = m.G0
	b = p - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 813694439129092
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == h {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+224))
	c = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189454
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189455
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+108))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189456
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+104))
	f = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		d = A
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if 4294967293 < uint32(H+-7823) {
		d = f
		goto c
	}
	I = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189458
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189459
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+184))
	i = m.T0[N].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189460
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189461
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 193934
	R = Fn13752(m, j, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	if R != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189462
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	X = *(*int32)(unsafe.Add(a, uint32(W+U<<3)+184))
	k = m.T0[X].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189463
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = Fn6927(m, l0, k, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189464
	n = Fn12025(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189465
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+192))
	o = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l1, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189467
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if g == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+148))
	m.T0[ah].(func(*base.Module, int32, int32))(m, g, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189455
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+108))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ao
	m.G0 = b + 64
	return
b:
	Fn22909(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn6938(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, A, b, B, i, C, c, u, v, D, E, F, d, G, H, w int32
	var I, J, K, e, L, N, j, O, P, Q, f, k, R, l, S, x int32
	var y, g, T, n, U, z, o, V, p, W, X, q, Y, Z, r, aa int32
	var ab, s, ac, h, ad, ae int32
	var af, ag, ah, ai float64
	_, _, _ = W, Y, aa
	t = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 832038244450306
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 831552913145857
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if i == t {
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	c = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = c + -5
	if u < C {
		h = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193725
	v = Fn6942(m, l0, u)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193726
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	E = Fn25510(m, 83435232)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = Fn22907(m, E, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(d-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	e = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	L = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	N = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193727
	j = Fn3469(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193729
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	P = Fn3499(m, j, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193730
	f = c + -4
	k = Fn6919(m, l0, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193731
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = Fn6919(m, l0, c+-1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193732
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193733
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if k == x {
		goto b
	}
	y = 0
	ag = *(*float64)(unsafe.Add(a, uint32(k)+8))
	if base.F64_gt(af, ag) == y {
		h = y
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193734
	g = Fn22911(m, 83102656)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193735
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	n = Fn6919(m, l0, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193736
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193737
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	z = c + -2
	o = Fn6919(m, l0, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193738
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193739
	ai = *(*float64)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = ai
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193741
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	W = Fn3624(m, p, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193743
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	Y = Fn3624(m, q, c+-3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193745
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto b
	}
	aa = Fn3624(m, r, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193747
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto b
	}
	Fn3622(m, s, f, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 1
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 48
	return h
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
func Fn7266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, A, b, B, g, h, C, D, E, p, F, d, G, q, r, i int32
	var s, H, j, t, e, I, J, K, L, f, N, O, P, Q, u, R int32
	var k, S, v, w, T, c, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, l, n, af, x, ag, y, z float64
	o = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 875649342373892
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == o {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 203879
	h = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203880
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+184))
	p = m.T0[E].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203882
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if h == 0 {
		goto b
	}
	d = Fn6611(m, h, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203883
	if l3 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203884
	if l2 == 0 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	l = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203885
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if d == 0 {
		goto b
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	af = *(*float64)(unsafe.Add(a, uint32(d)+16))
	x = *(*float64)(unsafe.Add(a, uint32(d)+8))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203887
	if i == r {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	s = Fn6602(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203889
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if j == 0 {
		goto b
	}
	e = Fn6602(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203891
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+224))
	f = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+100))
	u = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	k = Fn6906(m, s, t, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203895
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = Fn6598(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203897
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if k == 0 {
		goto b
	}
	c = Fn6901(m, k, v, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203898
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203899
	if base.F64_lt(l, base.F64_add(n, base.F64_mul(x, float64(0.5)))) != 0 {
		goto c
	}
	y = base.F64_add(n, x)
d:
	z = base.F64_add(ag, base.F64_mul(af, float64(0.5)))
	Fn6907(m, c, y, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203900
	Fn6907(m, c, l, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203901
	Fn6907(m, c, l, ae)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203902
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+120))
	m.T0[aa].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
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
c:
	y = n
	goto d
}
func Fn7325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, g, e, w, f, x, y, z, c, A, h, B, C int32
	var D, E, i, d, F, G, j, k, H, l, I, J, K, L, N, O int32
	var n, P, Q, R int32
	var p, S, T, U, o, V, W, X, Y, Z, q, aa, ab, ac, r, s float64
	var ad, ae float64
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 870907698479107
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == t {
		goto b
	}
	e = Fn6611(m, g, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202776
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+228))
	c = m.T0[z].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202777
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(p, float64(0)) != 0 {
		goto c
	}
	i = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202785
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202786
	d = Fn6700(m, e, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202787
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202788
	X = *(*float64)(unsafe.Add(a, uint32(d)+16))
	Y = Fn7323(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j != 0 {
		goto e
	}
	q = float64(0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202792
	l = Fn22911(m, 82797704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202793
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	aa = Fn7324(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202794
	ac = Fn7324(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 202796
	r = float64(24)
	s = base.F64_add(base.F64_add(X, float64(48)), Y)
	ad = *(*float64)(unsafe.Add(a, uint32(d)+24))
	ae = *(*float64)(unsafe.Add(a, uint32(e)+32))
	Fn6731(m, l, base.F64_add(q, base.F64_add(base.F64_add(base.F64_add(aa, ab), r), float64(12))), s, base.F64_add(base.F64_add(ac, ad), r), ae, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 202782
	n = Fn22911(m, 82582192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202783
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	Fn1610(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202784
	Fn22925(m, n)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202779
	h = Fn22911(m, 82797704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202780
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	S = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202781
	T = *(*float64)(unsafe.Add(a, uint32(c)+24))
	U = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = base.F64_mul(p, float64(-0.5))
	V = *(*float64)(unsafe.Add(a, uint32(c)+32))
	W = *(*float64)(unsafe.Add(a, uint32(c)+40))
	Fn6731(m, h, base.F64_add(S, base.F64_add(o, o)), U, base.F64_add(o, T), V, W)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if E == D {
		goto g
	}
	i = h
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202790
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn6611(m, j, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	Z = *(*float64)(unsafe.Add(a, uint32(k)+8))
	q = base.F64_add(Z, float64(0))
	goto f
}
func Fn7534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, b, B, C, D, E, f, F, k, d, G, g, H, I, J int32
	var h, K, o, L, l, N, p, i, O, e, P, q, n, r, Q, s int32
	var j, R, S, T, t, U, V, c, u, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af int32
	var v int64
	var ag, ah, ai, w, x, aj, y, ak float64
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 905267436847108
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if l1 == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+184))
	f = m.T0[E].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210777
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	d = Fn7478(m, k, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210779
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+228))
	h = m.T0[J].(func(*base.Module, int32, int32) int32)(m, g, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210780
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210781
	ag = *(*float64)(unsafe.Add(a, uint32(h)+40))
	if base.F64_ne(ag, float64(2.2250738585072014e-308)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210782
	o = Fn7535(m, l0, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210783
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	l = Fn6768(m, h, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210785
	if l == p {
		goto b
	}
	i = Fn6761(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210786
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	e = Fn22911(m, 83102656)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210787
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210789
	ah = *(*float64)(unsafe.Add(a, uint32(d)+24))
	ai = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210790
	if i == 0 {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(e)+16))
	x = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(i)+16))
	y = *(*float64)(unsafe.Add(a, uint32(i)+8))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210792
	if n == q {
		goto b
	}
	r = Fn6602(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210793
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	j = Fn6904(m, r, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if S == 0 {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210795
	T = 0
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if j == T {
		goto b
	}
	U = Fn6899(m, j, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = U
d:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210796
	if c == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210797
	Fn6907(m, c, y, aj)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210798
	Fn6907(m, c, y, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210799
	Fn6907(m, c, x, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210800
	ak = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn6907(m, c, x, ak)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210801
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+120))
	m.T0[ac].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return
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
	return
}
func Fn7763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, z, b, A, o, p, c, d, B, C, D, e, E, f, r int32
	var s, i, g, t, j, F, k, G, H, q, I, l, J, u, v, K int32
	var L, N, O, h, w, P, n, Q, R, S, T, U, V int32
	x = l1
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	if l3|l2 < y {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = p
g:
	if c <= l2 {
		c = c << 1
		goto g
	}
	d = o
h:
	if d <= l3 {
		d = d << 1
		goto h
	}
	if c != p {
		goto e
	}
	if d != o {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = B
i:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81285
	if h == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81286
	if l2 < 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if P <= l2 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32((h+15)&-4+l2<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81287
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81288
	if l3 < 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if Q <= l3 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32((n+13)&-2+l3<<1))) = uint16(x)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < R {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2 + 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l3 < S {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3 + 1
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81276
	C = Fn25510(m, 82491784)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	e = Fn23101(m, C, b, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if c < 1 {
		goto k
	}
	f = 0
l:
	if d < 1 {
		goto m
	}
	r = f << 2
	s = 0
	i = s
	g = s
n:
	t = 32
	if p <= f {
		q = t
		goto f
	}
	if o <= g {
		q = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81277
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81278
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if F <= f {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32((j+15)&-4+r)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81279
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81280
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if G <= g {
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32((k+13)&-2+i))))
	q = H
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81281
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81282
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I <= f {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+r)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81284
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if J <= g {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32((l+13)&-2+i))) = uint16(q)
	u = g + 1
	if d != u {
		i = i + 2
		g = u
		goto n
	}
m:
	v = f + 1
	if v != c {
		f = v
		goto l
	}
k:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = base.I32_div_s(l0-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	h = e
	goto i
c:
	return
}
func Fn7961(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, b, D, i, c, E, F, G, e, f, H, I, J, K, q int32
	var L, j, r, N, g, O, P, Q, k, R, l, S, s, T, n, U int32
	var V, W, t, d, X, Y, u, Z, h, aa, ab, ac, o, ad, p, ae int32
	var v, af, ag, ah, w, x, ai, aj, y, ak, al int32
	var z int64
	var A float64
	_, _ = V, ag
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 425601194262532
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if l0 == B {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99095
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	c = Fn3477(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99096
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99097
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(F < G) == 0 {
		goto d
	}
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99098
	f = Fn3478(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99099
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		d = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if K&-2 == 750 {
		j = f
		goto f
	}
	q = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q == 0 {
		d = e
		goto c
	}
	j = q
f:
	A = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_lt(A, float64(0)) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	r = Fn7960(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99101
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	g = Fn22911(m, 82569200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99102
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn1584(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99103
	Q = *(*int32)(unsafe.Add(a, _consts[59]))
	k = Fn1572(m, g, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99105
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	l = Fn1572(m, k, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99107
	if l == s {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[60]))
	n = Fn1572(m, l, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99109
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n == 0 {
		goto b
	}
	V = Fn1572(m, n, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	w = 99110
	x = g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	ai = Fn1573(m, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = ai
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	m.G0 = b + 32
	return y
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99111
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	u = Fn7960(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99112
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	h = Fn22911(m, 82569200)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99113
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1584(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99114
	ac = *(*int32)(unsafe.Add(a, _consts[59]))
	o = Fn1572(m, h, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	p = Fn1572(m, o, u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99118
	if p == v {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[61]))
	ag = Fn1572(m, p, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	w = 99119
	x = h
	goto h
j:
	if d != 0 {
		y = 0
		goto i
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99097
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if X < Y {
		e = d
		goto e
	}
	goto j
g:
	if base.F64_gt(A, float64(0)) == 0 {
		d = e
		goto c
	}
	d = 1
	goto c
}
func Fn8206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, r, b, s, t, u, v, w, x, d, y, f, z, A, B, C int32
	var k, c, D, e, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, g, S, T, U, i, V, W, X, l, Y, Z, aa, h, n, o int32
	var p, ab, ac, ad, ae, af, q, ag, ah int32
	_ = W
	j = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 79819
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l1 == j {
		d = j
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 1468 {
		d = l1
		goto e
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79820
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79821
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	y = *(*int32)(unsafe.Add(a, _consts[62]))
	f = Fn15667(m, l3, y, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79822
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	A = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if A&1 != 0 {
		goto f
	}
	Fn4157(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79823
	C = 0
	k = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if f == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79824
	c = Fn2186(m, f, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79825
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79826
	e = Fn1741(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 3317766 < e {
		goto g
	}
	if e == -1383228885 {
		goto h
	}
	if e != 115029 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79828
	F = *(*int32)(unsafe.Add(a, _consts[63]))
	G = Fn1714(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	h = 89437572
d:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79838
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if d == n {
		goto c
	}
	p = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = base.I32_div_s(d-ac, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 79839
	ae = Fn8460(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = ae
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 32
	return q
a:
	return 0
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 79831
	g = Fn22911(m, 82569200)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79832
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn1584(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79833
	U = *(*int32)(unsafe.Add(a, _consts[64]))
	i = Fn1572(m, g, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79835
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto c
	}
	W = Fn1572(m, i, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79836
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	l = Fn1573(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79837
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	Z = Fn8458(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = Z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79829
	P = *(*int32)(unsafe.Add(a, _consts[65]))
	Q = Fn1714(m, c, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	h = 89437568
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79827
	L = *(*int32)(unsafe.Add(a, _consts[66]))
	N = Fn1714(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	h = 89437576
	goto d
g:
	if e == 3317767 {
		goto j
	}
	if e != 108511772 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 79830
	I = *(*int32)(unsafe.Add(a, _consts[67]))
	J = Fn1714(m, c, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	h = 89437512
	goto d
}
func Fn8769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, d, y, f, g, z, h, A, o, e, B, c, C int32
	var D, E, F, G, H, i, I, J, K, L, N, O, P, j, Q, R int32
	var S, T, U, V, p, q, W, X, Y, Z, k, aa, ab, ac, ad, ae int32
	var r, s, af, ag, l, n, ah, ai, aj, ak, al, am, t, an, ao int32
	var u int64
	_, _, _, _, _, _, _, _, _ = F, K, N, S, U, ab, ad, af, ai
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 359660561367044
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if l1 == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83741
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = Fn21028(m, l1, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83742
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83743
	g = Fn20799(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83745
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	h = Fn19197(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83746
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83748
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if f == 0 {
		goto b
	}
	e = Fn15613(m, f, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83749
	c = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83750
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83751
	E = *(*int32)(unsafe.Add(a, _consts[68]))
	F = Fn1723(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83752
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	i = Fn15667(m, e, H, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	K = Fn1723(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83754
	N = Fn1723(m, c, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83755
	P = *(*int32)(unsafe.Add(a, _consts[71]))
	j = Fn15667(m, e, P, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83756
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	R = *(*int32)(unsafe.Add(a, _consts[72]))
	S = Fn1723(m, c, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83757
	U = Fn1723(m, c, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83758
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	p = 89357844
	q = 83764
	W = Fn20800(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 3 {
		l = p
		n = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83759
	Y = Fn20800(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = Y + -2
	if k < 1 {
		l = p
		n = q
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 83760
	aa = *(*int32)(unsafe.Add(a, _consts[73]))
	ab = Fn1723(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83761
	ad = Fn1626(m, c, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83762
	if k == 1 {
		goto g
	}
	r = 40884
h:
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	af = Fn1723(m, c, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 89351096
	n = 83763
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = Fn1723(m, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 83765
	ak = Fn1573(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = ak
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 32
	return t
b:
	Fn22909(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	am = *(*int32)(unsafe.Add(a, _consts[68]))
	t = am
	goto i
g:
	r = 40880
	goto h
}
func Fn8918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, s, t, u, v, h, w, x, y, z int32
	var A, B, C, d, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, i, U, V, W, X, j, Y, Z, aa, ab, ac, ad int32
	var k, ae, af, ag, ah, l, ai, e, f, g, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	_, _, _, _, _, _, _, _, _, _, _, _ = n, t, x, A, O, R, W, Z, ac, ag, aj, am
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85208
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85209
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85210
	s = *(*int32)(unsafe.Add(a, _consts[75]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85211
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85212
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	v = *(*int32)(unsafe.Add(a, _consts[76]))
	h = Fn15667(m, l2, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85213
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	x = Fn1723(m, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85214
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	A = Fn1723(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85215
	C = *(*int32)(unsafe.Add(a, _consts[78]))
	d = Fn15667(m, l2, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85216
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85217
	E = *(*int32)(unsafe.Add(a, _consts[79]))
	F = Fn1952(m, d, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85218
	H = *(*int32)(unsafe.Add(a, _consts[80]))
	I = Fn2174(m, d, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85219
	K = Fn8919(m, b, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85220
	N = *(*int32)(unsafe.Add(a, _consts[81]))
	O = Fn1723(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = d
	f = 85222
	g = 85221
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	aj = Fn1723(m, c, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	al = *(*int32)(unsafe.Add(a, _consts[77]))
	am = Fn1723(m, c, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85238
	ao = Fn1573(m, c)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aq
		m.G0 = b + 32
		return ao
	}
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85234
	af = *(*int32)(unsafe.Add(a, _consts[82]))
	ag = Fn1723(m, c, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85235
	l = Fn1703(m, d, 4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	e = l
	f = 85237
	g = 85236
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85226
	T = *(*int32)(unsafe.Add(a, _consts[80]))
	i = Fn1716(m, d, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85227
	V = *(*int32)(unsafe.Add(a, _consts[83]))
	W = Fn1723(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85228
	j = Fn1703(m, d, i+1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85229
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Z = Fn1723(m, c, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85230
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[84]))
	ac = Fn1723(m, c, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85231
	k = Fn1706(m, d, 0, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	e = k
	f = 85233
	g = 85232
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85223
	Q = *(*int32)(unsafe.Add(a, _consts[85]))
	R = Fn1723(m, c, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = d
	f = 85225
	g = 85224
	goto b
}
func Fn9447(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, b, y, o, i, z, A, p, B, C, D, j, c, E, F int32
	var G, g, H, q, I, J, d, K, L, e, r, N, O, P, Q, R int32
	var s, S, T, U, V, W, k, X, f, Y, h, t, Z, aa, ab, ac int32
	var ad, l, ae, af, ag, ah, u, ai, aj, n, ak, al, am, an int32
	var v int64
	_, _ = w, ae
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		n = o
		goto e
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114279
	i = Fn22911(m, 82646704)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114280
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn3419(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114282
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == p {
		goto b
	}
	c = Fn3477(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114283
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114284
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(F < G) == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114285
	g = Fn3478(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114286
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	q = 0
	if g == q {
		e = q
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if base.B2i32(uint32(d+-1) < 7076)&base.B2i32(uint32(d+-841) < 4294966458)&(base.B2i32(uint32(d+-964) < 4294967179)&base.B2i32(uint32(d+-3637) < 4294964629))&base.B2i32(uint32(d+-3983) < 4294966952)&(base.B2i32(uint32(d+-6483) < 4294964798)&base.B2i32(uint32(d+-7075) < 4294966706)) != 0 {
		e = g
		goto d
	}
	K = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114287
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	N = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if N&1 != 0 {
		goto h
	}
	Fn5900(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
h:
	P = *(*int32)(unsafe.Add(a, _consts[87]))
	if r == P {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114288
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Q = Fn9440(m, b, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114289
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if e == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114290
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+100))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114291
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X == 0 {
		goto c
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114292
	f = Fn9448(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114293
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114294
	t = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+128))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, h, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114296
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto b
	}
	ae = Fn3413(m, l, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114284
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ag < ah {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114297
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn9444(m, b, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = aj
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114298
	ak = Fn12484(m, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 32
	return ak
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
func Fn10060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, b, y, i, o, z, A, B, C, D, d, j, k, E, F int32
	var G, H, I, l, J, K, L, c, N, p, O, P, Q, R, S, q int32
	var T, U, V, f, W, g, X, Y, Z, aa, h, ab, e, ac, n, ad int32
	var ae, r, af, ag, ah, ai, s, aj, ak, al, am, an, ao int32
	var t, u, v float64
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == w {
		d = l1
		goto c
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 174285
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174286
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+192))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174287
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn12395(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174289
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	F = Fn12321(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174291
	l = F
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if d == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	c = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174295
	t = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	u = base.F64_add(t, t)
	p = Fn13684(m, u, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174297
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+120))
	m.T0[R].(func(*base.Module, int32, int32))(m, c, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174298
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+192))
	f = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174299
	g = Fn22911(m, 83039216)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174300
	v = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = v
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174302
	if f == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+192))
	h = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174303
	e = Fn22911(m, 83109704)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174305
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	ad = Fn1702(m, n, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174306
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(ad)
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = base.I32_div_s(e-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174308
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if h == s {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+120))
	m.T0[al].(func(*base.Module, int32, int32))(m, h, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174292
	H = Fn12321(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174294
	l = H
	goto e
}
func Fn10498(m *base.Module) {
	a := m.M
	var y, z, b, A, r, B, f, C, g, D, s, E, F, t, u, G int32
	var H, h, I, J, K, L, v, w, i, N, O, j, P, Q, k, R int32
	var d, S, x, T, l, U, V, W, n, e, X, Y, Z, o, aa, c int32
	var ab, ac, ad, ae, p, af, ag, ah, ai, aj int32
	var q int64
	_, _ = y, ai
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 20199231193094
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	r = *(*int32)(unsafe.Add(a, _consts[88]))
	if r&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = r | 1
	Fn10498(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4704
	f = Fn5123(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4705
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn5127(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4706
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	s = Fn5133(m, f, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4707
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	F = *(*int32)(unsafe.Add(a, _consts[89]))
	t = 1
	u = Fn5102(m, F, 0, s, t, -1, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4708
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	H = *(*int32)(unsafe.Add(a, _consts[90]))
	h = Fn5116(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4709
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	Fn5103(m, f, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4710
	K = *(*int32)(unsafe.Add(a, _consts[91]))
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	v = 1
	w = 0
	i = Fn5117(m, K, L, v, v, w, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4711
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn5103(m, h, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4712
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	P = *(*int32)(unsafe.Add(a, _consts[93]))
	Q = *(*int32)(unsafe.Add(a, _consts[94]))
	k = Fn5117(m, P, Q, 1, 3, j, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4713
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	d = Fn5126(m, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4714
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	x = Fn5133(m, k, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4715
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	l = Fn5141(m, x, -536870849)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4716
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	Fn5103(m, i, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4717
	Fn5103(m, k, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4718
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	e = Fn5107(m, n, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4719
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn5109(m, e, 9, 14)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4720
	Fn5109(m, e, 32, 33)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4721
	o = Fn5120(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4722
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	c = Fn5134(m, o, -536870870)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn5103(m, d, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4724
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn5103(m, l, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4725
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn5103(m, o, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4726
	p = Fn5124(m, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4727
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn5103(m, c, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4728
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn5103(m, p, g)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		ai = 0
		*(*int32)(unsafe.Add(a, _consts[95])) = u
		aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = aj
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn10845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, s, b, t, h, e, u, v, w, x, c, y, z, A, B, C int32
	var D, E, F, G, f, H, n, I, J, K, L, N, g, i, O, P int32
	var j, d, Q, o, R, S, T, p, U, V, W, X, k, Y, Z, q int32
	var aa, ab, ac, ad, r, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap int32
	var aq float64
	l = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 529689726681092
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == l {
		goto b
	}
	e = Fn10721(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123330
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+224))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 123331
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123332
	z = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123333
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	f = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123334
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	n = 0
	if f == n {
		g = n
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if 4294967287 < uint32(K+-6029) {
		g = f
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123336
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	O = Fn10726(m, i, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123338
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	d = Fn10703(m, j, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123339
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123340
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+184))
	p = m.T0[T].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123341
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123342
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+188))
	k = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123344
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	aq = Fn15477(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123345
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	q = Fn12062(m, aq)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123346
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+192))
	r = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l1, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123347
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+148))
	m.T0[ah].(func(*base.Module, int32, int32))(m, d, r)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 123332
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+108))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ao
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn10919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, v, b, w, x, y, z, A, B, c, C, f, D, E, g, F int32
	var h, G, i, H, d, I, J, K, j, L, N, O, p, q, P, Q int32
	var R, k, S, T, r, U, V, W, X, s, e, Y, Z, aa, l, ab int32
	var ac, ad, t, ae, af, ag, n, ah, ai int32
	var u int64
	_, _ = N, ac
	o = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 322865576542212
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if l1 == o {
		c = o
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if z&-2 == 1458 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75174
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75175
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	C = *(*int32)(unsafe.Add(a, _consts[96]))
	f = Fn15667(m, l3, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75176
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	E = *(*int32)(unsafe.Add(a, _consts[97]))
	g = Fn15667(m, l3, E, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75177
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75178
	h = Fn10754(m, c, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75179
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn10754(m, c, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 75180
	d = Fn22911(m, 82569200)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75181
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn1584(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75182
	K = *(*int32)(unsafe.Add(a, _consts[98]))
	j = Fn1572(m, d, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75184
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	N = Fn1572(m, j, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75185
	q = Fn1573(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75186
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Q = Fn8458(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = Q
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 32
	return n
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
e:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 75192
	e = Fn22911(m, 82569200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75193
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn1584(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75194
	aa = *(*int32)(unsafe.Add(a, _consts[98]))
	l = Fn1572(m, e, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75196
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto b
	}
	ac = Fn1572(m, l, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75197
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	t = Fn1573(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75198
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	af = Fn8458(m, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = af
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75187
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	k = Fn10758(m, c, h, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75188
	T = *(*int32)(unsafe.Add(a, _consts[99]))
	r = Fn15667(m, l3, T, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 75190
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if k == 0 {
		goto b
	}
	Fn9681(m, k, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 75191
	W = Fn8460(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = W
	goto d
}
func Fn11137(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var y, z, b, A, c, B, C, D, E, d, F, o, j, k, e, G int32
	var H, I, J, K, f, L, N, O, g, P, Q, R, S, p, T, q int32
	var h, r, U, V, W, i, X, Y, Z, aa, s, ab, t, u, ac, ad int32
	var ae, af, v, ag, w, ah, ai, l, aj, ak int32
	var al, am, x, n float64
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 190726
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	c = Fn22911(m, 83045880)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190727
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = float64(1)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = float64(3)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = float64(2)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190728
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190729
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+192))
	d = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190731
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == o {
		goto b
	}
	k = j
	e = 0
c:
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+116))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J+-1 <= e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190733
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+100))
	g = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190735
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if uint32(S+-7485) < 2 {
		q = g
		goto e
	}
	p = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	q = p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190737
	al = *(*float64)(unsafe.Add(a, uint32(q)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	r = e + 1
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+100))
	i = m.T0[W].(func(*base.Module, int32, int32) int32)(m, h, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190739
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+16))
	if uint32(aa+-7485) < 2 {
		t = i
		goto f
	}
	s = Fn25607(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	t = s
f:
	am = *(*float64)(unsafe.Add(a, uint32(t)+8))
	x = base.F64_add(am, float64(-3))
	n = base.F64_add(al, float64(3))
	if base.F64_gt(x, n) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 190740
	u = Fn12063(m, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190741
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190742
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+192))
	v = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, u)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190743
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	w = Fn13825(m, base.F64_sub(x, n))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190744
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	Fn11134(m, b, v, l2, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190731
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l != 0 {
		k = l
		e = r
		goto c
	}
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
a:
	return
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	m.G0 = b + 32
	return
}
func Fn11515(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, e, w, x, y, d, z, f, A, g, B, C, D int32
	var E, F, G, H, I, J, o, K, L, c, N, h, O, P, Q, p int32
	var R, S, T, i, j, U, k, V, W, X, Y, Z, l, aa, ab, ac int32
	var n, ad, ae, af, q, ag, ah, ai, aj, ak, r, al, am, an, ao, ap int32
	var s int64
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 370196116144133
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	e = Fn22911(m, 82510672)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86194
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	x = Fn25510(m, 82509136)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = Fn22907(m, x, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86195
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	f = Fn22911(m, 82509904)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86196
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	g = Fn22911(m, 82509392)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86197
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	C = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn413(m, g, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86198
	E = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn419(m, f, E, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = base.I32_div_s(d-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	o = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86199
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	K = Fn25510(m, 82509136)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = Fn22907(m, K, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	h = Fn22911(m, 82509392)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86201
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	P = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn413(m, h, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 0
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = base.I32_div_s(c-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(p)
	i = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86202
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	j = Fn22911(m, 82509904)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86203
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = Fn22911(m, 82509392)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86204
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	W = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn413(m, k, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86205
	Y = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn419(m, j, Y, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86206
	n = Fn22911(m, 82509392)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86207
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	ae = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn413(m, n, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = 0
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86208
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aj = Fn409(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = 0
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = base.I32_div_s(d-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	Fn428(m, e, d)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = ap
		m.G0 = b + 48
		return e
	}
a:
	return 0
}
func Fn11658(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, c, t, e, u, v, w, x, y, z, A int32
	var d, B, C, D, E, F, G, f, H, g, I, J, K, L, N, k int32
	var O, P, Q, R, S, T, U, V, W, h, X, Y, Z, l, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, i, aj, j, ak, al, am, an, ao, n int32
	var ap, aq, ar, as, at, au int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 86582
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = Fn25510(m, 82509136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn22907(m, r, 7)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86583
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82509392)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86584
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	v = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn413(m, e, v)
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
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 86585
	B = Fn415(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86586
	f = Fn22911(m, 82509904)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86587
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn22911(m, 82509392)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86588
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	J = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn413(m, g, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86589
	L = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn419(m, f, L, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = base.I32_div_s(c-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 86590
	R = Fn415(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86591
	h = Fn22911(m, 82509392)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86592
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Y = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn413(m, h, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86593
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	ad = Fn415(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86594
	i = Fn22911(m, 82509904)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86595
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = Fn22911(m, 82509392)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	al = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn413(m, j, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 86597
	an = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn419(m, i, an, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = 0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = base.I32_div_s(c-aq, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ap+ar))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 86598
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	as = Fn409(m, c)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = au
		m.G0 = b + 32
		return as
	}
a:
	return 0
}
func Fn12806(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, g, c, e, C, D, f, E, F, G, H, h, I, d int32
	var J, K, L, N, O, P, Q, R, S, T, U, i, V, W, X, Y int32
	var Z int32
	_, _, _ = G, K, R
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184652
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l0 == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184653
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	n = *(*int32)(unsafe.Add(a, _consts[111]))
	if l0 == n {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[113]))
	if l0 == o {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	if l0 == p {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[117]))
	if l0 == q {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[119]))
	if l0 == r {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, _consts[121]))
	if l0 == s {
		goto j
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[123]))
	if l0 != u {
		g = t
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[124]))
	c = v
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184654
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184655
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184656
	f = Fn1572(m, e, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184658
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[125]))
	G = Fn1572(m, f, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184659
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn1573(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn22911(m, 83072288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184662
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	N = *(*int32)(unsafe.Add(a, _consts[119]))
	O = *(*int32)(unsafe.Add(a, _consts[121]))
	P = *(*int32)(unsafe.Add(a, _consts[123]))
	Q = base.B2i32(l0 == L) | base.B2i32(l0 == N) | base.B2i32(l0 == O) | base.B2i32(l0 == P)
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 793121545781248
	T = Fn398(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = base.I32_div_s(d-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 48
	return d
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
d:
	c = g
	goto b
e:
	B = *(*int32)(unsafe.Add(a, _consts[112]))
	g = B
	goto d
f:
	A = *(*int32)(unsafe.Add(a, _consts[114]))
	c = A
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[116]))
	c = z
	goto b
h:
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	c = y
	goto b
i:
	x = *(*int32)(unsafe.Add(a, _consts[120]))
	c = x
	goto b
j:
	w = *(*int32)(unsafe.Add(a, _consts[122]))
	c = w
	goto b
a:
	return 0
}
func Fn12889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, b, x, f, y, z, A, B, c, C, D, k, i, l, E int32
	var g, F, n, G, H, I, o, J, j, K, L, N, d, O, p, P int32
	var Q, R, S, T, U, V, W, h, X, Y, Z, aa, q, ab, e, ac int32
	var ad, ae, af, ag, ah, r, ai, aj, ak, al, am, an, ao, ap, aq, s int32
	var t, ar, as, at, au, av int32
	var u int64
	_, _ = v, ap
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 704975931965444
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	f = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164141
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn1584(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164142
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164143
	A = Fn1709(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 1 {
		goto d
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164144
	C = Fn1709(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = c + 2
	if C <= k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164145
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	l = Fn1706(m, l1, c, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164147
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if i == 0 {
		goto b
	}
	g = Fn3383(m, i, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164148
	if g == n {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-862) < 26 {
		j = g
		goto f
	}
	o = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	j = o
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164149
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+224))
	d = m.T0[N].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164150
	if d == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164151
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164152
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+104))
	h = m.T0[W].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164154
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+16))
	if uint32(aa+-7291) < 34 {
		e = h
		goto h
	}
	q = Fn25607(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	e = q
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164155
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+104))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, e, l1, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164156
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn12938(m, l0, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164157
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+100))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, r, l1, c, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = al
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	t = s + c
	ar = Fn1709(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if t < ar {
		c = t
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn12938(m, l0, f)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = au
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 164159
	an = Fn1702(m, l1, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn1586(m, f, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = 1
	goto i
}
func Fn13269(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, z, b, A, B, C, D, E, F, c, G, H, I, J, K, d int32
	var L, N, O, i, g, P, j, n, k, o, Q, R, l, S, e, T int32
	var f, U, p, V, W, X int32
	var q int64
	var r, s, Y, Z, aa, t, ab, ac, ad, u, v, w, x, ae, y float64
	h = 0
	z = m.G0
	b = z - 64
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 488793048088580
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	if l1 == h {
		c = h
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if D&-2 == 4360 {
		c = l1
		goto c
	}
	E = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l6 == 0 {
		d = h
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if 4294967293 < uint32(I+-5089) {
		d = l6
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113809
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	s = *(*float64)(unsafe.Add(a, uint32(c)+16))
	Y = *(*float64)(unsafe.Add(a, uint32(c)+40))
	Z = *(*float64)(unsafe.Add(a, uint32(c)+32))
	Fn13234(m, d, l4, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113810
	Fn13221(m, d, l4, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113811
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l5
	if l5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113812
	O = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 672119432151041
	g = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	if g == O {
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113813
	if j == P {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113814
	aa = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113816
	if k == n {
		goto b
	}
	o = Fn12183(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113817
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113818
	Fn13222(m, d, aa, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113819
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l = Fn12968(m, l5)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l == 0 {
		u = l2
		v = l3
		w = r
		x = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113820
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	e = Fn22911(m, 83108928)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113821
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = r
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = s
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113822
	f = Fn12117(m, l, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113823
	if f == p {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(f)+32))
	if base.F64_le(t, float64(0)) != 0 {
		goto f
	}
	ab = *(*float64)(unsafe.Add(a, uint32(f)+24))
	ac = *(*float64)(unsafe.Add(a, uint32(f)+16))
	ad = *(*float64)(unsafe.Add(a, uint32(f)+8))
	u = ad
	v = ac
	w = t
	x = ab
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113824
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113825
	y = float64(0.5)
	Fn13259(m, d, u, v, x, w, base.F64_mul(Z, y), base.F64_mul(Y, y), ae)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 64
	return
a:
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
}
func Fn13352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, b, D, E, F, G, H, k, h, I, l, c, e, d, J int32
	var K, L, n, N, o, O, P, Q, p, q, R, S, T, U, r, i int32
	var V, W, s, f, X, Y, Z, aa, ab, t, u, ac, ad, v, g, ae int32
	var af, ag, ah, ai, w, x, aj, ak, y, j, al, am, z, an, ao int32
	var A int64
	B = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 109371342192645
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25466
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
c:
	Fn22909(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-2213) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25466
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	c = l1
	e = k
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if e == 0 {
		goto c
	}
	if e == d {
		goto g
	}
	if d == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if base.B2i32(uint32(L+-2451) < 2) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25468
	n = Fn13414(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25470
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = Fn13414(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25471
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	P = Fn3990(m, n, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25472
	R = Fn3990(m, p, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if T != U {
		goto b
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25474
	if i == 0 {
		goto c
	}
	V = Fn3892(m, i, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25476
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+80))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, f, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25477
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	ac = Fn13351(m, b, u, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25479
	v = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+80))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, v)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25480
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	aj = Fn13351(m, b, x, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25482
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto c
	}
	if base.B2i32(j == y) == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if al == am {
		z = 1
		goto h
	}
b:
	z = 0
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 48
	return z
e:
	h = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25466
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if h == 0 {
		goto c
	}
	c = h
	e = l
	goto f
a:
	return 0
}
func Fn14130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, u, d, v, w, e, x, y, f, z, A, j, B int32
	var k, C, D, E, l, g, h, n, F, i, o, G, H, p, c, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var q int64
	_, _, _, _, _, _, _, _ = L, O, T, V, Y, ae, ah, aj
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 326580723253252
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if l2 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76039
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	u = *(*int32)(unsafe.Add(a, _consts[126]))
	d = Fn15667(m, l2, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76040
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	w = *(*int32)(unsafe.Add(a, _consts[41]))
	e = Fn15667(m, l2, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76041
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = *(*int32)(unsafe.Add(a, _consts[127]))
	f = Fn15667(m, l2, y, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76042
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[128]))
	j = Fn15667(m, l2, A, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76043
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int32)(unsafe.Add(a, _consts[129]))
	if k&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = k | 1
	Fn14131(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76045
	D = Fn1709(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 1 {
		p = 0
		goto e
	}
	l = 0
	g = l
	h = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76046
	n = Fn1702(m, d, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 42 {
		goto g
	}
	if n != 35 {
		i = h
		goto h
	}
g:
	i = h + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	o = g + 1
	G = Fn1709(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o < G {
		g = o
		h = i
		goto f
	}
	p = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76047
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	c = Fn22911(m, 82569200)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76048
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76049
	K = *(*int32)(unsafe.Add(a, _consts[130]))
	L = Fn1723(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76050
	O = Fn1626(m, c, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76051
	Q = Fn1708(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76052
	S = *(*int32)(unsafe.Add(a, _consts[131]))
	T = Fn1723(m, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76053
	V = Fn1723(m, c, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76054
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	X = *(*int32)(unsafe.Add(a, _consts[132]))
	Y = Fn1723(m, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76055
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aa = *(*int32)(unsafe.Add(a, _consts[133]))
	ab = Fn1714(m, aa, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 76056
	ad = *(*int32)(unsafe.Add(a, _consts[134]))
	ae = Fn1723(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
i:
	if f == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 76057
	ag = *(*int32)(unsafe.Add(a, _consts[135]))
	ah = Fn1723(m, c, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76058
	aj = Fn1723(m, c, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 76059
	al = Fn1573(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 32
	return al
b:
	Fn22909(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, Q, b, R, k, S, e, x, T, y, l, U, z, A, B, C int32
	var n, o, p, D, E, F, G, V, q, W, X, Y, r, Z, s, f int32
	var aa, t, H, I, d, J, g, h, u, ab, i, ac, ad, c, K, L int32
	var ae, v, j, af, ag, ah, ai, N, aj, O, ak, w, al, am, an, ao int32
	P = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == P {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 143196
	if l2 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = l4 - S
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = l3 + T + -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if U == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = z*y + A
	o = z*l3 + A
	p = l + e
	D = e + x + -1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143202
	E = D + l
	if p < E {
		goto g
	}
	F = E
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143203
	if o < n {
		goto i
	}
	G = n
j:
	Fn7834(m, k, l1, F, G)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143205
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	W = Fn3474(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 143206
	if l2 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143209
	r = l3 + Y + -1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if Z != 0 {
		goto k
	}
	s = 6
l:
	f = r + int32(uint32(s)>>1)
	Fn14225(m, l2, l1, r, l4, f, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143210
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t == 0 {
		goto b
	}
	H = s + r
	I = 0
	d = I
	J = t
	g = l4
	h = l4
	u = I
m:
	ab = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if ab <= d {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143211
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143212
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ac <= d {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32((i+15)&-4+u)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 143213
	c = ad + l4
	if g < c {
		goto p
	}
	K = c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143214
	if c < h {
		goto r
	}
	L = c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143215
	Fn14225(m, l2, l1, f, c, H, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143217
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if v == 0 {
		goto b
	}
	j = Fn3618(m, v, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143220
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+16))
	if 4294967293 < uint32(ai+-6333) {
		O = j
		goto t
	}
	N = Fn25607(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	O = N
t:
	Fn14197(m, O, l1, l2, H, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143210
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if w != 0 {
		d = d + 1
		J = w
		g = K
		h = L
		u = u + 4
		goto m
	}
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
o:
	Fn22930(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 32
	return
n:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 143221
	Fn14225(m, l2, l1, f, g, f, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
e:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = e + x + C + -1
	o = C + e
	p = B*l3 + l
	D = B * y
	goto f
g:
	F = p
	goto h
i:
	G = o
	goto j
a:
	return
k:
	s = 4
	goto l
p:
	K = g
	goto q
r:
	L = h
	goto s
}
func Fn14292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, b, w, c, x, h, y, z, k, A, B, C, i, D, E int32
	var l, F, G, H, I, J, d, K, L, N, O, f, j, P, g, Q int32
	var R, n, S, o, T, U, V, p, W, q, X, Y, Z, r, aa, e int32
	var s, ab, ac, ad, t, ae, af int32
	_, _, _ = u, U, Y
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 105710
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	c = Fn22911(m, 83140472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105711
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = Fn22911(m, 82646704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105712
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn3419(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105713
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	i = Fn22911(m, 82646704)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105714
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn3419(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if l0 == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105715
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	I = Fn1709(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105716
	d = Fn22911(m, 82569200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105717
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105718
	N = Fn1709(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 1 {
		goto e
	}
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105719
	j = Fn1702(m, l0, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	switch j + -10 {
	case 0:
		goto g
	case 1, 2:
		goto d
	case 3:
		e = f
		goto b
	default:
	}
	if j != 92 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105720
	g = f + 1
	Q = Fn1709(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105721
	n = Fn1702(m, l0, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	switch n + -108 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 6:
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105723
	U = Fn1586(m, d, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105718
	s = e + 1
	ab = Fn1709(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if s < ab {
		f = s
		goto f
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105728
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	Fn14293(m, c, d, t, l1, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	m.G0 = b + 32
	return c
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105727
	r = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Fn14293(m, c, d, r, l1, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = f
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105726
	Y = Fn1586(m, d, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = f
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105725
	q = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	Fn14293(m, c, d, q, l1, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = g
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105724
	p = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn14293(m, c, d, p, l1, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = g
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105722
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn14293(m, c, d, o, l1, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = g
	goto b
}
func Fn14549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, t, b, u, f, o, p, q, v, w, g, x, h, y, i, z int32
	var A, B, C, j, D, k, E, c, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, e, l, Z, aa, ab int32
	var ac, ad, ae, af, d, r, s, ag, ah, ai, aj, ak, al int32
	_ = ab
	n = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 189773129973764
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = f
	q = o
f:
	v = Fn1709(m, p)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44187
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = Fn1702(m, g, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if 127 < h {
		goto d
	}
	if h == 95 {
		goto d
	}
	if 4294967269 < uint32(h&-33+-91) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44190
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Fn1702(m, i, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if uint32(A+-58) < 4294967286 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44192
	Fn14543(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44185
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		p = j
		q = D
		goto f
	}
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44194
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn1706(m, k, o, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 44195
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44196
	G = *(*int32)(unsafe.Add(a, _consts[139]))
	H = Fn1736(m, c, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
	e = 89442184
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44202
	Z = Fn22911(m, 83152256)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[140]))
	ad = *(*int32)(unsafe.Add(a, _consts[141]))
	d = Z
	r = ac
	s = ad
j:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = base.I32_div_s(d-ai, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ah+aj))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	m.G0 = b + 32
	return d
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44204
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ae = Fn22911(m, 83152256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
	r = 0
	s = l
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44197
	J = *(*int32)(unsafe.Add(a, _consts[142]))
	K = Fn1736(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		e = 89442180
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44198
	N = *(*int32)(unsafe.Add(a, _consts[143]))
	O = Fn1736(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		e = 89442176
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44199
	Q = *(*int32)(unsafe.Add(a, _consts[144]))
	R = Fn1736(m, c, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		e = 89442172
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44200
	T = *(*int32)(unsafe.Add(a, _consts[145]))
	U = Fn1736(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		e = 89442168
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44201
	W = *(*int32)(unsafe.Add(a, _consts[146]))
	X = Fn1736(m, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto i
	}
	e = 89442164
	goto c
}
func Fn14606(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, x, b, y, k, z, r, e, l, A, B, s, C, D, i, t int32
	var n, c, E, F, G, H, I, o, J, K, L, N, O, P, j, u int32
	var Q, p, R, S, T, v, U, q, f, V, W, X, w, d, Y, Z int32
	var aa, ab, g, ac, ad, ae, af, ag int64
	_ = W
	h = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 207206402228227
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == h {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = z + -22
	if r < 0 {
		d = h
		goto b
	}
	e = r
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48245
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e < A+-65557 {
		d = h
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48246
	aa = Fn14607(m, l0, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if aa == 101010256 {
		goto e
	}
	if base.B2i32(e < 1) == 0 {
		e = e + -1
		goto d
	}
	d = h
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return d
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48247
	s = Fn14608(m, l0, e+10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48248
	ab = Fn14607(m, l0, e+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	i = 0
	t = s
	g = ab
g:
	if g < 0 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48249
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto c
	}
	ac = int64(*(*int32)(unsafe.Add(a, uint32(n)+8)))
	if ac < g+46 {
		d = i
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 48250
	c = base.I32_wrap_i64(g)
	ad = Fn14607(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if ad != 33639248 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48251
	F = Fn14608(m, l0, c+10)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48252
	ae = Fn14607(m, l0, c+20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48253
	af = Fn14607(m, l0, c+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48254
	o = Fn14608(m, l0, c+28)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48255
	K = Fn14608(m, l0, c+30)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48256
	N = Fn14608(m, l0, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48257
	ag = Fn14607(m, l0, c+42)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48258
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto c
	}
	u = c + 46
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Q < o+u {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48259
	p = Fn22911(m, 82575928)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48260
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	S = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if S&1 != 0 {
		goto h
	}
	Fn2562(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48261
	v = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	Fn2160(m, p, j, u, o, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48262
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	f = Fn22911(m, 83156792)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48264
	if q == 0 {
		goto c
	}
	W = Fn3462(m, q, p, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = t + -1
	if w != 0 {
		t = w
		g = base.I64_extend32_s(g) + base.I64_extend_i32_u(o) + base.I64_extend_i32_u(K) + base.I64_extend_i32_u(N) + 46
		goto g
	}
f:
	d = 1
	goto b
a:
	return 0
}
func Fn14980(m *base.Module) int32 {
	a := m.M
	var i, j, b, k, f, l, n, o, g, p, q, r, c, s, t, u int32
	var v, w, x, y, d, e, z, A, B, C, h, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64387
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = *(*int32)(unsafe.Add(a, _consts[149]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = f | 1
	Fn14981(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64388
	n = Fn25522(m, 83169976)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64389
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	q = Fn25510(m, 83183456)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 9)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64390
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	t = Fn15630(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64391
	e = Fn22911(m, 83202184)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64392
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn15624(m, e, 0, A, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64393
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	G = Fn15629(m)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64394
	N = Fn8998(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64395
	T = *(*int32)(unsafe.Add(a, _consts[151]))
	U = Fn18056(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = base.I32_div_s(c-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64396
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if aa&1 != 0 {
		goto c
	}
	Fn20997(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[153]))
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = base.I32_div_s(c-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64397
	ah = Fn15626(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = base.I32_div_s(c-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64398
	an = Fn12284(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	as = base.I32_div_s(c-ar, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aq+as))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64399
	at = Fn15631(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = base.I32_div_s(c-ax, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aw+ay))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64400
	az = Fn15228(m, g, c)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aB
		m.G0 = b + 32
		return az
	}
a:
	return 0
}
func Fn15142(m *base.Module) {
	a := m.M
	var f, C, b, i, j, n, g, o, p, q, D, E, F, G, H, I int32
	var r, s, e, c, h, d, J, K, t, L, N, u, O, P, Q, R int32
	var S, v, T, w, U, V, W, X, Y, Z, x, y, z, k, A, B int32
	var aa, l, ab, ac, ad, ae int32
	var af int64
	_ = D
	f = 0
	C = m.G0
	b = C - 208
	m.G0 = b
	i = b + 188
	j = b + 192
	n = -1
	g = f
	o = f
	p = f
	q = f
d:
	if n == 1 {
		e = g
		c = o
		h = p
		d = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 51274
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	F = Fn25522(m, 83178024)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	Fn1612(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	r = b + 8
	s = b + 4
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	e = b + 180
	c = i
	h = 0
	d = j
e:
	if h != 0 {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if J != 0 {
		u = 51279
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 51275
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	t = Fn22911(m, 83350360)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = 51276
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 51277
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn21494(m, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	u = 51278
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	O = Fn25522(m, 83178024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn1614(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 208
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto i
b:
	goto j
a:
	Z = int32(m.ExcTag)
	af = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(S)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if h != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	T = 0
	w = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = T
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = 51280
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	U = Fn25522(m, 83178024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn1614(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 51281
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn22925(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn95(m, v, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	x = int32(af)
	m.G0 = b
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(x+y)))
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	A = b + y
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if B == 0 {
		goto c
	}
	if A == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa == A {
		goto n
	}
	l = 0
o:
	if l != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+204))
		ac = *(*int32)(unsafe.Add(a, uint32(b)+200))
		ad = *(*int32)(unsafe.Add(a, uint32(b)+196))
		n = l
		g = ad
		o = ac
		p = z
		q = ab
		goto d
	}
	Fn95(m, k, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = B
	goto o
}
func Fn15234(m *base.Module) int32 {
	a := m.M
	var l, n, b, o, h, p, q, r, s, t, u, v, c, w, x, y int32
	var z, A, B, C, d, e, D, E, F, i, G, H, I, J, K, L int32
	var N, O, P, f, Q, R, S, j, T, U, V, W, X, Y, Z, aa int32
	var ab, g, ac, ad, ae, af, k, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80097
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	h = *(*int32)(unsafe.Add(a, _consts[156]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = h | 1
	Fn15233(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80098
	q = Fn25522(m, 83184552)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn1569(m, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80099
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	u = Fn25510(m, 83183456)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = Fn22907(m, u, 8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80100
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	x = Fn15630(m)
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
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80101
	e = Fn22911(m, 83202184)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80102
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	E = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn15622(m, e, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80103
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	J = Fn15626(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80104
	f = Fn22911(m, 83202184)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80105
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	R = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn15622(m, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80106
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	W = Fn15626(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = base.I32_div_s(c-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80107
	g = Fn22911(m, 83202184)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ad = *(*int32)(unsafe.Add(a, _consts[159]))
	ae = *(*int32)(unsafe.Add(a, _consts[160]))
	Fn15624(m, g, 1, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = 0
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80109
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	aj = Fn15626(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = base.I32_div_s(c-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80110
	ap = Fn15631(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	au = base.I32_div_s(c-at, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(as+au))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80111
	av = Fn15228(m, b, c)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ax
		m.G0 = b + 32
		return av
	}
a:
	return 0
}
func Fn15681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, B, b, C, o, D, d, E, p, F, e, G, f, H, I, J int32
	var K, L, N, O, q, P, g, Q, h, r, R, s, S, i, c, T int32
	var t, u, U, V, W, X, j, Y, Z, aa, v, ab, k, l, ac, n int32
	var w, ad, x, ae, y, af, ag, ah int32
	var z int64
	A = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 428324203528197
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	o = Fn15723(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99728
	d = Fn15724(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99729
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99730
	p = Fn1732(m, d, 44)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99731
	e = Fn1703(m, d, p+1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn2179(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99735
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	I = Fn1709(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99736
	K = Fn15725(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	if o != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99738
	N = Fn15725(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99739
	q = Fn15722(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	g = Fn22911(m, 82955784)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99742
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	r = Fn12888(m, h, float64(-2))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99743
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	Fn10368(m, g, q, l1, r, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99744
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = Fn22911(m, 82956048)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99745
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4626322717216342016
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4627448617123184640
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = base.I32_div_s(c-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99747
	if i == j {
		goto b
	}
	Fn3599(m, i, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99749
	v = Fn15722(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99750
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = Fn22911(m, 82955784)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99752
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n == 0 {
		goto b
	}
	w = Fn12888(m, n, float64(-2))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99753
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	Fn10368(m, l, v, l1, w, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99755
	if k == y {
		goto b
	}
	Fn3599(m, k, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 99748
	Fn15690(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
d:
	if o != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 99737
	Fn15688(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32 {
	a := m.M
	var A, B, b, C, p, D, E, c, q, F, G, H, d, I, J, g int32
	var K, r, L, s, N, O, P, Q, t, R, S, e, u, h, v, f int32
	var i, T, w, U, x, V, W, X, y, j, Y, z, Z, aa, ab, k int32
	var ac, ad int32
	var l, n, o int64
	var ae, af, ag float64
	_, _, _ = A, O, W
	A = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	if l2 != 0 {
		c = l2
		goto e
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188280
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	D = Fn16196(m, l1, l3, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, _consts[161]))
	if q == F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[162]))
	if q == G {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto b
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188281
	d = Fn22911(m, 82646704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188282
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3419(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188283
	g = Fn22911(m, 83230064)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	r = Fn16143(m, l0, c, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188285
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	ae = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn16194(m, g, r, s, c, ae)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188286
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188287
	O = Fn3413(m, d, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188288
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	t = *(*int32)(unsafe.Add(a, _consts[163]))
	if t&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = t | 1
	Fn16080(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188289
	S = 0
	e = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == S {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u < 1 {
		k = d
		goto d
	}
	h = (e + 15) & -4
	v = u
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188290
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == c {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188291
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	i = Fn22911(m, 83230064)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188292
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	w = Fn16143(m, l0, f, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188293
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	af = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn16194(m, i, w, x, f, af)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188294
	W = Fn3413(m, d, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	y = v + -1
	if y != 0 {
		h = h + 4
		v = y
		goto g
	}
	k = d
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	m.G0 = b + 48
	return k
a:
	return 0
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
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188295
	j = Fn22911(m, 83230064)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188296
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	ag = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn16194(m, j, l1, z, c, ag)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188297
	aa = Fn3704(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = aa
	goto d
}
func Fn16591(m *base.Module) {
	a := m.M
	var o, p, b, q, e, r, s, n, t, u, v, f, w, x, y, z int32
	var A, B, g, C, D, E, F, G, H, h, I, J, K, L, N, O int32
	var i, P, Q, R, S, T, U, j, V, W, X, Y, Z, aa, k, ab int32
	var ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, ao, l, ap int32
	var aq, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104329
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	e = Fn22911(m, 83247096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104330
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = *(*int32)(unsafe.Add(a, _consts[165]))
	n = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = base.I32_div_s(e-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[166])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104331
	f = Fn22911(m, 83247096)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104332
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	x = *(*int32)(unsafe.Add(a, _consts[167]))
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(f-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, _consts[168])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104333
	g = Fn22911(m, 83247096)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104334
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	D = *(*int32)(unsafe.Add(a, _consts[169]))
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(g-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, _consts[170])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104335
	h = Fn22911(m, 83247096)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104336
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	J = *(*int32)(unsafe.Add(a, _consts[171]))
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = base.I32_div_s(h-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, _consts[172])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104337
	i = Fn22911(m, 83247096)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104338
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Q = *(*int32)(unsafe.Add(a, _consts[173]))
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = base.I32_div_s(i-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, _consts[174])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104339
	j = Fn22911(m, 83247096)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104340
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	W = *(*int32)(unsafe.Add(a, _consts[175]))
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = base.I32_div_s(j-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	*(*int32)(unsafe.Add(a, _consts[176])) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104341
	k = Fn22911(m, 83247096)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104342
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	ac = *(*int32)(unsafe.Add(a, _consts[177]))
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = base.I32_div_s(k-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, _consts[178])) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104343
	d = Fn22911(m, 83247096)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104344
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ai = *(*int32)(unsafe.Add(a, _consts[179]))
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = base.I32_div_s(d-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, _consts[180])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104345
	an = Fn25510(m, 83247096)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = Fn22907(m, an, 8)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[166]))
		as = *(*int32)(unsafe.Add(a, _consts[2]))
		at = *(*int32)(unsafe.Add(a, _consts[3]))
		au = base.I32_div_s(l-at, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(as+au))) = uint8(aq)
		c = (l + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(c))) = ar
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
		*(*int32)(unsafe.Add(a, _consts[181])) = l
		av = *(*int32)(unsafe.Add(a, _consts[168]))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
		aw = *(*int32)(unsafe.Add(a, _consts[170]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
		ax = *(*int32)(unsafe.Add(a, _consts[172]))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
		ay = *(*int32)(unsafe.Add(a, _consts[174]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
		az = *(*int32)(unsafe.Add(a, _consts[176]))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
		aA = *(*int32)(unsafe.Add(a, _consts[178]))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
		aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aB
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, u, b, v, g, w, x, y, z, A, B, d, C, D, c, E int32
	var F, G, e, H, j, I, J, K, L, N, f, O, P, Q, R, S int32
	var T, k, U, V, W, X, Y, Z, l, aa, ab, ac, ad, ae, af, n int32
	var h, ag, o, i, ah, p, q, ai, aj, r, ak, al, am, an, ao, ap int32
	var s int64
	_, _ = t, Q
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 541105749753860
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	g = Fn22911(m, 82646704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125987
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn3419(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 125988
	d = Fn22911(m, 82646704)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125989
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125991
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	if l1 == 0 {
		goto b
	}
	c = Fn3477(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125992
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125993
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(F < G) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125994
	e = Fn3478(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125995
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = 0
	if e == j {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if 4294967293 < uint32(K+-4941) {
		f = e
		goto c
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125997
	if d == 0 {
		goto b
	}
	O = Fn3475(m, d, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125999
	Q = Fn3413(m, d, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 125993
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S < T {
		goto e
	}
d:
	k = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = base.I32_div_s(l0-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 126000
	X = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if X&1 != 0 {
		goto g
	}
	Fn18312(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126001
	Z = 0
	l = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l6 == Z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126002
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	aa = Fn17680(m, l6, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	af = base.I32_div_s(l0-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126003
	n = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	h = Fn17680(m, l6, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126004
	o = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	i = Fn17680(m, l6, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if h == 0 {
		r = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126005
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	ai = Fn18264(m, h, i, p, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = ai
h:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = base.I32_div_s(l0-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ao
	m.G0 = b + 32
	return
a:
	return
b:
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
func Fn16620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, y, b, z, h, i, A, B, j, C, D, E, r, F, f, G int32
	var H, k, c, I, J, K, g, L, N, O, d, s, P, e, Q, R int32
	var S, l, T, U, V, W, X, Y, Z, aa, n, ab, ac, ad, ae, o int32
	var t, af, ag, ah, ai, u, p, aj, v, w, ak, al, am, an, ao int32
	var x int64
	_ = af
	q = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 248558347354118
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	h = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57874
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[187]))
	B = *(*int32)(unsafe.Add(a, _consts[188]))
	j = Fn2175(m, i, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57876
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[189]))
	E = *(*int32)(unsafe.Add(a, _consts[188]))
	r = Fn2175(m, j, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 57877
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57878
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = Fn22911(m, 82646704)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57879
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3419(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57881
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto b
	}
	c = Fn3477(m, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57882
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57883
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(J < K) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57884
	g = Fn3478(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if base.B2i32(uint32(d+-1) < 7076)&base.B2i32(uint32(d+-841) < 4294966458)&(base.B2i32(uint32(d+-964) < 4294967179)&base.B2i32(uint32(d+-3637) < 4294964629))&base.B2i32(uint32(d+-3983) < 4294966952)&(base.B2i32(uint32(d+-6483) < 4294964798)&base.B2i32(uint32(d+-7075) < 4294966706)) != 0 {
		e = g
		goto e
	}
	s = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	e = s
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57887
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+68))
	l = m.T0[S].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57889
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[190]))
	V = Fn2174(m, l, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		o = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57890
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+68))
	n = m.T0[aa].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57892
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if n == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[190]))
	ad = Fn2175(m, n, ac, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = ad
f:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57894
	if f == t {
		goto b
	}
	af = Fn3413(m, f, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57883
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ah < ai {
		goto d
	}
c:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57895
	p = Fn22911(m, 83060024)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 57896
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l1)+24)))
	al = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	Fn12461(m, p, ak, f, w, al, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 48
	return p
b:
	Fn22909(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn16672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, b, w, c, x, y, z, l, A, d, B, C, n, D, o int32
	var E, F, G, H, I, J, K, L, e, N, p, q, r, s, f, g int32
	var h, i, O, P, Q, R, S, T, U, V, W, j, X, Y, Z, aa int32
	var ab, ac, ad, k, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var t int64
	_, _, _, _, _, _, _, _ = u, P, R, U, Z, ab, ag, ai
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 255511899406340
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	c = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59492
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59493
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59494
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	z = *(*int32)(unsafe.Add(a, _consts[126]))
	l = Fn15667(m, l2, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59495
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	d = Fn5742(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59496
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	C = *(*int32)(unsafe.Add(a, _consts[191]))
	n = Fn15667(m, l2, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = Fn5512(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59498
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	F = *(*int32)(unsafe.Add(a, _consts[192]))
	G = Fn1714(m, F, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59499
	I = *(*int32)(unsafe.Add(a, _consts[193]))
	J = Fn1714(m, I, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59500
	L = *(*int32)(unsafe.Add(a, _consts[194]))
	e = Fn1714(m, L, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if e != 0 {
		goto f
	}
	p = 89350952
g:
	if e != 0 {
		goto h
	}
	q = 59506
i:
	if e != 0 {
		goto j
	}
	r = 59505
k:
	if e != 0 {
		goto l
	}
	s = 59504
m:
	f = p
	g = s
	h = q
	i = r
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = Fn1723(m, c, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	R = Fn1723(m, c, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59513
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	W = *(*int32)(unsafe.Add(a, _consts[195]))
	j = Fn15667(m, l2, W, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59514
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Y = *(*int32)(unsafe.Add(a, _consts[196]))
	Z = Fn1723(m, c, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59515
	ab = Fn1723(m, c, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59516
	ad = *(*int32)(unsafe.Add(a, _consts[197]))
	k = Fn15667(m, l2, ad, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59517
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	af = *(*int32)(unsafe.Add(a, _consts[198]))
	ag = Fn1723(m, c, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59518
	ai = Fn1723(m, c, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 59519
	ak = Fn1573(m, c)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		am = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = am
		m.G0 = b + 32
		return ak
	}
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = 89350960
	g = 59510
	h = 59512
	i = 59511
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = 89350956
	g = 59507
	h = 59509
	i = 59508
	goto b
f:
	p = 89350948
	goto g
h:
	q = 59503
	goto i
j:
	r = 59502
	goto k
l:
	s = 59501
	goto m
}
func Fn16693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, d, e, r, s, t, u, v, f, w int32
	var x, y, z, A, B, g, h, C, D, E, F, G, H, I, J, K int32
	var i, j, L, N, O, P, Q, k, R, S, T, U, V, W, X, Y int32
	var Z int32
	_, _, _, _, _ = s, y, D, N, T
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60426
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60427
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn1702(m, l1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch c + -43 {
	case 0:
		goto e
	case 1:
		goto c
	case 2:
		goto f
	default:
	}
	if c != 33 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60428
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60429
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 248103080820736
	s = Fn16613(m, l2, l4, d, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60434
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	G = Fn1709(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 4 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60435
	I = Fn1702(m, l1, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	switch I + -43 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60440
	W = Fn8460(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 48
	return W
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60432
	B = 0
	g = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l2 == B {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60433
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	h = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 248103080820736
	D = Fn16613(m, l2, l3, g, h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60430
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l2 == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60431
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 248103080820736
	y = Fn16613(m, l2, l4, f, l5, w)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+32))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		goto c
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60439
	Q = 0
	k = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if l2 == Q {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 248103080820736
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = Fn16613(m, l2, l4, k, l5, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60437
	K = 0
	i = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if l2 == K {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 248103080820736
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = Fn16613(m, l2, l3, i, j, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	goto d
}
func Fn17031(m *base.Module, l0 int32) {
	a := m.M
	var D, E, b, F, G, H, p, h, I, q, i, J, r, s, c, K int32
	var t, d, L, u, N, O, P, f, j, Q, R, S, v, k, T, U int32
	var w, V, W, g, l, n, X, x, y, Y, Z, o, aa, ab, z, ac int32
	var ad, e, A, ae, af, ag, ah, ai, aj, ak int32
	var B int64
	var C float64
	_ = D
	D = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 637596485025796
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = Fn16927(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148453
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	h = Fn17008(m, l0, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148455
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if h == 0 {
		goto b
	}
	i = Fn16958(m, h, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148456
	if i == r {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(i)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148457
	c = Fn17027(m, l0, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148458
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	d = Fn17028(m, l0, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148459
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	N = Fn17010(m, l0, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	f = *(*int32)(unsafe.Add(a, _consts[202]))
	if N == P {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148461
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	Q = Fn16969(m, j, l0, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148463
	S = 0
	v = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == S {
		goto b
	}
	T = Fn16969(m, k, l0, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if Q == 0 {
		g = c
		goto e
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 148465
	if c == w {
		goto b
	}
	V = Fn15501(m, c, float64(-5))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = V
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148467
	if d == l {
		goto b
	}
	n = Fn15501(m, d, base.F64_mul(base.F64_convert_i32_u(T), float64(5)))
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148469
	if n == x {
		goto b
	}
	y = Fn15501(m, n, C)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148471
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if g == 0 {
		goto b
	}
	Fn15496(m, g, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148473
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	aa = Fn16969(m, o, l0, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		e = d
		goto f
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 148475
	if d == z {
		goto b
	}
	ac = Fn15501(m, d, float64(-5))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = ac
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148477
	if c == 0 {
		goto b
	}
	A = Fn15501(m, c, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148479
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if e == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+104))
	m.T0[ah].(func(*base.Module, int32, int32))(m, e, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17104(m *base.Module, l0 int32) {
	a := m.M
	var D, E, b, F, G, c, H, s, e, I, t, J, K, L, f, N int32
	var u, O, P, Q, d, R, v, g, h, S, i, T, U, j, k, V int32
	var w, W, X, l, n, Y, x, Z, aa, y, o, ab, z, A, p, B int32
	var ac, C, q, ad, ae, af int32
	var r, ag, ah, ai float64
	D = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 638017391820804
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	c = Fn17100(m, l0, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148552
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if c == 0 {
		goto a
	}
	e = Fn16958(m, c, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148554
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+228))
	f = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, c, t, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148555
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+232))
	d = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, u, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148556
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == v {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148558
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto a
	}
	r = Fn15477(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148560
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto a
	}
	T = Fn16416(m, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148561
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148563
	k = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	V = 0
	w = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if k == V {
		goto a
	}
	W = Fn3590(m, k, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148564
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148566
	n = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Y = 0
	x = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	if n == Y {
		goto a
	}
	Z = Fn3590(m, n, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148567
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if d == 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 148569
	if o == 0 {
		goto a
	}
	Fn16980(m, o, y, base.F64_add(r, ag))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148573
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if d == 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 148575
	if q == 0 {
		goto a
	}
	Fn16980(m, q, C, base.F64_add(r, ai))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto c
e:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148570
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if f == z {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 148572
	ah = *(*float64)(unsafe.Add(a, uint32(f)+16))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if p == B {
		goto a
	}
	Fn16980(m, p, A, base.F64_add(r, ah))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn17245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, A, b, B, C, e, D, E, l, F, G, H, I, n, J, K int32
	var L, h, N, O, P, i, c, Q, R, S, f, T, U, V, W, X int32
	var o, p, Y, q, d, r, s, Z, j, t, aa, g, ab, u, ac, v int32
	var w, x, y, z, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao float64
	k = 0
	A = m.G0
	b = A - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	base.MemoryFill(m, b+28, k, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151251
	if l2 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	l = 2048
	F = base.I32_div_s(l0-E, l)
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = base.I32_div_s(l0-H, l)
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151253
	if l3 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151255
	n = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	ao = Fn17452(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn16956(m, n, ao)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = base.I32_div_s(l0-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151256
	if l1 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151258
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	c = Fn3477(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151259
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151260
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(R < S) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151261
	f = Fn3478(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151263
	U = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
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
	return
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 64
	return
e:
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if base.B2i32(X&-2 == 4954) == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	d = f
	r = o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151264
	s = Fn16552(m, d, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151265
	j = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	t = Fn16546(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151267
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if g == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[203]))
	if g == ab {
		goto h
	}
	u = 89443304
i:
	ac = *(*int32)(unsafe.Add(a, _consts[204]))
	if g == ac {
		goto j
	}
	v = u
k:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151269
	x = *(*int32)(unsafe.Add(a, uint32(d)+32))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	if j == 0 {
		goto b
	}
	z = Fn17997(m, j, t, w, s, y, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[205]))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = base.I32_div_s(l0-ai, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ah+aj))) = uint8(ae)
	if ag != af {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151260
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ak < al {
		goto d
	}
	goto c
f:
	p = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151263
	q = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if p == 0 {
		goto b
	}
	d = p
	r = q
	goto g
h:
	u = 89443436
	goto i
j:
	v = 89443440
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	goto m
}
func Fn17984(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, v, b, w, g, x, y, z, A, B, h, C, D, E, k, F int32
	var G, H, c, I, d, J, K, e, L, l, N, n, O, P, Q, i int32
	var R, j, o, S, T, U, f, V, W, p, X, Y, Z, aa, q, ab int32
	var r, ac, ad, ae, af, ag, ah int32
	var s, ai, t, aj, ak, al float64
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 668193832042499
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == u {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = *(*int32)(unsafe.Add(a, _consts[206]))
	if x == y {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 155577
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155578
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+184))
	h = m.T0[B].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155579
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	s = Fn17505(m, l0, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155580
	ai = Fn17985(m, l0, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155581
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+192))
	c = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l1, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155582
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155583
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, _consts[207]))
	if base.B2i32(J == K) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155584
	e = Fn22911(m, 83045880)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155585
	t = float64(2)
	aj = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155587
	if c != 0 {
		n = e
		goto d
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
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 32
	return
a:
	return
d:
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+192))
	i = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155591
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+48)))
	if S == o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155592
	Fn17986(m, l0, c, i, l2, float64(13), s, ai)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155594
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn17822(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155596
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	al = Fn17124(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = Fn12063(m, al)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155598
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+192))
	q = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155600
	if f == r {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+148))
	m.T0[ae].(func(*base.Module, int32, int32))(m, f, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155588
	ak = *(*float64)(unsafe.Add(a, uint32(d)+40))
	l = Fn12180(m, ak)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155590
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if c == 0 {
		goto b
	}
	n = l
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 155593
	Fn17987(m, l0, c, i, l2, float64(13), s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn18681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, v, b, w, h, j, x, y, z, A, c, B, k, C, D, E int32
	var F, d, G, e, H, f, I, J, K, g, L, l, N, O, P, Q int32
	var R, n, S, o, T, U, p, V, q, W, X, Y, Z int32
	var aa, ab, r, s, t, u float64
	i = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 815949296959492
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == i {
		goto b
	}
	j = Fn12321(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 189979
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189980
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+192))
	c = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189981
	k = Fn12180(m, float64(1.5))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189982
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189983
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+192))
	d = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189984
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 83039216)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189985
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189986
	ab = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = float64(-7)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_add(ab, r)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(aa, r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189988
	if d == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+192))
	g = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189989
	s = float64(14)
	l = Fn13622(m, s, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189991
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if g == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+120))
	m.T0[Q].(func(*base.Module, int32, int32))(m, g, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189992
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	n = Fn18682(m, l0, float64(0.7853981633974483))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189993
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = Fn18682(m, l0, float64(3.9269908169872414))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189994
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	t = float64(0)
	Fn18683(m, c, t, t, n, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189995
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	p = Fn18682(m, l0, float64(-0.7853981633974483))
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189996
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	q = Fn18682(m, l0, float64(2.356194490192345))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189997
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	u = float64(0)
	Fn18683(m, c, u, u, p, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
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
}
func Fn19015(m *base.Module, l0 float64, l1 float64, l2 float64) int32 {
	a := m.M
	var o, p, b, q, c, r, s, t, e, u, v, w, f, x, y, z int32
	var A, B, g, C, D, E, F, G, H, I, J, K, L int32
	var d, h, i, j, k, l, n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 113571
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	c = Fn12007(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if base.F64_eq(l2, float64(0)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113572
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113573
	d = base.F64_mul(l2, float64(0.5))
	Fn12013(m, c, float64(0), d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113574
	h = base.F64_sub(l1, d)
	Fn12015(m, c, float64(0), h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113575
	e = Fn22911(m, 83102656)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113576
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = l1
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113577
	i = float64(0)
	Fn12153(m, c, e, d, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113578
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn12015(m, c, base.F64_sub(l0, d), l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113579
	f = Fn22911(m, 83102656)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113580
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113581
	j = float64(0)
	Fn12153(m, c, f, d, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113582
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn12015(m, c, l0, float64(10))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113583
	Fn12015(m, c, base.F64_add(l0, float64(-10)), float64(0))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113584
	Fn12015(m, c, d, float64(0))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113585
	g = Fn22911(m, 83102656)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113586
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = float64(0)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113587
	k = float64(0)
	Fn12153(m, c, g, d, k, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return c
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113588
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113589
	l = float64(0)
	Fn12013(m, c, l, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113590
	Fn12015(m, c, float64(0), l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113591
	Fn12015(m, c, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113592
	Fn12015(m, c, l0, float64(10))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113593
	Fn12015(m, c, base.F64_add(l0, float64(-10)), float64(0))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113594
	n = float64(0)
	Fn12015(m, c, n, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, b, E, F, p, e, f, G, H, I, g, J, K, L, q int32
	var h, N, r, s, O, t, i, P, j, u, k, Q, l, c, R, S int32
	var v, w, T, U, V, W, d, X, n, Y, Z, x, aa, ab, ac, o int32
	var ad, y, ae, z, af, ag, A, ah, ai, aj, ak, al, am int32
	var B int64
	_ = C
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 742728694497284
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	Fn18404(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172931
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172933
	p = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	f = Fn17649(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 172934
	H = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if H&1 != 0 {
		goto d
	}
	Fn18312(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172935
	g = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	J = int32(*(*uint8)(unsafe.Add(a, _consts[209])))
	if J&1 != 0 {
		goto e
	}
	Fn18259(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172937
	L = 0
	q = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if g == L {
		goto b
	}
	h = Fn18232(m, g, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172939
	if h == r {
		goto b
	}
	s = Fn18001(m, h, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172941
	if f == t {
		goto b
	}
	i = Fn17680(m, f, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172942
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172944
	u = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if i == 0 {
		goto b
	}
	k = Fn17976(m, i, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172945
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172946
	R = Fn12477(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172947
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	T = Fn12499(m, c, k, w, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = T
f:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = base.I32_div_s(l0-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = b + 32
	return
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172948
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	V = Fn25510(m, 82583304)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = Fn22907(m, V, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172950
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	Y = Fn5826(m, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = base.I32_div_s(d-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172951
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	o = Fn12483(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172953
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	ae = 0
	z = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	if o == ae {
		goto b
	}
	af = Fn12499(m, o, k, z, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = af
	goto f
}
func Fn19693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, b, u, c, v, w, x, y, z, A, d, B, C, D, k int32
	var f, E, F, G, H, I, J, K, g, L, h, N, l, O, e, P int32
	var Q, R, i, S, T, U, n, o, V, p, W, X, j, Y, q, Z int32
	var aa, ab, ac, ad int32
	var r int64
	_ = T
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49542447759365
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	c = Fn22911(m, 83357096)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11536
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn19363(m, c, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11537
	Fn19379(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11538
	y = *(*int32)(unsafe.Add(a, _consts[212]))
	Fn19382(m, c, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11539
	Fn19379(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11540
	d = Fn22911(m, 83402192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11541
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn20327(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11542
	Fn19371(m, c, d, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	f = Fn20388(m, d, k, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11544
	Fn19379(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11546
	if f == 0 {
		goto b
	}
	G = Fn20092(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11547
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	I = Fn19369(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 58 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11548
	Fn19373(m, c, 58)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11549
	g = Fn19368(m, c, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11550
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	h = Fn22911(m, 83355544)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if g == 0 {
		goto b
	}
	l = Fn19924(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11553
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	e = Fn22911(m, 82569200)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11554
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	Fn1584(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11555
	R = *(*int32)(unsafe.Add(a, _consts[213]))
	i = Fn1572(m, e, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11557
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == 0 {
		goto b
	}
	T = Fn1572(m, i, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11558
	o = Fn1573(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11559
	Fn19355(m, h, o, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 11560
	Fn22925(m, h)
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
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	m.G0 = b + 48
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11561
	j = Fn22911(m, 83355544)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11562
	Z = *(*int32)(unsafe.Add(a, _consts[214]))
	Fn19355(m, j, Z, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11563
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn22925(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, z, A, d, B, C, D, E, k, F, l int32
	var f, G, H, I, J, n, c, K, o, g, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, h, Z, e, aa, ab, ac, i, ad, j int32
	var ae, p, af, ag, ah, q, ai, aj, ak, al, r, s, am, an, ao int32
	var t int64
	_ = ag
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 57939108823044
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if l4 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13491
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	d = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l4, x)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13494
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-1775) < 2 {
		l = d
		goto g
	}
	k = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
g:
	f = Fn19924(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13495
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	H = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if H&1 != 0 {
		goto h
	}
	Fn4157(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13497
	J = 0
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if f == J {
		goto b
	}
	c = Fn2186(m, f, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13498
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13499
	g = Fn1741(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	switch g + -48 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if g == 3569038 {
		goto k
	}
	if g != 97196323 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13503
	N = *(*int32)(unsafe.Add(a, _consts[215]))
	O = Fn1714(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13505
	h = Fn22911(m, 83355544)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13506
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	e = Fn22911(m, 82569200)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13507
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13508
	ac = *(*int32)(unsafe.Add(a, _consts[216]))
	i = Fn1572(m, e, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = Fn1572(m, i, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13512
	if j == p {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[217]))
	ag = Fn1572(m, j, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 13513
	q = Fn1573(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13514
	Fn19355(m, h, q, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 13515
	Fn22925(m, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	am = Fn19926(m, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ao
	m.G0 = b + 32
	return am
f:
	r = 1
	s = 13516
	goto e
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
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13502
	W = *(*int32)(unsafe.Add(a, _consts[218]))
	X = Fn1714(m, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13501
	T = *(*int32)(unsafe.Add(a, _consts[219]))
	U = Fn1714(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	goto f
d:
	r = 0
	s = 13504
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13500
	Q = *(*int32)(unsafe.Add(a, _consts[220]))
	R = Fn1714(m, c, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn20190(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, D, b, h, i, o, p, f, q, r, E, F, s, t, G, H int32
	var I, J, K, u, v, c, e, j, d, k, L, N, O, P, Q, R int32
	var S, T, w, U, x, V, W, X, Y, Z, aa, y, z, A, l, B int32
	var C, ab, n, ac, ad, ae, af int32
	var ag int64
	_ = E
	g = 0
	D = m.G0
	b = D - 208
	m.G0 = b
	h = b + 188
	i = b + 192
	o = -1
	p = g
	f = g
	q = g
	r = g
d:
	if o == 1 {
		c = p
		e = f
		j = q
		d = r
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 14548
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	s = 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int32)(unsafe.Add(a, _consts[221]))
	if t&s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[221])) = t | 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	Fn20187(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 14549
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	H = Fn25522(m, 83396736)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	Fn1612(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	u = b + 8
	v = b + 4
	if v == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	c = h
	e = b + 180
	j = 0
	d = i
e:
	if j != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 14551
	if k != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = int32(m.ExcTag)
	ag = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aa == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return 0
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(T)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if j != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	U = 0
	x = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 14553
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	V = Fn25522(m, 83396736)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn1614(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 14554
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn22925(m, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	N = Fn4463(m, k, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 14552
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	P = Fn25522(m, 83396736)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn1614(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 208
	return N
l:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn95(m, w, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
j:
	y = int32(ag)
	m.G0 = b
	z = 4
	A = *(*int32)(unsafe.Add(a, uint32(y+z)))
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	B = b + z
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if C == 0 {
		goto c
	}
	if B == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if ab == B {
		goto m
	}
	n = 0
n:
	if n != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(b)+204))
		ad = *(*int32)(unsafe.Add(a, uint32(b)+200))
		ae = *(*int32)(unsafe.Add(a, uint32(b)+196))
		o = n
		p = ad
		f = ae
		q = A
		r = ac
		goto d
	}
	Fn95(m, l, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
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
	n = C
	goto n
}
func Fn20785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, y, b, z, A, B, C, D, E, c, F, h, G, H, i, I int32
	var q, J, K, r, L, s, N, j, O, k, t, l, P, n, d, Q int32
	var R, u, S, T, U, V, e, W, X, Y, v, Z, aa, ab, ac, w int32
	var ad, ae, af, f, ag, ah int32
	var o, x, p int64
	_ = S
	g = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 337614494236679
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if l1 == g {
		c = g
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if C&-2 == 1466 {
		c = l1
		goto d
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78608
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	F = *(*int32)(unsafe.Add(a, _consts[223]))
	h = Fn20718(m, F, l3, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78609
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[224]))
	i = Fn20718(m, H, l3, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78610
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78611
	q = Fn5530(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78613
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	K = *(*int32)(unsafe.Add(a, _consts[225]))
	r = Fn15667(m, l3, K, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78614
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	s = Fn12457(m, q, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78615
	j = Fn20672(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78616
	k = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78618
	t = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if j == 0 {
		goto b
	}
	l = Fn12277(m, j, l3, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78619
	n = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	d = Fn22911(m, 83412080)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	u = b + 24
	x = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(u))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78621
	if n == 0 {
		goto b
	}
	S = Fn3413(m, n, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78622
	U = Fn8460(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = U
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 48
	return f
a:
	return 0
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78626
	ac = *(*int32)(unsafe.Add(a, _consts[223]))
	w = Fn20719(m, ac, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78627
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	ae = Fn8458(m, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = ae
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78624
	Y = *(*int32)(unsafe.Add(a, _consts[224]))
	v = Fn20719(m, Y, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78625
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	aa = Fn8458(m, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = aa
	goto c
g:
	e = b + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78623
	W = Fn8461(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = W
	goto c
}
func Fn21005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, I, b, J, s, K, i, t, u, L, d, N, j, n, f, g int32
	var c, o, v, k, O, h, p, P, q, r, Q, e, w, R, l, S int32
	var T, x, y, U, z, V, W, A, B, X, Y, C, Z, D, E, aa int32
	var ab, F, ac, ad, ae, af, G int32
	_ = H
	H = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52553
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	s = *(*int32)(unsafe.Add(a, _consts[226]))
	if s&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[226])) = s | 1
	Fn21004(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52554
	i = 2
	t = 3
	u = base.I32_div_s(l2<<(uint(i)%32)|i, t)
	L = base.I32_div_s(l2+i, t)
	d = Fn22907(m, 82491784, L<<(uint(i)%32))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	j = l2 + l1
	if j <= l1 {
		goto e
	}
	n = l0 + 12
	f = l1
	g = (d + 13) & -2
	c = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52555
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52556
	if f < 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o <= f {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n+f))))
	k = f + 1
	if k < j {
		goto g
	}
	h = k
	p = 0
h:
	if h < j {
		goto i
	}
	q = h
	r = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52559
	Q = 0
	e = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == Q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52561
	w = int32(uint32(v) >> 2)
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R <= w {
		goto a
	}
	l = (e + 13) & -2
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l+w<<1))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52560
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T <= c {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52563
	x = 4
	y = int32(uint32(p)>>(uint(x)%32)) | v<<(uint(x)%32)&48
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U <= y {
		goto a
	}
	z = 1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l+y<<(uint(z)%32)))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52562
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W <= c+z {
		goto a
	}
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(g+A))) = uint16(V)
	if u <= c+A {
		C = 61
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52564
	B = int32(uint32(r)>>6) | p<<2&60
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X <= B {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l+B<<1))))
	C = Y
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52565
	G = 0
	if c+G < G {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z <= c+2 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(g+4))) = uint16(C)
	D = c + 3
	if u <= D {
		F = 61
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52566
	E = r & 63
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aa <= E {
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l+E<<1))))
	F = ab
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac <= D {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(g+6))) = uint16(F)
	if q < j {
		f = q
		g = g + 8
		c = c + 4
		goto f
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return d
b:
	return 0
a:
	Fn22930(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52557
	if uint32(o) <= uint32(k) {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n+k))))
	h = f + 2
	p = O
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52558
	if uint32(o) <= uint32(h) {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n+h))))
	q = h + 1
	r = P
	goto j
}
func Fn21146(m *base.Module) int32 {
	a := m.M
	var g, C, b, j, k, r, f, h, s, t, u, D, E, F, G, H int32
	var I, v, d, c, i, e, w, l, J, n, o, K, L, N, O, P int32
	var x, Q, y, R, S, T, U, V, W, z, A, p, B, X, q, Y int32
	var Z, aa, ab, ac int32
	var ad int64
	_ = D
	g = 0
	C = m.G0
	b = C - 208
	m.G0 = b
	j = b + 184
	k = b + 188
	r = -1
	f = g
	h = g
	s = g
	t = g
	u = g
d:
	if r == 1 {
		d = h
		c = s
		i = t
		e = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 134274
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	F = Fn25522(m, 83447144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	Fn1612(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 4
	v = b + 4
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	d = b + 176
	c = j
	i = 0
	e = k
e:
	if i != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[228]))
	if w != 0 {
		n = f
		o = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 134275
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	l = Fn22911(m, 83447144)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[228])) = l
	n = l
	o = l
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 134277
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	K = Fn25522(m, 83447144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 208
	return o
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto i
b:
	goto j
a:
	W = int32(m.ExcTag)
	ad = int64(m.ExcVals[0])
	m.ExcPending = 0
	if W == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(P)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if i != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Q = 0
	y = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = Q
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = 134278
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	R = Fn25522(m, 83447144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 134279
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, x, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
k:
	z = int32(ad)
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if B == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if X == b {
		goto n
	}
	q = 0
o:
	if q != 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)+204))
		Z = *(*int32)(unsafe.Add(a, uint32(b)+200))
		aa = *(*int32)(unsafe.Add(a, uint32(b)+196))
		ab = *(*int32)(unsafe.Add(a, uint32(b)+192))
		r = q
		f = ab
		h = aa
		s = Z
		t = A
		u = Y
		goto d
	}
	Fn95(m, p, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	q = B
	goto o
}
func Fn21572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, b, r, s, t, u, v, g, c, w, x, y, d, z, A int32
	var B, C, n, D, E, F, h, i, j, G, H, I, J, K, L, e int32
	var N, O, P, Q, o, R, S, T, U, k, l, f, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 190141
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l2 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190142
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+128))
	m.T0[u].(func(*base.Module, int32, int32))(m, l2, 91)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190144
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190145
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190146
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(x < y) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190147
	d = Fn3478(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190148
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-3901) < 48 {
		i = d
		goto d
	}
	n = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n != 0 {
		i = n
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = int32(*(*uint8)(unsafe.Add(a, _consts[229])))
	if E&1 != 0 {
		goto h
	}
	Fn21714(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190151
	h = *(*int32)(unsafe.Add(a, _consts[230]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h != 0 {
		j = h
		goto e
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
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190152
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(K < L) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190153
	e = Fn3478(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190154
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if uint32(Q+-3901) < 48 {
		l = e
		goto f
	}
	o = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o != 0 {
		l = o
		goto f
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	S = int32(*(*uint8)(unsafe.Add(a, _consts[229])))
	if S&1 != 0 {
		goto l
	}
	Fn21714(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190156
	U = 0
	k = *(*int32)(unsafe.Add(a, _consts[230]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == U {
		goto b
	}
	f = k
m:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 4294967291 < uint32(V+-7) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190157
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+128))
	m.T0[Y].(func(*base.Module, int32, int32))(m, l2, 32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190158
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+212))
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, f, l1, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190152
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae < af {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190159
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+128))
	m.T0[aj].(func(*base.Module, int32, int32))(m, l2, 93)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = b + 32
	return
e:
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+212))
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, j, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190151
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = i
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190156
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	f = l
	goto m
}
func Fn21585(m *base.Module) {
	a := m.M
	var x, y, b, z, c, A, B, C, D, E, n, F, G, H, I, o int32
	var d, J, K, L, N, p, e, O, P, Q, R, q, f, S, T, U int32
	var V, r, g, W, X, Y, Z, s, h, aa, ab, ac, ad, t, i, ae int32
	var af, ag, ah, u, j, ai, aj, ak, al, v, k, am, an, ao, ap, w int32
	var l, aq, ar, as, at, au int32
	_, _, _, _, _, _, _, _, _, _ = G, K, P, T, X, ab, af, aj, an, ar
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 94645
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	c = Fn22911(m, 82645600)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94646
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3393(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[231])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94647
	C = int32(*(*uint8)(unsafe.Add(a, _consts[232])))
	if C&1 != 0 {
		goto c
	}
	Fn21711(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94649
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[233]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if c == E {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[234]))
	G = Fn3462(m, c, n, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94651
	I = 0
	o = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	d = *(*int32)(unsafe.Add(a, _consts[231]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == I {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[236]))
	K = Fn3462(m, d, o, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94653
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[237]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	e = *(*int32)(unsafe.Add(a, _consts[231]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == N {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[238]))
	P = Fn3462(m, e, p, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94655
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[239]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	f = *(*int32)(unsafe.Add(a, _consts[231]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == R {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[240]))
	T = Fn3462(m, f, q, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94657
	V = 0
	r = *(*int32)(unsafe.Add(a, _consts[241]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	g = *(*int32)(unsafe.Add(a, _consts[231]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == V {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[242]))
	X = Fn3462(m, g, r, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94659
	Z = 0
	s = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	h = *(*int32)(unsafe.Add(a, _consts[231]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == Z {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[244]))
	ab = Fn3462(m, h, s, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94661
	ad = 0
	t = *(*int32)(unsafe.Add(a, _consts[245]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	i = *(*int32)(unsafe.Add(a, _consts[231]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == ad {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[246]))
	af = Fn3462(m, i, t, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94663
	ah = 0
	u = *(*int32)(unsafe.Add(a, _consts[247]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	j = *(*int32)(unsafe.Add(a, _consts[231]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == ah {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[248]))
	aj = Fn3462(m, j, u, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94665
	al = 0
	v = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	k = *(*int32)(unsafe.Add(a, _consts[231]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == al {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[250]))
	an = Fn3462(m, k, v, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 94667
	ap = 0
	w = *(*int32)(unsafe.Add(a, _consts[251]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	l = *(*int32)(unsafe.Add(a, _consts[231]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == ap {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[252]))
	ar = Fn3462(m, l, w, aq)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = at
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, k, v, w, d, c, x, y, l, z, A, n, B int32
	var C, D, E, g, F, e, o, G, H, I, p, J, K, L, h, N int32
	var O, P, Q, i, R, f, S, T, U, j, V, W, X, Y, Z, q int32
	var aa, ab, ac int32
	var r int64
	_, _ = s, Y
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 850326215196676
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	k = *(*int32)(unsafe.Add(a, _consts[253]))
	if k&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[253])) = k | 1
	Fn22516(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197983
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197984
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= 1 {
		goto c
	}
	d = (l1 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197985
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197986
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	x = Fn22517(m, l0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if x == l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197987
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z <= 3 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197988
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197989
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	B = Fn2052(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 197990
	D = Fn2054(m, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
g:
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197994
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if c == 0 {
		goto b
	}
	o = Fn1703(m, c, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197995
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H <= 2 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197996
	Fn22226(m, o, p, I)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = 0
		L = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 32
		return K
	}
a:
	return 0
i:
	Y = Fn1572(m, j, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198006
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	q = Fn1573(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198007
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn1605(m, i, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198008
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198000
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	i = Fn22911(m, 83492960)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198001
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	f = Fn22911(m, 82569200)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198002
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1584(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198003
	U = *(*int32)(unsafe.Add(a, _consts[254]))
	j = Fn1572(m, f, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j != 0 {
		goto i
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197991
	g = Fn22911(m, 82587664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197992
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	e = g
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197997
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	h = Fn22911(m, 83492960)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197998
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	O = *(*int32)(unsafe.Add(a, _consts[255]))
	Fn1605(m, h, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197999
	Fn22925(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, z, n, A, B, o, f, c, g, C, d, D, h, E int32
	var p, F, G, H, i, j, I, J, q, r, s, t, K, L, N, k int32
	var O, P, Q, R, l, S, T, U, V, W, X int32
	var u, v, w int64
	var e, Y float32
	x = 0
	y = m.G0
	b = y - 64
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 846774277242885
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	n = *(*int32)(unsafe.Add(a, _consts[253]))
	if n&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[253])) = n | 1
	Fn22516(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197156
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197157
	B = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 835611657240577
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if f == B {
		goto b
	}
	c = b + 24
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = Fn22564(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197159
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	h = Fn22911(m, 83494752)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197160
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	p = Fn22527(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197161
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	Fn22521(m, h, l0, p, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H != 2 {
		goto c
	}
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197162
	j = Fn22911(m, 83483888)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J <= 0 {
		goto e
	}
	q = (d + 15) & -4
	e = *(*float32)(unsafe.Add(a, uint32(q)))
	if base.F32_lt(base.F32_abs(e), float32(2.1474836e+09)) == 0 {
		goto g
	}
	t = base.I32_trunc_sat_f32_s(e)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197164
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K <= 1 {
		goto e
	}
	Y = *(*float32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197165
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn22107(m, j, g, i, t, Y)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 64
		return j
	}
a:
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197169
	l = Fn22911(m, 83492960)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197170
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	T = *(*int32)(unsafe.Add(a, _consts[256]))
	Fn1605(m, l, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197171
	Fn22925(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197166
	k = Fn22911(m, 83492960)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197167
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	P = *(*int32)(unsafe.Add(a, _consts[257]))
	Fn1605(m, k, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197168
	Fn22925(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.F32_gt(e, float32(0)) != 0 {
		goto i
	}
	r = -2147483648
j:
	if base.F32_ne(e, e) != 0 {
		goto k
	}
	s = r
l:
	t = s
	goto h
i:
	r = 2147483647
	goto j
k:
	s = 0
	goto l
}
func Fn22733(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, G, b, n, o, p, q, r, s, i, t, u, H, v, w, I int32
	var J, x, y, z, c, d, e, h, f, K, L, N, O, P, Q, R int32
	var S, T, A, U, B, j, V, W, X, Y, Z, C, D, k, E, F int32
	var aa, l, ab, ac, ad, ae, af int32
	var ag int64
	g = 0
	G = m.G0
	b = G - 224
	m.G0 = b
	n = b + 196
	o = b + 204
	p = b + 200
	q = -1
	r = g
	s = g
	i = g
	t = g
	u = g
d:
	if q == 1 {
		c = r
		d = s
		e = i
		h = t
		f = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 209115
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int32)(unsafe.Add(a, _consts[258]))
	if w&1 != 0 {
		x = v
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[258])) = w | 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	Fn22731(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+188))
	x = J
f:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 16
	y = b + 16
	z = b + 12
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	c = n
	d = p
	e = b + 188
	h = 0
	f = o
e:
	if h != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 209116
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	K = Fn22736(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = base.I32_div_s(l0-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = 209117
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22737(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 224
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto i
b:
	goto j
a:
	Z = int32(m.ExcTag)
	ag = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(T)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if h != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	U = 0
	B = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = 209118
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	j = Fn22911(m, 83511080)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 209119
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn2042(m, j, l2, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 209120
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22925(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn95(m, A, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	C = int32(ag)
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	E = b + 12
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if F == 0 {
		goto c
	}
	if E == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa == E {
		goto n
	}
	l = 0
o:
	if l != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+220))
		ac = *(*int32)(unsafe.Add(a, uint32(b)+216))
		ad = *(*int32)(unsafe.Add(a, uint32(b)+212))
		ae = *(*int32)(unsafe.Add(a, uint32(b)+208))
		q = l
		r = ad
		s = ab
		i = ae
		t = D
		u = ac
		goto d
	}
	Fn95(m, k, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = F
	goto o
}
func Fn23144(m *base.Module) {
	a := m.M
	var B, af, C, D, E, F, r, b, c, f, n, G, ag, ah, H, ai int32
	var I, aj, ak, s, o, J, al, am, K, an, L, N, t, d, ao, ap int32
	var p, O, P, Q, aq, u, g, ar, R, v, S, as, T, at, U, w int32
	var x, V, W, X, h, i, j, Y, Z, aa, au, av, ab, y, aw, ax int32
	var k, ay, az, aA, aB, z, l, q, A, ac, e, aC, aD, aE, ad, aF int32
	var aG, aH int32
	var ae, aI, aJ, aK int64
	_, _, _ = ah, aC, aG
	B = 0
	af = *(*int32)(unsafe.Add(a, _consts[259]))
	*(*int32)(unsafe.Add(a, _consts[260])) = af
	*(*int32)(unsafe.Add(a, _consts[261])) = B
	*(*int32)(unsafe.Add(a, _consts[262])) = B
	ae = *(*int64)(unsafe.Add(a, _consts[263]))
	aI = base.I64_div_s(ae, int64(2048))
	C = base.I32_wrap_i64(ae)
	if C < 1 {
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = E + C
	r = base.I32_wrap_i64(aI)
	b = E
	c = D
	f = D
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n & 2147483647
	if n < 0 {
		goto h
	}
	G = 0
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[264])))
	if base.B2i32(1073741823 < n)&base.B2i32(ag&255 == G) == G {
		goto c
	}
h:
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b - c
	ah = 0
	H = *(*int32)(unsafe.Add(a, _consts[260]))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, _consts[260])) = H + 4
	ai = *(*int32)(unsafe.Add(a, _consts[261]))
	I = 1
	*(*int32)(unsafe.Add(a, _consts[261])) = ai + I
	aj = *(*int32)(unsafe.Add(a, _consts[262]))
	*(*int32)(unsafe.Add(a, _consts[262])) = aj + I
i:
	if uint32(b) < uint32(f) {
		h = 0
		i = f
		goto a
	}
	ak = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = base.I64_div_s(base.I64_extend_i32_s(b)-base.I64_extend_i32_s(s), int64(2048))
	o = base.I32_wrap_i64(aJ)
	J = s + o<<11 + 2048
	al = int32(*(*uint8)(unsafe.Add(a, _consts[264])))
	if al != 0 {
		h = ak
		i = J
		goto a
	}
	am = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(K+o))))
	if an&6 != 0 {
		h = am
		i = J
		goto a
	}
	L = 1
	N = *(*int32)(unsafe.Add(a, _consts[265]))
	t = N + o<<(uint(L)%32) + 2
	d = o
j:
	if r != d {
		goto k
	}
	p = r
d:
	O = s + p<<11
	P = O + 2048
	Q = 0
	aq = int32(*(*int16)(unsafe.Add(a, uint32(N+p<<1))))
	u = O + aq + -1
	if uint32(b) < uint32(u) {
		l = u
		q = Q
		A = P
		goto e
	}
	j = u
	Y = Q
	Z = P
l:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa == 0 {
		goto m
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = av + aa<<3
	y = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if y == au {
		goto n
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	if aw&240 != 0 {
		goto o
	}
	k = 4
p:
	ay = base.I32_rem_u_s(k+11, k)
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = (k - ay + az*k + 18) & -8
f:
	l = j + z
	q = Y
	A = Z
e:
	if uint32(l) < uint32(F) {
		b = l
		c = q
		f = A
		goto g
	}
	ac = l
	e = q
q:
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac - e
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[260]))
	*(*int32)(unsafe.Add(a, uint32(aD))) = e
	aE = *(*int32)(unsafe.Add(a, _consts[261]))
	ad = 1
	*(*int32)(unsafe.Add(a, _consts[261])) = aE + ad
	aF = *(*int32)(unsafe.Add(a, _consts[262]))
	*(*int32)(unsafe.Add(a, _consts[262])) = aF + ad
b:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[259]))
	*(*int32)(unsafe.Add(a, _consts[260])) = aH
	return
a:
	j = b
	Y = h
	Z = i
	goto l
c:
	if c != 0 {
		goto r
	}
	g = b
s:
	if uint32(b) < uint32(f) {
		h = g
		i = f
		goto a
	}
	ar = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = base.I64_div_s(base.I64_extend_i32_s(b)-base.I64_extend_i32_s(R), int64(2048))
	v = base.I32_wrap_i64(aK)
	S = R + v<<11
	as = *(*int32)(unsafe.Add(a, _consts[265]))
	T = as + v<<1
	at = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if at == ar {
		goto t
	}
	h = g
	i = S + 2048
	goto a
u:
	p = d
	goto d
k:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if ao == 0 {
		p = d
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(K+L+d))))
	if ap&6 == 0 {
		t = t + 2
		d = d + 1
		goto j
	}
	goto u
r:
	g = c
	goto s
t:
	U = r + 1 - v
	w = T + 2
	x = S + -1
v:
	V = U + -1
	if V != 0 {
		goto w
	}
	ac = F
	e = g
	goto q
x:
	l = W + X
	q = g
	A = x + 4097
	goto e
w:
	W = x + 2048
	X = int32(*(*int16)(unsafe.Add(a, uint32(w))))
	if X == 0 {
		U = V
		w = w + 2
		x = W
		goto v
	}
	goto x
m:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = aB
	goto f
n:
	aA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	z = aA
	goto f
o:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k = ax
	goto p
}
func Fn23538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, b, y, k, z, A, B, l, c, n, C, D, e, o, E int32
	var F, p, G, H, I, f, d, J, K, L, g, N, O, P, q, Q int32
	var h, R, r, S, T, U, s, t, V, W, i, j, u, X, Y, Z int32
	var aa, ab, ac int32
	var v int64
	_, _ = w, O
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 158132105904132
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	k = *(*int32)(unsafe.Add(a, _consts[266]))
	if k&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[266])) = k | 1
	Fn23481(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36819
	A = *(*int32)(unsafe.Add(a, _consts[267]))
	Fn23484(m, A, l2, 1, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36820
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l < 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36821
	c = (l2 + 15) & -4
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36822
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	C = Fn24207(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36823
	o = *(*int32)(unsafe.Add(a, _consts[268]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if e <= 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, _consts[269]))
	if E == F {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36824
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36825
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	G = Fn24180(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36826
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	d = Fn22911(m, 82569200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36827
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36828
	L = *(*int32)(unsafe.Add(a, _consts[270]))
	g = Fn1572(m, d, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36830
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	O = Fn1572(m, g, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 36831
	q = Fn1573(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36832
	h = Fn24163(m, o, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36834
	if h == r {
		goto b
	}
	Fn22925(m, h)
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
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36840
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	aa = Fn23828(m, l1, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	m.G0 = b + 32
	return aa
c:
	Fn22930(m)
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
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36838
	u = Fn23886(m, i, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 36839
	if l1 != 0 {
		goto j
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36835
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	if e <= 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36836
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if e == 1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36837
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	V = Fn24209(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = s
	j = V
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36835
	if l != 1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	U = *(*int32)(unsafe.Add(a, _consts[188]))
	i = T
	j = U
	goto d
h:
	I = *(*int32)(unsafe.Add(a, _consts[271]))
	f = I
	goto i
}
func Fn24358(m *base.Module, l0 int32) float64 {
	a := m.M
	var w, x, b, y, z, A, B, C, D, E, F, G, H, I, j, k int32
	var J, c, K, L, N, d, O, P, Q, l, n, R, e, S, o, T int32
	var U, V, W, f, X, p, Y, Z, aa, ab, g, ac, q, ad, ae, af int32
	var ag, h, ah, r, ai, aj int32
	var s, t, u int64
	var v, ak, i float64
	_ = P
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if l0 == w {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if B&-2 == 750 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if E&-2 == 738 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-2153) < 2 {
		goto g
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30463
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	j = *(*int32)(unsafe.Add(a, _consts[268]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = Fn24180(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30464
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30465
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30466
	N = *(*int32)(unsafe.Add(a, _consts[272]))
	d = Fn1572(m, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30468
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	P = Fn1572(m, d, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30469
	n = Fn1573(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30470
	e = Fn24163(m, j, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30472
	if e == o {
		goto b
	}
	Fn22925(m, e)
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
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 32
	return i
e:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30477
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+16))
	if base.B2i32(ag&-2 == 750) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30478
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	r = l0
i:
	ak = *(*float64)(unsafe.Add(a, uint32(r)+8))
	i = ak
	goto c
f:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30475
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+16))
	if base.B2i32(ab&-2 == 738) == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30476
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	q = l0
k:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i = base.F64_convert_i32_s(ad)
	goto c
g:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30473
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if base.B2i32(uint32(W+-2153) < 2) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30474
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	p = l0
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if Y != 0 {
		goto n
	}
	v = float64(0)
o:
	i = v
	goto c
a:
	return float64(0)
l:
	f = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30474
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	p = f
	goto m
n:
	v = float64(1)
	goto o
j:
	g = Fn25607(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30476
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	q = g
	goto k
h:
	h = Fn25607(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30478
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto b
	}
	r = h
	goto i
}
func Fn25345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, c, C, e, D, E, f, aj, g, ak, F, o, G, al, H int32
	var t, u, I, h, am, i, J, j, an, p, ao, ap, aq, v, ar, K int32
	var L, k, as, q, N, at, au, w, av, O, aw, ax, P, ay, Q, R int32
	var S, T, U, d, l, n, V, W, X, Y, r, az, Z, aA, aa, ab int32
	var ac, ad, ae, af, x, y, z, A, aB, s, aC, aD, ag, ah, ai, aE int32
	B = 8
	b = l4 >> (uint(B) % 32)
	c = l2 >> (uint(B) % 32)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c < C {
		goto f
	}
	if C <= b {
		goto b
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= c {
		goto g
	}
	if b < e {
		goto b
	}
g:
	D = 255
	E = l4 & D
	f = l2 & D
	if c != b {
		goto h
	}
	Fn25347(m, l0, c, l1, f, l3, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
b:
	return
h:
	g = l4 - l2
	if l3 != l1 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = 0
	if F < g {
		goto j
	}
	o = F
k:
	G = o - f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ak + G
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = 1
	t = l3 << (uint(H) % 32) & 510
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = al + G*t
	u = o<<(uint(H)%32) + -256
	I = u * t
	h = l3 >> 8
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = am + e
	if -1 < g {
		goto l
	}
	if b < i {
		goto m
	}
	J = b
n:
	if i < c {
		goto o
	}
	j = c + -1
p:
	Fn25341(m, l0, h, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if j <= b {
		K = j
		goto d
	}
	p = j
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p < ao {
		K = p
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ap + I
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aq + u
	v = p + -1
	Fn25341(m, l0, h, v)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if b < v {
		p = v
		goto q
	}
c:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = o + (l4 | -256)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ax + P
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ay + P*t
	return
a:
	return
i:
	Q = l3 - l1
	R = 1
	if g < R {
		goto r
	}
	S = 256
	U = S - f
	d = g
	l = S
	n = R
s:
	V = U * Q
	W = base.I32_div_s(V, d)
	X = V - W*d
	Y = X >> 31
	r = W + l1 + Y
	Fn25347(m, l0, c, l1, f, r, l)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Z = n + c
	Fn25341(m, l0, r>>8, Z)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if Z != b {
		goto t
	}
	ah = r
	ai = 256 - l
u:
	Fn25347(m, l0, b, ah, ai, l3, E)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
j:
	o = 256
	goto k
e:
	Fn25341(m, l0, h, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
l:
	if e < b {
		goto v
	}
	L = b
w:
	if c < e {
		goto x
	}
	k = c + 1
y:
	Fn25341(m, l0, h, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if b < i {
		goto z
	}
	q = i
A:
	if q <= k {
		O = k
		goto B
	}
	N = k
C:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = at + I
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = au + u
	w = N + 1
	Fn25341(m, l0, h, w)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if q != w {
		N = w
		goto C
	}
	O = q
B:
	if O == b {
		goto c
	}
	goto e
m:
	J = i
	goto n
o:
	j = J
	goto p
d:
	if K != b {
		goto e
	}
	goto c
v:
	L = e
	goto w
x:
	k = L
	goto y
z:
	q = b
	goto A
r:
	T = 0
	U = f
	d = T - g
	l = T
	n = -1
	goto s
t:
	aa = Q << 8
	ab = base.I32_div_s(aa, d)
	ac = aa - ab*d
	ad = ac >> 31
	ae = 256 - l
	af = Y&d + X
	x = r
	y = c
D:
	z = n + y
	A = ad&d + ac + af
	aB = base.B2i32(d <= A)
	s = ad + ab + x + aB
	Fn25347(m, l0, z, x, ae, s, l)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn25341(m, l0, s>>8, n<<1+y)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if d <= A {
		goto E
	}
	ag = 0
F:
	if b-n != z {
		af = A - ag
		x = s
		y = z
		goto D
	}
	ah = s
	ai = ae
	goto u
E:
	ag = d
	goto F
}
func Fn25401(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, ab, ac, z, ad, i, f, n, ae, o, af, ag, A, c, j int32
	var B, ah, C, e, k, l int32
	var D, p, q, ai, aj, r, g, s, t, h, u, E, ak, F, al, G float32
	var H, am, I, an, J, v, K, w, d, L, N, O, P, Q, R, S float32
	var T, U, V, W, X, Y, Z, ao, ap, x, y float32
	var aq, ar, as, at, au, av, aw int64
	aa = m.G0
	b = aa - 1072
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab != 0 {
		goto e
	}
	Fn25400(m, l0, l1, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = b + 1072
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z < 1 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = float32(0)
	i = 0
	p = D
	q = D
f:
	f = ad + i<<3
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	switch n {
	case 0, 1, 3:
		goto g
	case 2:
		goto h
	default:
	}
i:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = ae + i
	switch n {
	case 0, 1, 3:
		goto j
	case 2:
		A = o
		goto c
	default:
		l = o
		x = p
		y = q
	}
d:
	if l < z {
		i = l
		p = x
		q = y
		goto f
	}
	goto b
a:
	return
c:
	*(*float32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*float32)(unsafe.Add(a, uint32(b)+48)) = p
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	c = b + 48
	j = 0
k:
	r = *(*float32)(unsafe.Add(a, uint32(c)+28))
	g = *(*float32)(unsafe.Add(a, uint32(c)+4))
	s = base.F32_sub(r, g)
	t = *(*float32)(unsafe.Add(a, uint32(c)+24))
	h = *(*float32)(unsafe.Add(a, uint32(c)))
	u = base.F32_sub(t, h)
	E = base.F32_add(base.F32_abs(s), base.F32_abs(u))
	if base.F32_gt(E, float32(1)) == 0 {
		goto l
	}
	ak = *(*float32)(unsafe.Add(a, uint32(c)+12))
	F = *(*float32)(unsafe.Add(a, uint32(c)+8))
	al = *(*float32)(unsafe.Add(a, uint32(c)+20))
	G = *(*float32)(unsafe.Add(a, uint32(c)+16))
	J = base.F32_add(base.F32_abs(base.F32_sub(base.F32_mul(u, base.F32_sub(g, ak)), base.F32_mul(s, base.F32_sub(h, F)))), base.F32_abs(base.F32_sub(base.F32_mul(u, base.F32_sub(g, al)), base.F32_mul(s, base.F32_sub(h, G)))))
	v = G
	K = base.F32_mul(E, float32(0.25))
	w = F
m:
	if j == 992 {
		goto n
	}
	if base.F32_lt(J, K) == 0 {
		goto o
	}
n:
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*float32)(unsafe.Add(a, uint32(b)+8)) = t
	B = 1
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32))(m, l2, B, b+8, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = j + -32
p:
	if -1 < k {
		c = b + 48 + k
		j = k
		goto k
	}
	ao = *(*float32)(unsafe.Add(a, uint32(b)+36))
	ap = *(*float32)(unsafe.Add(a, uint32(b)+32))
	l = A
	x = ap
	y = ao
	goto d
h:
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = ag + i
	goto c
g:
	aq = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	goto i
j:
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32))(m, l2, n, b+16, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ai = *(*float32)(unsafe.Add(a, uint32(b)+20))
	aj = *(*float32)(unsafe.Add(a, uint32(b)+16))
	l = o
	x = aj
	y = ai
	goto d
l:
	H = *(*float32)(unsafe.Add(a, uint32(c)+8))
	am = *(*float32)(unsafe.Add(a, uint32(c)+12))
	I = *(*float32)(unsafe.Add(a, uint32(c)+16))
	an = *(*float32)(unsafe.Add(a, uint32(c)+20))
	J = base.F32_add(base.F32_add(base.F32_add(base.F32_abs(base.F32_sub(h, H)), base.F32_abs(base.F32_sub(g, am))), base.F32_abs(base.F32_sub(h, I))), base.F32_abs(base.F32_sub(g, an)))
	v = I
	K = float32(0.25)
	w = H
	goto m
o:
	C = j + 32
	e = b + 48 + C
	d = float32(0.5)
	L = base.F32_mul(base.F32_add(h, w), d)
	*(*float32)(unsafe.Add(a, uint32(e)+8)) = L
	N = base.F32_mul(base.F32_add(t, v), d)
	*(*float32)(unsafe.Add(a, uint32(c)+16)) = N
	O = base.F32_mul(base.F32_add(w, v), d)
	P = base.F32_mul(base.F32_add(L, O), d)
	*(*float32)(unsafe.Add(a, uint32(e)+16)) = P
	*(*float32)(unsafe.Add(a, uint32(e))) = h
	Q = base.F32_mul(base.F32_add(O, N), d)
	*(*float32)(unsafe.Add(a, uint32(c)+8)) = Q
	R = base.F32_mul(base.F32_add(P, Q), d)
	*(*float32)(unsafe.Add(a, uint32(c))) = R
	*(*float32)(unsafe.Add(a, uint32(e)+24)) = R
	S = *(*float32)(unsafe.Add(a, uint32(c)+20))
	T = *(*float32)(unsafe.Add(a, uint32(c)+12))
	U = base.F32_mul(base.F32_add(g, T), d)
	*(*float32)(unsafe.Add(a, uint32(e)+12)) = U
	V = base.F32_mul(base.F32_add(r, S), d)
	*(*float32)(unsafe.Add(a, uint32(c)+20)) = V
	W = base.F32_mul(base.F32_add(T, S), d)
	X = base.F32_mul(base.F32_add(U, W), d)
	*(*float32)(unsafe.Add(a, uint32(e)+20)) = X
	*(*float32)(unsafe.Add(a, uint32(e)+4)) = g
	Y = base.F32_mul(base.F32_add(W, V), d)
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = Y
	Z = base.F32_mul(base.F32_add(X, Y), d)
	*(*float32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*float32)(unsafe.Add(a, uint32(e)+28)) = Z
	k = C
	goto p
}
