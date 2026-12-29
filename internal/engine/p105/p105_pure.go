package p105

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p104"
	"math"
	"unsafe"
)

func Fn755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, b, B, C, D, f, E, p, g, h, d, F, G, H, I int32
	var q, J, i, K, r, j, k, e, L, N, O, P, s, Q, l, R int32
	var t, S, T, U, V, W, u, X, Y, n, Z, c, aa, ab, ac, v int32
	var ad, ae, af, ag, ah, ai, w, aj, ak, al, am, an, ao, ap, x, aq int32
	var ar, as, at, au, y, av, aw, o, ax, ay, az int32
	_ = z
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146078
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	C = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if C&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146079
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	f = Fn24916(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146080
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	p = f
	g = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146082
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	d = Fn24729(m, h, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146083
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-5335) < 2 {
		c = d
		goto e
	}
	q = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto e
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146095
	i = Fn24936(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146096
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	r = i
	j = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146098
	k = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	e = Fn24729(m, k, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146099
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if uint32(P+-5335) < 2 {
		l = e
		goto j
	}
	s = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	l = s
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146100
	if l0 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if R < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146101
	t = Fn536(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146102
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	T = Fn24896(m, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146103
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	V = Fn24896(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= T {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146104
	u = Fn536(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146105
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	Fn755(m, l0, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146095
	n = Fn24936(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146096
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n != 0 {
		r = n
		j = j + 1
		goto i
	}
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
a:
	return
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = az
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146084
	aa = Fn24813(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146085
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146086
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	v = Fn537(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146087
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	ae = Fn24896(m, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146088
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	ah = Fn24812(m, ac, ae, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146089
	w = Fn24809(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if w < ak {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if al != 0 {
		goto c
	}
m:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = base.I32_div_s(l0-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146079
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	o = Fn24916(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146080
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o != 0 {
		p = o
		g = g + 1
		goto g
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146090
	x = Fn537(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146091
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	ar = Fn24896(m, x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	at = Fn24896(m, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= ar {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146093
	y = Fn537(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146094
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	Fn755(m, l0, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, b, B, C, D, f, E, p, g, h, d, F, G, H, I int32
	var q, J, i, K, r, j, k, e, L, N, O, P, s, Q, l, R int32
	var t, S, T, U, V, W, u, X, Y, n, Z, c, aa, ab, ac, v int32
	var ad, ae, af, ag, ah, ai, w, aj, ak, al, am, an, ao, ap, x, aq int32
	var ar, as, at, au, y, av, aw, o, ax, ay, az int32
	_ = z
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146106
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	C = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if C&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146107
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	f = Fn24891(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146108
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	p = f
	g = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146110
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	d = Fn24729(m, h, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146111
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-5335) < 2 {
		c = d
		goto e
	}
	q = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto e
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146123
	i = Fn24937(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	r = i
	j = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146126
	k = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	e = Fn24729(m, k, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if uint32(P+-5335) < 2 {
		l = e
		goto j
	}
	s = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	l = s
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146128
	if l0 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if R < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146129
	t = Fn537(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146130
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	T = Fn24896(m, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146131
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	V = Fn24896(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= T {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146132
	u = Fn537(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146133
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	Fn756(m, l0, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146123
	n = Fn24937(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n != 0 {
		r = n
		j = j + 1
		goto i
	}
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
a:
	return
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = az
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146112
	aa = Fn24813(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146113
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146114
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	v = Fn536(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146115
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	ae = Fn24896(m, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146116
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	ah = Fn24812(m, ac, ae, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146117
	w = Fn24809(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if w < ak {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if al != 0 {
		goto c
	}
m:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = base.I32_div_s(l0-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146107
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	o = Fn24891(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146108
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o != 0 {
		p = o
		g = g + 1
		goto g
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146118
	x = Fn536(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146119
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	ar = Fn24896(m, x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146120
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	at = Fn24896(m, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= ar {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146121
	y = Fn536(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146122
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	Fn756(m, l0, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, B, b, C, D, n, h, E, F, G, H, I, e, J, i, K int32
	var L, N, O, P, d, Q, j, s, R, S, T, U, V, k, t, W int32
	var c, X, Y, Z, aa, o, ab, ac, ad, p, l, ae, af, ag, ah, ai int32
	var aj, f, q, ak, u, v, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, w, x, ax, ay, az, y, aA, g, aB, aC, aD int32
	var z, A int64
	_, _, _ = ap, as, av
	r = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 519832776736773
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	if l2 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121034
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D <= 0 {
		goto d
	}
	n = (l2 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121035
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h != 0 {
		goto i
	}
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121036
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J <= 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i != 0 {
		goto j
	}
	d = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121038
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q <= 2 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121039
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	s = 0
	if j == s {
		k = s
		goto g
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if T&-2 == 5120 {
		k = j
		goto g
	}
	U = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = U
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121040
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if t&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = t | 1
	Fn820(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121041
	c = Fn22911(m, 82553200)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121042
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1344(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121043
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121044
	Z = Fn24758(m, d, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto l
	}
	if k != 0 {
		p = k
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121045
	o = Fn22911(m, 83713752)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121046
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn24747(m, o, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = o
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121047
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	l = Fn24934(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121048
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if l != 0 {
		goto n
	}
	f = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121049
	q = Fn834(m, f, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if q == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121050
	u = *(*int32)(unsafe.Add(a, uint32(q)+16))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	al = *(*int32)(unsafe.Add(a, uint32(q)+40))
	am = Fn826(m, l1, e, u, c, p, al, v)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		g = c
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121051
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = Fn24794(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121052
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	as = Fn24794(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121053
	au = *(*int32)(unsafe.Add(a, _consts[9]))
	av = Fn24794(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = c
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	m.G0 = b + 48
	return g
d:
	Fn22930(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-5333) < 2 {
		e = h
		goto e
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		e = H
		goto e
	}
a:
	return 0
j:
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if N&-2 == 5120 {
		d = i
		goto f
	}
	O = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
	goto f
l:
	y = b + 28
	A = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(y))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121057
	if l1 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+580))
	g = aA
	goto c
n:
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+16))
	if ah&-2 == 5362 {
		f = l
		goto h
	}
	ai = Fn25607(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = ai
	goto h
o:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121054
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121055
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	ax = Fn826(m, l1, e, w, c, d, 15, x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		g = c
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121056
	Fn827(m, b, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = c
	goto c
}
func Fn879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, b, J, K, L, N, O, t, e, P, Q, R, d, S, T int32
	var l, U, f, V, W, X, u, Y, n, Z, aa, ab, ac, g, ad, o int32
	var ae, af, p, ag, v, w, x, ah, y, z, ai, aj, ak, q, al, r int32
	var h, am, A, s, i, an, ao, ap, aq, ar, as, c, B, C, at, D int32
	var au, av, aw, j, k, ax, ay int32
	var E, F, G int64
	_ = H
	H = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 616692879196164
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if K&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143586
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	N = Fn24970(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = l0
		goto e
	}
	t = l0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143587
	e = Fn24959(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143586
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Q = Fn24970(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		t = e
		goto f
	}
	d = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143588
	S = Fn24955(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143589
	l = Fn22911(m, 82568424)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143590
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143591
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143593
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if uint32(X+-5351) < 2 {
		n = f
		goto h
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
	n = u
h:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = base.I32_div_s(n-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143594
	g = Fn24955(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143595
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	o = Fn24955(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143596
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if o == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 143597
	p = Fn24955(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143598
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if p == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143599
	x = Fn24718(m, af+1, v, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143600
	if g == y {
		goto b
	}
	z = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = base.I32_div_s(g-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 143601
	q = Fn24955(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143602
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143603
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	h = Fn24955(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143604
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143606
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if r == s {
		goto b
	}
	i = Fn24721(m, r, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143607
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		c = s
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+16))
	if aq&-2 == 5414 {
		c = i
		goto c
	}
	ar = Fn25607(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = ar
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143608
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	C = Fn24716(m, l1, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143609
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if c == 0 {
		goto b
	}
	D = 0
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = base.I32_div_s(c-av, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143610
	if j == D {
		goto b
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 143611
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = G
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ax
	m.G0 = b + 32
	return c
a:
	return 0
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
}
func Fn991(m *base.Module, l0 int32) {
	a := m.M
	var I, J, b, K, L, N, q, O, c, j, P, r, k, l, g, Q int32
	var R, S, T, s, U, t, u, n, V, v, W, X, w, Y, Z, x int32
	var aa, h, ab, ac, ad, y, ae, z, o, af, A, ag, i, ah, ai, aj int32
	var B, ak, C, p, al, D, am, E, an, d, e, f, ao, ap, aq, ar int32
	var as, F, G, H, at, au, av, aw int32
	_ = I
	I = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 140151
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if L&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140152
	q = Fn24860(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	c = q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140153
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	j = Fn24916(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140154
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	r = j
	k = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140156
	l = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	g = Fn24729(m, l, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140157
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if uint32(T+-5335) < 2 {
		t = g
		goto i
	}
	s = Fn25607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	t = s
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140158
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140153
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	n = Fn24916(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140154
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	r = n
	k = k + 1
	goto h
a:
	return
b:
	Fn22909(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140174
	E = Fn24860(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if E == 0 {
		goto j
	}
	d = E
	e = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140175
	f = Fn24906(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	ap = Fn24908(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 2 {
		goto l
	}
	G = d
m:
	if f != 0 {
		d = f
		e = G
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140180
	H = Fn24860(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140181
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	Fn24920(m, H, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = av
	m.G0 = b + 32
	return
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140159
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	v = Fn24916(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140160
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	Fn24974(m, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140161
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	w = Fn24891(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140162
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	Fn24974(m, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140163
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	x = Fn24932(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140165
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if h == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+16))
	if uint32(ad+-5349) < 2 {
		z = h
		goto o
	}
	y = Fn25607(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	z = y
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140167
	o = *(*int32)(unsafe.Add(a, uint32(z)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	Fn1484(m, o, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140168
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	A = Fn24931(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140170
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if i == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+16))
	if uint32(aj+-5349) < 2 {
		C = i
		goto p
	}
	B = Fn25607(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	C = B
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140172
	p = *(*int32)(unsafe.Add(a, uint32(C)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	Fn1484(m, p, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140173
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	D = Fn24906(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if D != 0 {
		c = D
		goto g
	}
	goto c
d:
	goto n
l:
	if e == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140177
	Fn24907(m, e, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140179
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if F == 0 {
		goto b
	}
	G = e
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140178
	Fn24861(m, l0, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1020(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, c, a6, a7, a8 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d, h, k, o, r, u, x, A, D, G, J, N, Q, T, W, Z
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ac, af, ai, al, ao, ar, au, ax, aA, aD, aG, aJ, aM, aP, aS, aV
	_, _, _ = aY, a1, a4
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 140825
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	h = Fn24794(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140826
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = Fn24794(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140827
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = Fn24794(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140828
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	r = Fn24794(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140829
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	u = Fn24794(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140830
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = Fn24794(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140831
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = Fn24794(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140832
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	D = Fn24794(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140833
	F = *(*int32)(unsafe.Add(a, _consts[20]))
	G = Fn24794(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140834
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn24794(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140835
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	N = Fn24794(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140836
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = Fn24794(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140837
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	T = Fn24794(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140838
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	W = Fn24794(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140839
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = Fn24794(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140840
	ab = *(*int32)(unsafe.Add(a, _consts[27]))
	ac = Fn24794(m, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140841
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
	af = Fn24794(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140842
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	ai = Fn24794(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140843
	ak = *(*int32)(unsafe.Add(a, _consts[30]))
	al = Fn24794(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140844
	an = *(*int32)(unsafe.Add(a, _consts[31]))
	ao = Fn24794(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140845
	aq = *(*int32)(unsafe.Add(a, _consts[32]))
	ar = Fn24794(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140846
	at = *(*int32)(unsafe.Add(a, _consts[33]))
	au = Fn24794(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140847
	aw = *(*int32)(unsafe.Add(a, _consts[34]))
	ax = Fn24794(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140848
	az = *(*int32)(unsafe.Add(a, _consts[35]))
	aA = Fn24794(m, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140849
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	aD = Fn24794(m, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140850
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	aG = Fn24794(m, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140851
	aI = *(*int32)(unsafe.Add(a, _consts[37]))
	aJ = Fn24794(m, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140852
	aL = *(*int32)(unsafe.Add(a, _consts[38]))
	aM = Fn24794(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140853
	aO = *(*int32)(unsafe.Add(a, _consts[39]))
	aP = Fn24794(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140854
	aR = *(*int32)(unsafe.Add(a, _consts[40]))
	aS = Fn24794(m, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140855
	aU = *(*int32)(unsafe.Add(a, _consts[32]))
	aV = Fn24794(m, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140856
	aX = *(*int32)(unsafe.Add(a, _consts[33]))
	aY = Fn24794(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140857
	a0 = *(*int32)(unsafe.Add(a, _consts[41]))
	a1 = Fn24794(m, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140858
	a3 = *(*int32)(unsafe.Add(a, _consts[42]))
	a4 = Fn24794(m, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140859
	c = Fn22911(m, 82591976)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140861
	Fn22925(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, L, b, N, O, P, Q, R, n, S, o, v, i, T, U, V int32
	var W, X, Y, p, q, Z, w, aa, x, ab, y, ac, ad, ae, z, af int32
	var f, g, ag, ah, r, ai, s, A, j, aj, ak, al, am, an, ao, t int32
	var h, ap, B, aq, ar, as, C, at, d, au, av, aw, D, E, ax, ay int32
	var az, k, F, aA, e, aB, G, aC, aD, H, u, aE, aF, l, aG, I int32
	var c, aH, aI int32
	var J int64
	_ = K
	K = 0
	L = m.G0
	b = L - 32
	m.G0 = b
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 510478337966084
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if O&1 != 0 {
		goto g
	}
	Fn25031(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118856
	Q = Fn24908(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118857
	n = Fn24916(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118858
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118860
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if o == 0 {
		goto c
	}
	v = 0
	i = Fn24729(m, o, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118862
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		p = v
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if uint32(W+-5335) < 2 {
		p = i
		goto e
	}
	X = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = X
e:
	q = Fn24959(m, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118863
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	w = Fn536(m, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118864
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = Fn24880(m, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = Fn537(m, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118866
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	ad = Fn24880(m, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = x
	g = ad
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118868
	ag = Fn24908(m, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118869
	r = Fn24916(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118870
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118872
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto c
	}
	A = 0
	j = Fn24729(m, s, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118874
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		t = A
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+16))
	if uint32(am+-5335) < 2 {
		t = j
		goto f
	}
	an = Fn25607(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = an
f:
	h = Fn24959(m, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118875
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	B = Fn536(m, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118876
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	ar = Fn24880(m, B)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == l0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118877
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	C = Fn536(m, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118878
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	d = Fn24880(m, C)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if d == f {
		goto d
	}
	if d == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118879
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	av = Fn1070(m, d, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		c = d
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118880
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	E = Fn537(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118881
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	ay = Fn24880(m, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == l0 {
		c = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118882
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	F = Fn537(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118883
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	e = Fn24880(m, F)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if e == 0 {
		c = k
		goto b
	}
	if e == f {
		c = k
		goto b
	}
	if e == g {
		c = k
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118884
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aC = Fn1070(m, e, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto k
	}
	H = G
l:
	c = H
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aH
	m.G0 = b + 32
	return c
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118867
	z = Fn24880(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = z
	g = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118885
	u = 0
	aE = Fn24880(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == l0 {
		c = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 118886
	l = Fn24880(m, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if l == 0 {
		c = u
		goto b
	}
	if l == f {
		c = u
		goto b
	}
	if l == g {
		goto m
	}
	I = l
n:
	c = I
	goto b
k:
	H = e
	goto l
m:
	I = 0
	goto n
}
func Fn1278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, L, b, N, O, P, n, c, Q, R, S, T, U, v, V, w int32
	var W, o, d, X, Y, Z, aa, x, ab, y, z, A, e, f, p, g int32
	var ac, ad, ae, af, B, ag, C, h, ah, q, ai, r, i, aj, ak, al int32
	var am, D, an, E, j, ao, s, t, F, ap, aq, ar, as, G, at, H int32
	var u, k, au, av, aw, ax, ay, I, az, J, l, aA, aB int32
	_ = K
	K = 0
	L = m.G0
	b = L - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 153035
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if O&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153036
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153038
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto a
	}
	c = Fn24721(m, n, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153040
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if U&-2 == 5438 {
		w = c
		goto g
	}
	v = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if v == 0 {
		goto a
	}
	w = v
g:
	W = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if W != 0 {
		l = R
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153042
	o = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto a
	}
	d = Fn24721(m, o, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153044
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+16))
	if aa&-2 == 5438 {
		y = d
		goto h
	}
	x = Fn25607(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	y = x
h:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	if l1 == l2 {
		l = z
		goto c
	}
	A = 0
	e = A
	f = A
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153050
	p = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto a
	}
	g = Fn24721(m, p, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153052
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+16))
	if af&-2 == 5438 {
		C = g
		goto j
	}
	B = Fn25607(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if B == 0 {
		goto a
	}
	C = B
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153053
	h = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153054
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ah <= f {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32((h+15)&-4+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153055
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ai == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153057
	r = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto a
	}
	i = Fn24721(m, r, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153059
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+16))
	if am&-2 == 5438 {
		E = i
		goto l
	}
	D = Fn25607(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if D == 0 {
		goto a
	}
	E = D
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153060
	j = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153061
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ao <= f {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32((j+15)&-4+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153062
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153064
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t == 0 {
		goto a
	}
	ap = Fn24720(m, t, F)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153065
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	ar = Fn1278(m, l0, ap, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		goto e
	}
k:
	G = e + 4
	if G == 12 {
		goto m
	}
	e = G
	f = f + 1
	goto i
b:
	return 0
a:
	Fn22909(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aA
	m.G0 = b + 32
	return l
m:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153046
	u = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if u == H {
		goto a
	}
	k = Fn24721(m, u, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 153048
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto a
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = *(*int32)(unsafe.Add(a, uint32(aw+ax<<3)+16))
	if ay&-2 == 5438 {
		J = k
		goto n
	}
	I = Fn25607(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if I == 0 {
		goto a
	}
	J = I
n:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	l = av
	goto c
d:
	Fn22930(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = 1
	goto c
	goto e
}
func Fn1680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, H, b, I, d, v, c, h, e, i, J, j, K, f, g, w int32
	var k, x, l, y, z, n, L, A, B, C, D, N, o, E, F, p int32
	var O, P, Q, q, R, S, T, U, V, W, r, X, Y, Z, aa, s int32
	var ab, ac, ad, ae, t, af, ag, ah, ai, u, aj, ak, al, am int32
	G = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	if l3 < 1 {
		F = G
		goto e
	}
	d = l0 + 12
	v = 0
	c = v
	h = v
	e = (l1 + 13) & -2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34427
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34428
	i = c + l2
	if i < 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J <= i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34429
	if l1 == 0 {
		goto c
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(d+i))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34430
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K <= h {
		goto b
	}
	f = c + 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(j)
	if j <= -1 {
		goto g
	}
	o = f
h:
	E = h + 1
	if o < l3 {
		c = o
		h = E
		e = e + 2
		goto f
	}
	F = E
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34446
	p = Fn22911(m, 82575928)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34447
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn1587(m, p, l1, 0, F)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34443
	u = Fn22911(m, 82575672)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34444
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	ak = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn1605(m, u, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34445
	Fn22925(m, u)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34439
	t = Fn22911(m, 82575672)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	ag = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn1605(m, t, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34441
	Fn22925(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34434
	s = Fn22911(m, 82575672)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34435
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	ac = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn1605(m, s, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34436
	Fn22925(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34431
	r = Fn22911(m, 82575672)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34432
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Y = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn1605(m, r, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34433
	Fn22925(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34448
	q = Fn22911(m, 82575672)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34449
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	S = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn1605(m, q, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34450
	Fn22925(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = j & 65535
	if g&224 == 192 {
		goto m
	}
	if g&240 != 224 {
		goto l
	}
	w = c + 2
	if l3 <= w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34437
	k = f + l2
	if k < 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x <= k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34438
	l = w + l2
	if l < 0 {
		goto b
	}
	if uint32(x) <= uint32(l) {
		goto b
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(d+k))))
	if y&192 != 128 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	if z&192 != 128 {
		goto d
	}
	B = c + 3
	C = y<<6&4032 | g<<12
	D = z
n:
	N = D&63 | C
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(N)
	o = B
	goto h
m:
	if l3 <= f {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34442
	n = f + l2
	if n < 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if L <= n {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	if A&192 != 128 {
		goto i
	}
	B = c + 2
	C = g << 6 & 1984
	D = A
	goto n
a:
	return 0
}
func Fn2353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, b, B, n, C, d, D, E, o, c, F, e, G, H, I int32
	var J, K, g, L, h, N, p, O, P, Q, q, R, S, T, U, r int32
	var s, V, W, i, X, j, Y, Z, t, aa, ab, ac, u, ad, ae, af int32
	var k, ag, ah, ai, aj, ak, al, am, an, ao, f, ap, l, aq, ar, as int32
	var v, w, x, y, at int64
	_, _ = z, ab
	z = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21696
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	if n&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = n | 1
	Fn2302(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21697
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21698
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = Fn2356(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21699
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21700
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E <= 0 {
		goto c
	}
	o = (d + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21701
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F <= 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21702
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21703
	if l1 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21704
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = Fn2311(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 63 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21705
	g = Fn2357(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21707
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn2358(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	p = Fn2357(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21710
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if h == 0 {
		goto b
	}
	P = Fn2359(m, h, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21711
	if c == q {
		goto b
	}
	r = 21713
	s = P
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	V = Fn2322(m, c, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = Fn2355(m, V, (s+5)*(I*H), l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if i == j {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21722
	Y = Fn2311(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 63 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21723
	t = Fn2315(m, base.I64_extend_i32_s(i))
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21724
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 145311628525568
	u = Fn2337(m, c, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21725
	k = Fn22911(m, 82593744)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn2331(m, k, u, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = k
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	m.G0 = b + 48
	return l
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn2331(m, f, c, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = f
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21731
	an = Fn22911(m, 82593744)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21732
	f = an
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21714
	v = Fn2312(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21715
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	w = Fn2312(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21717
	x = v >> 63
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21718
	y = w >> 63
	T = Fn2354(m, (v^x-x)<<1, w^y-y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21719
	if c == 0 {
		goto b
	}
	r = 21721
	s = T
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21729
	al = Fn22911(m, 82593744)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21730
	f = al
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21727
	at = Fn2312(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21728
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aj = Fn2333(m, at+base.I64_extend_i32_s(i), l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = aj
	goto d
}
func Fn2404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, e, f, j, k, l, n, o, p, c, q, r, s int32
	var t, d, u, v, w, x int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38599
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	if f&e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = f | 1
	Fn2405(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	if l1 < 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 32
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38600
	d = Fn22911(m, 82572704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	v = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn1605(m, d, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38602
	Fn22925(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38603
	c = Fn22911(m, 82573472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn1605(m, c, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38605
	Fn22925(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2405(m *base.Module) {
	a := m.M
	var C, D, b, E, c, F, p, G, H, d, I, q, J, K, e, L int32
	var r, N, O, f, P, Q, s, R, S, g, T, U, t, h, V, i int32
	var j, u, v, W, w, k, X, x, Y, y, l, Z, n, o, z, A int32
	var aa, B, ab int32
	C = 0
	D = m.G0
	b = D - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 38606
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	c = Fn22911(m, 82595912)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 38607
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	Fn2404(m, c, 34, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 38608
	d = Fn22911(m, 82595912)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 38609
	q = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	Fn2404(m, d, 7, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 38610
	e = Fn22911(m, 82595912)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 38611
	r = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	Fn2404(m, e, 16, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 38612
	f = Fn22911(m, 82595912)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 38613
	Q = 0
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	Fn2404(m, f, Q, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 38614
	g = Fn22907(m, 82491784, 10)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+96))) = 261993005166
	*(*int64)(unsafe.Add(a, uint32(b+88))) = 476741369961
	*(*int64)(unsafe.Add(a, uint32(b+80))) = 493921239145
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 425201762405
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 489626271856
	U = m.G0
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = U - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 64
	if t < 1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = (g + 13) & -2
	j = V
	u = t
c:
	v = j + 4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(W)
	w = u + -1
	if w != 0 {
		i = i + 2
		j = v
		u = w
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[55])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 38615
	k = Fn22907(m, 82491784, 13)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 61
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 433791696996
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 476741369933
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 442381631598
	x = 16
	*(*int64)(unsafe.Add(a, uint32(b+x))) = 450971566180
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 472446402677
	*(*int64)(unsafe.Add(a, uint32(b))) = 476741369970
	Y = m.G0
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = Y - x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	if y < 1 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = (k + 13) & -2
	o = Z
	z = y
e:
	A = o + 4
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aa)
	B = z + -1
	if B != 0 {
		n = n + 2
		o = A
		z = B
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, _consts[56])) = k
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 128
	return
a:
	return
}
func Fn2534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, l, c, n, f, o, g, h, i, p, d, q, j, r int32
	var s, t, u, v int32
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 7706
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7707
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn2495(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = 8
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = o << 1
	if g < f {
		goto c
	}
	h = g
d:
	i = Fn3637(m, c, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7711
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	d = Fn2491(m, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7712
	if d == j {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7713
	s = Fn2463(m, d, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	m.G0 = b + 32
	return s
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
a:
	return 0
c:
	h = f
	goto d
}
func Fn2915(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var s, t, b, u, c, v, w, x, y, j, z, A, e, g, B, C int32
	var D, E, F, G, H, I, J, k, K, l, L, N, n, O, h, P int32
	var o, Q, f, R, S, T, i, U, V, W, p, q, X, Y, Z, aa int32
	var ab, ac, ad, ae int32
	var r, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var d int64
	_, _ = s, V
	s = 0
	r = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 235643380695044
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	c = Fn2879(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 != 436 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54866
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	j = *(*int32)(unsafe.Add(a, _consts[57]))
	if j&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = j | 1
	Fn2888(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 54868
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == A {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54869
	if g < 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B <= g {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+g<<2)))
	switch C + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54880
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	h = Fn22911(m, 82644576)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54881
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	o = Fn1583(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54882
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	f = Fn22911(m, 82569200)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54883
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54884
	T = *(*int32)(unsafe.Add(a, _consts[59]))
	i = Fn1572(m, f, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54886
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto c
	}
	V = Fn1572(m, i, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54887
	q = Fn1573(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54888
	Fn1605(m, h, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54889
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, h)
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
d:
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 54892
	goto c
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	m.G0 = b + 32
	return d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54892
	at = Fn2918(m, l2, l0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = at
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54890
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	as = Fn2916(m, l0, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = as
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54876
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	k = *(*int32)(unsafe.Add(a, _consts[60]))
	if k&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = k | 1
	Fn2850(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54878
	l = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	aq = Fn2896(m, c, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54879
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	ar = Fn2896(m, l0, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = aq - ar
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54875
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ao = Fn2917(m, l0, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ap = base.I64_div_s(ao, int64(12000))
	d = ap
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54874
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	am = Fn2917(m, l0, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	an = base.I64_div_s(am, int64(1200))
	d = an
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54873
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ak = Fn2917(m, l0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	al = base.I64_div_s(ak, int64(120))
	d = al
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54872
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ai = Fn2917(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aj = base.I64_div_s(ai, int64(12))
	d = aj
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54871
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ah = Fn2917(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = ah
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54870
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	af = Fn2916(m, l0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ag = base.I64_div_s(af, int64(7))
	d = ag
	goto b
}
func Fn3812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, b, x, o, y, z, A, B, C, D, E, F, j, G, d int32
	var H, I, J, k, g, K, c, L, N, p, O, P, h, Q, R, S int32
	var T, U, e, q, i, V, W, f, r, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, l, ag, ah, ai, aj, ak, al, n, am, an, ao, ap int32
	var s, t, u int64
	v = 0
	w = m.G0
	b = w - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if l1 == v {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o+y<<3)+16))
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	if z&-2 == 834 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49724
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 11940009082880
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 12
	B = *(*int32)(unsafe.Add(a, uint32(o+A<<3)+116))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	if C == E {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49726
	j = Fn3813(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49728
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	d = Fn3814(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49729
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49730
	I = Fn3815(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto h
	}
	k = b + 28
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49731
	g = Fn3816(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49732
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49733
	c = Fn3817(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49734
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49735
	p = Fn2005(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49736
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	Fn3811(m, l0, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49738
	h = Fn1944(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == R {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49740
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h == 0 {
		goto b
	}
	S = Fn1947(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S != U {
		goto l
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49744
	if i == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49745
	if e < 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if V <= e {
		goto c
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(i+e)+12)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49746
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	r = Fn3818(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49747
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49748
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y <= e {
		goto c
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = base.I32_div_s(f-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4+e<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49730
	ad = Fn3815(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto i
	}
h:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = af
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	m.G0 = b + 64
	return
c:
	Fn22930(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49741
	n = Fn22911(m, 82584184)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49742
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn1610(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49743
	Fn22925(m, n)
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
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49724
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49752
	Fn3819(m, l0, l1)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto m
	}
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 49749
	l = Fn22911(m, 82573472)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49750
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn1610(m, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49751
	Fn22925(m, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49737
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3828(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, b, E, s, F, G, H, I, J, K, L, N, O, t, k int32
	var l, P, u, Q, v, w, R, g, S, T, n, U, V, o, W, X int32
	var Y, x, Z, aa, ab, p, d, e, h, c, ac, i, ad, ae, j, af int32
	var y, ag, q, ah, ai, aj, f, ak, z, al, am, A, an, r, ao, ap int32
	var aq, ar int32
	var B int64
	_ = X
	C = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if l1 == C {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s+F<<3)+16))
	if G&-2 != 834 {
		goto d
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49791
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 11940009082880
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	J = *(*int32)(unsafe.Add(a, uint32(s+I<<3)+116))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	if K == N {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t == k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49793
	l = Fn22911(m, 82584184)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49794
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	u = Fn1583(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49795
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = Fn1583(m, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49796
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	g = Fn22911(m, 82569200)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1584(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49798
	n = Fn1572(m, g, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49800
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[62]))
	o = Fn1572(m, n, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49802
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if o == 0 {
		goto b
	}
	X = Fn1572(m, o, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 49803
	x = Fn1573(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49804
	Fn1605(m, l, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 49805
	Fn22925(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22930(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	m.G0 = b + 48
	return
d:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49816
	Fn3541(m, l0, l1)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto f
	}
a:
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49806
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if p == 0 {
		goto b
	}
	d = p
	e = 12
	h = 0
h:
	c = e + -12
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac <= c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49808
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49809
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ad <= c {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i+e))))
	if ae == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49810
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49811
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if af <= c {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32((j+15)&-4+h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49812
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag <= c {
		goto c
	}
	q = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = base.I32_div_s(d-ai, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ah+aj))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4+h))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49813
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49814
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ak <= c {
		goto c
	}
	z = f + e
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if al != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49815
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am <= c {
		goto c
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(A)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = an + A
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49806
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if r != 0 {
		d = r
		e = e + 1
		h = h + 4
		goto h
	}
	goto b
	goto b
}
func Fn4061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, F, b, G, H, o, I, p, J, r, s, t, K, L, N, O int32
	var g, P, Q, R, u, S, T, v, U, w, V, W, q, X, Y, h int32
	var c, Z, aa, ab, x, e, ac, ad, f, ae, y, af, ag, ah, ai, aj int32
	var ak, z, al, am, an, i, j, k, ao, ap, aq, ar, A, as, at, B int32
	var au, av, aw, ax, l, ay, az, aA, aB, C, aC, aD, D, aE, aF, aG int32
	var aH, n, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	_ = E
	E = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3681
	o = Fn3988(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3682
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = o & 2147483647
	t = base.I32_rem_s(s, J)
	if l1 == r {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3683
	K = Fn3464(m, l0, l1, t, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3685
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if 4294967293 < uint32(R+-1501) {
		n = g
		goto d
	}
	u = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if u != 0 {
		n = u
		goto d
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T + v
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = U + v
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w <= V {
		h = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3687
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	Fn3467(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3688
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Y = base.I32_rem_s(s, X)
	h = Y
j:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3689
	c = Fn22911(m, 82672392)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3690
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	aa = 0
	ab = m.G0
	x = 16
	e = ab - x
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 45492293599232
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	Fn4011(m, c, l1, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = e + x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3691
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3692
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ae <= h {
		goto e
	}
	y = (f+15)&-4 + h<<2
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = base.I32_div_s(c-ai, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ah+aj))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3693
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ak <= h {
		goto e
	}
	z = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	an = base.I32_div_s(f-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if l3 == z {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k == 0 {
		goto l
	}
	ao = base.I32_div_s(k-j, int32(2048))
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ao))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = c
m:
	A = 0
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	B = 2048
	au = base.I32_div_s(c-at, B)
	*(*uint8)(unsafe.Add(a, uint32(as+au))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = base.I32_div_s(l0-aw, B)
	*(*uint8)(unsafe.Add(a, uint32(av+ax))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	d = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3695
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = base.I32_div_s(d-aM, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aL+aN))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	m.G0 = b + 32
	return aJ
a:
	return 0
e:
	Fn22930(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3684
	N = Fn3466(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto h
d:
	if l4 == 0 {
		d = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3694
	Fn4062(m, l0, n, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = n
	goto c
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l == 0 {
		goto n
	}
	ay = base.I32_div_s(l-j, int32(2048))
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ay))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = c
o:
	C = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	D = 2048
	aE = base.I32_div_s(c-aD, D)
	*(*uint8)(unsafe.Add(a, uint32(aC+aE))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = base.I32_div_s(l0-aG, D)
	*(*uint8)(unsafe.Add(a, uint32(aF+aH))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	d = c
	goto c
l:
	aq = base.I32_div_s(l0-j, int32(2048))
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aq))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	goto m
n:
	aA = base.I32_div_s(l0-j, int32(2048))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aA))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	goto o
}
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, E, b, F, G, H, I, J, K, c, L, n, N, o, O, g int32
	var P, p, Q, q, r, R, s, S, T, d, U, e, V, i, t, u int32
	var W, v, j, X, Y, Z, w, aa, ab, f, ac, ad, ae, af, ag, ah int32
	var x, ai, y, aj, z, ak, A, al, am, an, ao, ap, k, aq, ar, B int32
	var as, l, at, au, av, aw int32
	var C, D int64
	_ = S
	h = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 292384193642501
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if l1 == h {
		c = h
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if 4294967293 < uint32(I+-1453) {
		c = l1
		goto c
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68077
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68078
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	L = *(*int32)(unsafe.Add(a, _consts[63]))
	n = Fn15667(m, l3, L, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68080
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if c == 0 {
		goto b
	}
	o = Fn5511(m, c, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	g = Fn5521(m, c, 1, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68083
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	p = Fn5530(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68084
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68085
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	r = Fn12457(m, p, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68086
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	S = Fn5531(m, c, l2, g, r, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68087
	d = Fn5507(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	e = Fn5970(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68089
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68090
	u = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	if e == t {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if W == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68091
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	j = Fn15668(m, l3, v, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68092
	Y = Fn12279(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
f:
	if f == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68094
	ac = Fn12301(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68095
	if d == 0 {
		goto b
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = base.I32_div_s(d-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = f
h:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68096
	ai = *(*int32)(unsafe.Add(a, _consts[65]))
	y = Fn15667(m, l3, ai, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68097
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	z = Fn18063(m, y)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68098
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	if d == 0 {
		goto b
	}
	A = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	an = base.I32_div_s(d-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68099
	ao = Fn8460(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	B = ao
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = as
	m.G0 = b + 48
	return B
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 68101
	l = Fn22911(m, 82587408)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68102
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn1610(m, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68103
	Fn22925(m, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68093
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	aa = Fn12278(m, j, u, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = aa
	goto f
g:
	k = b + 28
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(k))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 68100
	aq = Fn8461(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = aq
	goto i
}
func Fn6068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, A, f, B, d, o, C, D, p, E, F, G, H, I int32
	var J, g, c, i, K, L, j, e, q, N, O, P, Q, k, R, h int32
	var S, r, T, U, V, s, W, t, X, u, Y, Z, aa, ab, ac, v int32
	var ad, ae, af, ag, w, ah, x, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, l, at, au int32
	var n int64
	_ = V
	y = 0
	z = m.G0
	b = z - 64
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 416792216338438
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416435734052865
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 4
	if f == y {
		goto b
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if d == B {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(o+C<<3)+16))
	if uint32(D+-5051) < 4294967294 {
		goto c
	}
	p = b + 4
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(o+E<<3)+16))
	if 4294967293 < uint32(F+-5051) {
		g = f
		c = d
		i = p
		goto e
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	g = I
	c = G
	i = J
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97045
	K = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416440029020161
	if g == K {
		goto b
	}
	L = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97046
	j = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == L {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97048
	e = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = base.I32_div_s(e-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97050
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	Fn6069(m, k, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97051
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn22911(m, 82772576)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97052
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	T = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if T&1 != 0 {
		goto g
	}
	Fn12513(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97053
	V = 0
	s = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 106054
	t = Fn9665(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 106055
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	u = Fn6049(m, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97054
	ab = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn6062(m, h, r, l1, s, Z, u, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = base.I32_div_s(c-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97055
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 106054
	w = Fn9665(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 106055
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	x = Fn6049(m, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97056
	Fn6050(m, l0, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 97057
	al = Fn8460(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = al
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = at
	m.G0 = b + 64
	return l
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97059
	aq = *(*int32)(unsafe.Add(a, _consts[66]))
	ar = Fn8458(m, aq)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		l = ar
		goto d
	}
a:
	return 0
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 97058
	an = *(*int32)(unsafe.Add(a, _consts[66]))
	ao = Fn8458(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = ao
	goto d
}
func Fn6469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, B, b, C, D, E, F, G, H, c, I, h, J, K, L, N int32
	var n, o, O, p, P, Q, i, e, R, f, q, S, T, U, V, W int32
	var r, X, j, s, t, d, k, Y, Z, aa, u, l, v, ab, ac, ad int32
	var w, ae, x, af, ag, ah, y, ai, aj, ak, al, am, an, z, ao, ap int32
	var A int64
	g = 0
	B = m.G0
	b = B - 64
	m.G0 = b
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 319141839896581
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	if l1 == g {
		c = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if F&-2 == 1454 {
		c = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	I = *(*int32)(unsafe.Add(a, _consts[69]))
	h = Fn15667(m, l3, I, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74310
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	L = Fn2174(m, h, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74311
	if L != 0 {
		goto e
	}
	n = 89437136
f:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	O = *(*int32)(unsafe.Add(a, _consts[71]))
	p = Fn15667(m, l3, O, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74313
	Q = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416435734052865
	e = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e == Q {
		goto b
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	f = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if f == R {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(q+S<<3)+16))
	if uint32(T+-5055) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74315
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+16))
	if uint32(V+-5055) < 4294967294 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	W = *(*int32)(unsafe.Add(a, uint32(e)+28))
	t = W
	d = f
h:
	k = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = base.I32_div_s(d-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74318
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416440029020161
	l = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	if l == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74319
	v = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	Fn6249(m, d, v, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74320
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 106054
	w = Fn9665(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 106055
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	x = Fn6049(m, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74321
	Fn6050(m, c, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74322
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	Fn6044(m, c, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74323
	aj = Fn8460(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = aj
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ao
	m.G0 = b + 64
	return z
a:
	return 0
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
e:
	n = 89437144
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 74324
	al = *(*int32)(unsafe.Add(a, _consts[72]))
	am = Fn8458(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = am
	goto i
g:
	r = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74316
	j = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 74317
	s = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if r == 0 {
		goto b
	}
	t = s
	d = r
	goto h
}
func Fn6530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, r, s, t, d, u, v, w, x int32
	var y, z, A, B, C, D, E, F, f, G, H, I, J, K, L, N int32
	var O, P, Q, g, R, S, T, U, V, W, X, Y, Z, aa, h, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, i, aw, ax, ay, az, aA, aB, j, aC, aD, aE int32
	var aF, aG, aH, aI int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k, r, y, A, D, I, K, O, T, V, Y, ad, af, ai, ap, ar
	_, _, _ = au, az, aD
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73492
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73493
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73494
	q = *(*int32)(unsafe.Add(a, _consts[73]))
	r = Fn1723(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73495
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	d = Fn15668(m, l2, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	v = Fn1708(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73498
	x = *(*int32)(unsafe.Add(a, _consts[75]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73499
	A = Fn1723(m, c, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	C = *(*int32)(unsafe.Add(a, _consts[76]))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73501
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	f = Fn15668(m, l2, F, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73502
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	H = *(*int32)(unsafe.Add(a, _consts[78]))
	I = Fn1723(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73503
	K = Fn1723(m, c, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	N = *(*int32)(unsafe.Add(a, _consts[76]))
	O = Fn1723(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73505
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	g = Fn15668(m, l2, Q, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	S = *(*int32)(unsafe.Add(a, _consts[80]))
	T = Fn1723(m, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73507
	V = Fn1723(m, c, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73508
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	X = *(*int32)(unsafe.Add(a, _consts[76]))
	Y = Fn1723(m, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73509
	aa = *(*int32)(unsafe.Add(a, _consts[81]))
	h = Fn15667(m, l2, aa, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ac = *(*int32)(unsafe.Add(a, _consts[82]))
	ad = Fn1723(m, c, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73511
	af = Fn1723(m, c, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73512
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, _consts[83]))
	ai = Fn1723(m, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73513
	ak = *(*int32)(unsafe.Add(a, _consts[71]))
	e = Fn15667(m, l2, ak, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73514
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	am = Fn1708(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73515
	ao = *(*int32)(unsafe.Add(a, _consts[84]))
	ap = Fn1723(m, c, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73516
	ar = Fn1723(m, c, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73517
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	at = *(*int32)(unsafe.Add(a, _consts[76]))
	au = Fn1723(m, c, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73518
	i = Fn18072(m, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ax == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73521
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ay = *(*int32)(unsafe.Add(a, _consts[85]))
	az = Fn1723(m, c, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73522
	aB = *(*int32)(unsafe.Add(a, _consts[86]))
	j = Fn15667(m, l2, aB, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73523
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	aD = Fn1723(m, c, j)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73524
	aF = Fn1573(m, c)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aH
		m.G0 = b + 32
		return aF
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, b, E, F, G, H, c, I, f, J, K, L, d, N, g int32
	var O, k, l, P, u, Q, v, h, R, S, T, n, U, i, V, o int32
	var p, W, w, x, X, y, q, z, Y, r, A, s, Z, aa, ab, ac int32
	var j, ad, ae, af, ag, B, ah, e, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar int32
	var t int64
	var as, at, au, av float64
	C = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 899125633613830
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	if l1 == C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209345
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+184))
	c = m.T0[H].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209347
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+228))
	d = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209348
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	g = Fn22911(m, 83102656)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if d == 0 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209351
	at = *(*float64)(unsafe.Add(a, uint32(d)+32))
	au = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_mul(base.F64_add(at, au), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209353
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto b
	}
	l = Fn7091(m, k, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209355
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l == 0 {
		goto b
	}
	u = Fn12188(m, l, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209357
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == v {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+228))
	n = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209358
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	i = Fn22911(m, 83102656)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209360
	av = *(*float64)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_mul(av, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = float64(0)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209362
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if o == 0 {
		goto b
	}
	p = Fn7094(m, o, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209364
	if p == w {
		goto b
	}
	x = Fn12188(m, p, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209366
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == y {
		goto b
	}
	z = Fn6602(m, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209368
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	if r == 0 {
		goto b
	}
	s = Fn6602(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209370
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+224))
	j = m.T0[ac].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+112))
	B = m.T0[ag].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209373
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	e = Fn6906(m, z, A, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209374
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209375
	Fn6911(m, e, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209376
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn6911(m, e, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 209377
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+120))
	m.T0[ao].(func(*base.Module, int32, int32))(m, l1, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn7172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, B, b, C, D, E, F, d, G, j, k, H, e, I, J, K int32
	var f, L, t, N, u, l, n, O, c, P, g, Q, o, v, R, p int32
	var w, q, S, T, U, V, h, W, X, Y, Z, x, aa, r, ab, y int32
	var z, ac, i, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq int32
	var s int64
	var ar, as, at, au, av float64
	_ = ae
	A = 0
	B = m.G0
	b = B - 64
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 879050956472326
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	if l1 == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+184))
	d = m.T0[F].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204673
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	k = Fn7141(m, j, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204674
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204676
	ar = *(*float64)(unsafe.Add(a, uint32(k)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+228))
	f = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204677
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(f)+40))
	if base.F64_eq(as, float64(2.2250738585072014e-308)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204679
	t = Fn6761(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204681
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l == 0 {
		goto b
	}
	n = Fn7138(m, l, u, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204683
	if n == 0 {
		goto b
	}
	c = Fn12188(m, n, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn22911(m, 83102656)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204685
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = ar
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204687
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	if o == 0 {
		goto b
	}
	v = Fn6602(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204689
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if p == 0 {
		goto b
	}
	q = Fn6602(m, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204691
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+224))
	h = m.T0[V].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204693
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+104))
	x = m.T0[Z].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204694
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	r = Fn6906(m, v, w, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204695
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	z = Fn6598(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204697
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if r == 0 {
		goto b
	}
	i = Fn6901(m, r, y, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204699
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 813174748086272
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	au = *(*float64)(unsafe.Add(a, uint32(c)+8))
	av = *(*float64)(unsafe.Add(a, uint32(c)+16))
	Fn6907(m, i, au, av)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204700
	Fn6911(m, i, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204701
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+120))
	m.T0[an].(func(*base.Module, int32, int32))(m, l1, i)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ap
	m.G0 = b + 64
	return
b:
	Fn22909(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn7200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, b, D, E, F, G, e, H, f, I, J, K, g, L, l int32
	var n, N, u, O, h, P, o, p, Q, i, R, S, T, q, U, v int32
	var w, V, d, W, r, x, X, s, y, j, Y, Z, aa, ab, k, ac int32
	var ad, ae, af, z, ag, c, ah, ai, A, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as int32
	var t int64
	var at, au, av, aw, ax float64
	B = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 881224209924102
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	if l1 == B {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205177
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+184))
	e = m.T0[G].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205179
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+228))
	g = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205180
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205181
	at = *(*float64)(unsafe.Add(a, uint32(g)+40))
	if base.F64_ne(at, float64(2.2250738585072014e-308)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205183
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l == 0 {
		goto b
	}
	n = Fn7183(m, l, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	u = Fn6761(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205186
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if n == 0 {
		goto b
	}
	h = Fn12188(m, n, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205188
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	if o == 0 {
		goto b
	}
	p = Fn7182(m, o, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205190
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+228))
	q = m.T0[T].(func(*base.Module, int32, int32) int32)(m, i, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205192
	if q == v {
		goto b
	}
	w = Fn6757(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205194
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if p == 0 {
		goto b
	}
	d = Fn12188(m, p, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205196
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if r == 0 {
		goto b
	}
	x = Fn6602(m, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205198
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if s == 0 {
		goto b
	}
	j = Fn6602(m, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205200
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+224))
	k = m.T0[ab].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205202
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+104))
	z = m.T0[af].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205203
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	c = Fn6906(m, x, y, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205204
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205205
	Fn6911(m, c, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205206
	if h == 0 {
		goto b
	}
	au = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205207
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	if d == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205208
	av = *(*float64)(unsafe.Add(a, uint32(d)+16))
	Fn6907(m, c, au, base.F64_add(av, float64(-15)))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205209
	aw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(d)+16))
	Fn6907(m, c, aw, base.F64_add(ax, float64(-15)))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205210
	Fn6911(m, c, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 205211
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+am<<3)+120))
	m.T0[ap].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ar
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn7447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, b, w, x, y, i, z, A, j, B, C, k, l, D, c int32
	var E, F, G, e, H, I, J, K, d, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, n, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, q, g, aq, ar, as, at, au, av int32
	var o, p, aw, f, ax, ay, az, h, aA, r, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL int32
	var s, t int64
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if l1 == u {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if base.B2i32(uint32(i+-5771) < 2064)&base.B2i32(uint32(i+-7641) < 4294965510)&base.B2i32(uint32(i+-7833) < 4294967128) != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if base.B2i32(uint32(j+-7835) < 210)&base.B2i32(uint32(j+-8039) < 4294967208)&base.B2i32(uint32(j+-8043) < 4294967294) == 0 {
		goto d
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188103
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if base.B2i32(uint32(k+-7835) < 210)&base.B2i32(uint32(k+-8039) < 4294967208)&base.B2i32(uint32(k+-8043) < 4294967294) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = l1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188105
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+100))
	e = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188106
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+104))
	d = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188107
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+124))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188108
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+124))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if W != Y {
		n = S
		goto k
	}
e:
	n = 1
k:
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188109
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+212))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188110
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+212))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n&base.B2i32(ai == ak) != 0 {
		goto g
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aK
	m.G0 = b + 32
	return
c:
	Fn22909(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188132
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(au+av<<3)+16))
	if base.B2i32(uint32(o+-5771) < 2064)&base.B2i32(uint32(o+-7641) < 4294965510)&base.B2i32(uint32(o+-7833) < 4294967128) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = l1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188134
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+224))
	h = m.T0[az].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188136
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if h == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(aB+aC<<3)+128))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, r)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188137
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH<<3)+148))
	m.T0[aI].(func(*base.Module, int32, int32))(m, f, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188112
	if l0 == q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188114
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+120))
	m.T0[as].(func(*base.Module, int32, int32))(m, g, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
i:
	l = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188104
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l == 0 {
		goto c
	}
	c = l
	goto j
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188111
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+148))
	m.T0[ao].(func(*base.Module, int32, int32))(m, c, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
f:
	if n == 0 {
		goto b
	}
	goto g
l:
	p = Fn25607(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188133
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if p == 0 {
		goto c
	}
	f = p
	goto m
}
func Fn7909(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, b, F, f, G, H, n, I, J, o, K, L, c, N, O int32
	var P, i, Q, s, R, S, T, U, V, j, d, W, X, e, Y, Z int32
	var g, t, aa, h, k, ab, ac, ad, ae, u, af, p, l, ag, ah, v int32
	var ai, aj, ak, w, al, x, y, am, an, z, ao, ap, A, aq, q, B int32
	var ar, as, r, C, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC float64
	_, _, _, _, _ = aj, am, ao, ar, at
	D = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	base.MemoryFill(m, b+28, D, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135004
	f = Fn22911(m, 82857784)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135005
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn7915(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135006
	n = Fn22911(m, 82646704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135007
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	Fn3419(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135008
	o = Fn22911(m, 82646704)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135009
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	Fn3419(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135011
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	c = Fn3477(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135012
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135013
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(O < P) == 0 {
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135014
	i = Fn3478(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135015
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	s = 0
	if i == s {
		j = s
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if 4294967293 < uint32(T+-5681) {
		j = i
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135016
	d = Fn22911(m, 82646704)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135017
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn3419(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135018
	e = Fn22911(m, 82646704)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	Fn3419(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135020
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135021
	g = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if g == t {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aa < 1 {
		goto e
	}
	h = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135022
	k = Fn3618(m, g, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135023
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+16))
	if ae&-2 == 750 {
		p = k
		goto j
	}
	u = Fn25607(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	p = u
j:
	az = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135024
	if base.F64_ge(az, float64(0)) != 0 {
		goto k
	}
	l = o
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aA = Fn7916(m, l, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135025
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aC = Fn7917(m, l, h, aB)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135026
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	v = Fn1980(m, aA)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135028
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	if d == 0 {
		goto b
	}
	aj = Fn3413(m, d, v)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	w = Fn1980(m, aC)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135031
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	if e != 0 {
		z = w
		goto g
	}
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
a:
	return 0
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ax
	m.G0 = b + 64
	return f
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135037
	if q == B {
		goto b
	}
	ar = Fn3413(m, q, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135039
	if r == C {
		goto b
	}
	at = Fn3413(m, r, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135013
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if av < aw {
		goto h
	}
	goto c
g:
	ao = Fn3413(m, e, z)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = h + 1
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if A < aq {
		h = A
		goto i
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135033
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	if d == x {
		goto b
	}
	y = 0
	am = Fn3413(m, d, y)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135035
	if e == 0 {
		goto b
	}
	z = y
	goto g
k:
	l = n
	goto l
}
func Fn8095(m *base.Module, l0 float64) int32 {
	a := m.M
	var B, C, b, D, E, F, G, H, q, I, J, d, K, L, N, O int32
	var P, Q, R, S, g, T, U, h, e, V, i, W, r, X, Y, j int32
	var c, Z, k, aa, ab, s, l, ac, ad, ae, af, t, n, ag, u, ah int32
	var ai, aj, ak, al, v, am, an, f, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, o, ay, az int32
	var w float64
	var x, y, z, p, A int64
	_ = B
	B = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	w = base.F64_abs(l0)
	if base.F64_eq(l0, float64(0)) != 0 {
		goto b
	}
	if base.F64_lt(w, float64(0.01)) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137335
	E = Fn7895(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = E
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ay
	m.G0 = b + 48
	return o
d:
	Fn22909(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if base.F64_lt(w, float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	p = base.I64_trunc_sat_f64_s(l0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = A
	if base.F64_eq(l0, base.F64_convert_i64_s(p)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137336
	G = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if G&1 != 0 {
		goto h
	}
	Fn4157(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137337
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	I = Fn25510(m, 82571160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = Fn22907(m, I, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137338
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	L = Fn1980(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = base.I32_div_s(d-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137339
	S = *(*int32)(unsafe.Add(a, _consts[89]))
	g = Fn2193(m, q, S, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	U = 0
	h = *(*int32)(unsafe.Add(a, _consts[90]))
	if h == U {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137350
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	t = h
j:
	n = Fn5061(m, t, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137352
	if n == u {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[91]))
	ai = Fn5020(m, n, ah)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		o = ai
		goto c
	}
a:
	return 0
e:
	if base.F64_gt(l0, float64(0)) != 0 {
		goto k
	}
	y = int64(-9223372036854775807 - 1)
l:
	if base.F64_ne(l0, l0) != 0 {
		goto m
	}
	z = y
n:
	p = z
	goto f
k:
	y = 9223372036854775807
	goto l
m:
	z = 0
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137353
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if ak&1 != 0 {
		goto o
	}
	Fn4157(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137354
	v = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	am = Fn25510(m, 82571160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = Fn22907(m, am, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137355
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	ap = Fn2076(m, p)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = base.I32_div_s(f-at, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(as+au))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137356
	av = *(*int32)(unsafe.Add(a, _consts[92]))
	aw = Fn2193(m, v, av, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = aw
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137340
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = Fn5114(m, 48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137341
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	i = Fn5127(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137342
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	r = Fn5133(m, e, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137343
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	Y = *(*int32)(unsafe.Add(a, _consts[93]))
	j = 0
	c = Fn5102(m, Y, j, r, j, -1, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137344
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	k = Fn5134(m, e, -536870869)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137345
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	Fn5103(m, e, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137346
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	l = Fn5124(m, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137347
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	Fn5103(m, k, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137348
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn5103(m, l, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137350
	if c == af {
		goto d
	}
	t = c
	goto j
}
func Fn8099(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 int32, l6 int32) {
	a := m.M
	var o, N, b, p, q, r, O, P, g, s, t, d, e, u, Q, h int32
	var R, v, S, T, w, U, x, y, V, i, W, z, j, X, A, B int32
	var Y, c, Z, aa, ab, ac, ad, f, ae, af, k, ag, C, ah, ai, D int32
	var aj, ak, al, am, an, E, ao, ap, aq, ar, as, at, au, F, av, aw int32
	var G, H, I, l, J, K, ax, n, ay, az int32
	var L, aA int64
	var aB, aC float64
	o = 0
	N = m.G0
	b = N - 208
	m.G0 = b
	p = -1
	q = o
	r = o
e:
	if p == 1 {
		d = q
		e = r
		goto f
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	g = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	s = 4
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = s
	t = b + s
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	d = O
	e = b + 180
f:
	if d != 0 {
		goto h
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183216
	u = Fn8141(m, b, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183217
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = u
	h = Fn13437(m, 10)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183218
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	v = Fn13422(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183220
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	if h != 0 {
		goto i
	}
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	az = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = az
	m.G0 = b + 208
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto j
a:
	aw = int32(m.ExcTag)
	aA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aw == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
h:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(au)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if d == 1 {
		goto c
	}
	Fn95(m, F, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
i:
	w = Fn13396(m, h, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183221
	y = Fn13358(m, w, l5, l5, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183223
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	if i != 0 {
		goto m
	}
	Fn22909(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
m:
	z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183224
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = z
	j = Fn12457(m, z, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183226
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	B = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = B
	if j != 0 {
		goto n
	}
	Fn22909(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
n:
	c = Fn12499(m, j, y, B, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 183227
	if c != 0 {
		goto o
	}
	Fn22909(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183228
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+152))
	f = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, l6)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183229
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	if f != 0 {
		goto p
	}
	Fn22909(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183230
	aB = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183231
	aC = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 183232
	k = Fn12063(m, base.F64_add(l3, base.F64_mul(aB, float64(-0.5))))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183233
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = k
	C = Fn12062(m, base.F64_add(base.F64_sub(l4, aC), float64(-2)))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183235
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = C
	if k != 0 {
		goto q
	}
	Fn22909(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
q:
	D = Fn12026(m, k, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 183236
	if l1 != 0 {
		goto r
	}
	Fn22909(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183237
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+192))
	E = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l1, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 183238
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+148))
	m.T0[as].(func(*base.Module, int32, int32))(m, c, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
k:
	G = int32(aA)
	m.G0 = b
	H = 4
	I = *(*int32)(unsafe.Add(a, uint32(G+H)))
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	J = b + H
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if K == 0 {
		goto d
	}
	if J == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if ax == J {
		goto s
	}
	n = 0
t:
	if n != 0 {
		goto u
	}
	Fn95(m, l, I)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	p = n
	q = I
	r = e
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	n = K
	goto t
}
func Fn8746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, D, b, E, f, g, F, h, G, u, i, H, v, I, J, K int32
	var L, j, N, c, O, k, P, Q, R, S, T, w, U, V, W, e int32
	var X, Y, Z, aa, x, ab, y, l, ac, d, n, ad, z, ae, af, o int32
	var p, ag, ah, ai, aj, ak, al, q, r, am, A, an, ao, B, ap, aq int32
	var ar, as, at, au, C, s, av, aw, ax int32
	t = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 363083650301956
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if l0 == t {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84538
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84539
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	g = Fn20799(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84541
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn19197(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84542
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84544
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if f == 0 {
		goto b
	}
	i = Fn15345(m, f, u, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84546
	if i == v {
		goto b
	}
	I = Fn15595(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	K = Fn20800(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 1 {
		s = 89438012
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84548
	j = Fn20803(m, l1, 1, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84550
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	c = Fn21029(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84551
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84552
	P = *(*int32)(unsafe.Add(a, _consts[2]))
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
	if k != 0 {
		goto g
	}
	w = 89438004
h:
	s = w
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = av
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	m.G0 = b + 32
	return aw
b:
	Fn22909(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	s = 89438008
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84553
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+104))
	e = m.T0[W].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84556
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+16))
	if uint32(aa+-1403) < 2 {
		y = e
		goto i
	}
	x = Fn25607(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	y = x
i:
	l = Fn19197(m, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84557
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84559
	n = Fn5754(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84560
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	z = *(*int32)(unsafe.Add(a, _consts[95]))
	if z&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = z | 1
	Fn8747(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84562
	af = 0
	o = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == af {
		goto b
	}
	p = Fn15345(m, o, n, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84564
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	ah = Fn15595(m, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84565
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if aj&1 != 0 {
		goto l
	}
	Fn9060(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84567
	al = 0
	q = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == al {
		goto b
	}
	r = Fn15345(m, q, n, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84569
	if r == A {
		goto b
	}
	an = Fn15595(m, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
k:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 84570
	if d == B {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84571
	ap = *(*int32)(unsafe.Add(a, _consts[99]))
	aq = Fn2169(m, d, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 84572
	as = *(*int32)(unsafe.Add(a, _consts[100]))
	at = Fn2169(m, d, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = k + base.B2i32(aq != 0) - base.B2i32(at != 0)
	if -1 < C {
		k = C
		goto e
	}
	goto c
g:
	w = 89438012
	goto h
}
func Fn8772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, I, b, J, K, L, N, O, P, c, v, Q, d, R, g, h int32
	var S, i, T, w, e, U, x, V, y, W, X, j, Y, z, k, Z int32
	var l, aa, f, ab, ac, ad, ae, n, o, af, ag, ah, p, q, ai, aj int32
	var A, B, C, ak, al, r, D, am, E, an, F, ao, ap, aq, ar, as int32
	var at, s, au, av, aw, G, ax, ay int32
	var t, H int64
	_ = ai
	u = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 359776525484038
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	if l1 == u {
		c = u
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if uint32(N+-1429) < 50 {
		c = l1
		goto c
	}
	O = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83769
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	v = Fn21034(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83770
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	d = Fn21028(m, l2, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83771
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83772
	h = Fn20799(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	i = Fn19197(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83775
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	if g == 0 {
		goto b
	}
	e = Fn15613(m, g, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83778
	if e == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83779
	V = *(*int32)(unsafe.Add(a, _consts[101]))
	y = Fn15667(m, e, V, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83780
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	X = *(*int32)(unsafe.Add(a, _consts[102]))
	j = Fn15667(m, e, X, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	z = 1
	k = Fn20803(m, d, z, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83783
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	l = Fn20804(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83785
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	f = Fn20805(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83786
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83787
	ac = Fn12493(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83788
	ae = 0
	n = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if n == ae {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83790
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	if o == 0 {
		goto b
	}
	af = Fn1736(m, o, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		A = 89441660
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83791
	ah = 0
	p = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if p == ah {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83793
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	if q == 0 {
		goto b
	}
	ai = Fn1736(m, q, j)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = 89441668
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83794
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	C = Fn13464(m, y)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83795
	al = *(*int32)(unsafe.Add(a, _consts[94]))
	if C != 0 {
		goto f
	}
	r = al
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	D = Fn12478(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83796
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	E = Fn5794(m, v, D, r, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83798
	if c == F {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+372))
	m.T0[aq].(func(*base.Module, int32, int32))(m, c, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 83799
	as = Fn8460(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = as
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ax
	m.G0 = b + 48
	return G
a:
	return 0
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
d:
	s = b + 24
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	H = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(s))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83800
	au = *(*int32)(unsafe.Add(a, _consts[105]))
	av = Fn8458(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = av
	goto h
f:
	r = C
	goto g
}
func Fn8836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, u, o, v, e, w, x, d, y, z, A, B, C int32
	var D, E, F, G, H, g, I, J, K, i, L, j, N, p, O, P int32
	var Q, R, S, c, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, k, ao, ap, aq, h, ar, as int32
	var at, l, au, n, av, q, aw, ax, ay, az, aA, f, aB, aC int32
	_, _, _, _, _, _, _, _ = P, W, Y, ab, ae, ag, aj, aw
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84205
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l2 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84206
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	u = *(*int32)(unsafe.Add(a, _consts[63]))
	o = Fn15667(m, l2, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84207
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	e = Fn5742(m, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84208
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	x = *(*int32)(unsafe.Add(a, _consts[106]))
	d = Fn15667(m, l2, x, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84209
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84210
	z = *(*int32)(unsafe.Add(a, _consts[107]))
	A = Fn1714(m, e, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84211
	C = *(*int32)(unsafe.Add(a, _consts[108]))
	D = Fn1714(m, e, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84212
	F = *(*int32)(unsafe.Add(a, _consts[109]))
	G = Fn1714(m, e, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84213
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn22911(m, 82569200)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84214
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1584(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84215
	K = *(*int32)(unsafe.Add(a, _consts[110]))
	i = Fn1572(m, g, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84217
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = Fn1572(m, i, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84219
	if j == p {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[111]))
	P = Fn1572(m, j, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84220
	R = Fn1573(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84230
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn8837(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84232
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	ap = Fn4242(m, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap < 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84233
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn22911(m, 82569200)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84234
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1584(m, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84235
	at = *(*int32)(unsafe.Add(a, _consts[112]))
	l = Fn1572(m, h, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	n = Fn1572(m, l, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84239
	if n == q {
		goto b
	}
	aw = Fn1586(m, n, 39)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84240
	ay = Fn1573(m, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = ay
	goto c
g:
	an = *(*int32)(unsafe.Add(a, _consts[113]))
	f = an
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84221
	c = Fn22911(m, 82569200)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84222
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84223
	V = *(*int32)(unsafe.Add(a, _consts[114]))
	W = Fn1723(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84224
	Y = Fn1723(m, c, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84225
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aa = *(*int32)(unsafe.Add(a, _consts[83]))
	ab = Fn1723(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84226
	ad = *(*int32)(unsafe.Add(a, _consts[115]))
	ae = Fn1723(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84227
	ag = Fn1723(m, c, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84228
	ai = *(*int32)(unsafe.Add(a, _consts[83]))
	aj = Fn1723(m, c, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84229
	al = Fn1573(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = al
	goto c
e:
	aA = *(*int32)(unsafe.Add(a, _consts[116]))
	f = aA
	goto c
}
func Fn8923(m *base.Module) {
	a := m.M
	var t, u, b, v, w, x, e, y, z, A, B, f, C, k, D, E int32
	var F, l, G, H, I, c, J, K, L, N, O, P, Q, d, g, R int32
	var S, T, n, U, V, W, X, Y, Z, aa, ab, ac, h, ad, ae, af int32
	var o, ag, ah, ai, i, aj, ak, al, am, p, an, ao, ap, aq, ar, as int32
	var at, au, av, j, aw, ax, ay, az, q, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, r, aJ, aK, aL, aM int32
	var s int64
	_, _ = t, aL
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 366665653026820
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = Fn25510(m, 82575928)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = Fn22907(m, w, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85372
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	A = Fn3469(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = A
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 85373
	f = Fn22911(m, 82889432)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85374
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = *(*int32)(unsafe.Add(a, _consts[119]))
	if k&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = k | 1
	Fn8923(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85375
	E = Fn25522(m, 82889432)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = Fn1569(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85376
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	H = Fn25510(m, 83183456)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = Fn22907(m, H, 8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85377
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	K = Fn15630(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = base.I32_div_s(c-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85378
	g = Fn22911(m, 83202184)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	S = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn15622(m, g, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85380
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	X = Fn15629(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85381
	h = Fn22911(m, 83202184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85382
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ae = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn15622(m, h, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85383
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	i = Fn22911(m, 83202184)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85384
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	al = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn15624(m, i, 1, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = base.I32_div_s(c-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85385
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aq = Fn15629(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = base.I32_div_s(c-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85386
	j = Fn22911(m, 83202184)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85387
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	ax = *(*int32)(unsafe.Add(a, _consts[122]))
	ay = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn15624(m, j, 1, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = base.I32_div_s(c-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85388
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	aD = Fn15631(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = base.I32_div_s(c-aH, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aG+aI))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85389
	r = Fn15228(m, l, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85390
	Fn9042(m, f, r)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		aL = 0
		*(*int32)(unsafe.Add(a, _consts[124])) = f
		aM = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aM
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8933(m *base.Module) {
	a := m.M
	var t, u, b, v, w, x, e, y, z, A, B, f, C, k, D, E int32
	var F, l, G, H, I, c, J, K, L, N, O, P, Q, d, g, R int32
	var S, T, n, U, V, W, X, Y, Z, aa, ab, ac, h, ad, ae, af int32
	var o, ag, ah, ai, i, aj, ak, al, am, p, an, ao, ap, aq, ar, as int32
	var at, au, av, j, aw, ax, ay, az, q, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, r, aJ, aK, aL, aM int32
	var s int64
	_, _ = t, aL
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 365377162838020
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = Fn25510(m, 82575928)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = Fn22907(m, w, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85072
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	A = Fn3469(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = A
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 85073
	f = Fn22911(m, 82889960)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85074
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = *(*int32)(unsafe.Add(a, _consts[126]))
	if k&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = k | 1
	Fn8933(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85075
	E = Fn25522(m, 82889960)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = Fn1569(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85076
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	H = Fn25510(m, 83183456)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = Fn22907(m, H, 8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85077
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	K = Fn15630(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = base.I32_div_s(c-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85078
	g = Fn22911(m, 83202184)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85079
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	S = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn15622(m, g, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85080
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	X = Fn15629(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85081
	h = Fn22911(m, 83202184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85082
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ae = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn15622(m, h, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85083
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	i = Fn22911(m, 83202184)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85084
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	al = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn15624(m, i, 1, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = base.I32_div_s(c-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85085
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aq = Fn15626(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = base.I32_div_s(c-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85086
	j = Fn22911(m, 83202184)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85087
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	ax = *(*int32)(unsafe.Add(a, _consts[128]))
	ay = *(*int32)(unsafe.Add(a, _consts[129]))
	Fn15624(m, j, 2, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = base.I32_div_s(c-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85088
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	aD = Fn15631(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = base.I32_div_s(c-aH, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aG+aI))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85089
	r = Fn15228(m, l, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85090
	Fn9042(m, f, r)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		aL = 0
		*(*int32)(unsafe.Add(a, _consts[130])) = f
		aM = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aM
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8938(m *base.Module) {
	a := m.M
	var t, u, b, v, w, x, e, y, z, A, B, f, C, k, D, E int32
	var F, l, G, H, I, c, J, K, L, N, O, P, Q, d, g, R int32
	var S, T, n, U, V, W, X, Y, Z, aa, ab, ac, h, ad, ae, af int32
	var o, ag, ah, ai, i, aj, ak, al, am, p, an, ao, ap, aq, ar, as int32
	var at, au, av, j, aw, ax, ay, az, q, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, r, aJ, aK, aL, aM int32
	var s int64
	_, _ = t, aL
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 365553256497156
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = Fn25510(m, 82575928)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = Fn22907(m, w, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85113
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	A = Fn3469(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = A
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 85114
	f = Fn22911(m, 82890224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85115
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = *(*int32)(unsafe.Add(a, _consts[132]))
	if k&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = k | 1
	Fn8938(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85116
	E = Fn25522(m, 82890224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = Fn1569(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85117
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	H = Fn25510(m, 83183456)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = Fn22907(m, H, 8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85118
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	K = Fn15630(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = base.I32_div_s(c-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85119
	g = Fn22911(m, 83202184)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	S = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn15622(m, g, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85121
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	X = Fn15629(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85122
	h = Fn22911(m, 83202184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85123
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ae = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn15622(m, h, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	i = Fn22911(m, 83202184)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85125
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	al = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn15624(m, i, 1, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = base.I32_div_s(c-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85126
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aq = Fn15626(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = base.I32_div_s(c-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85127
	j = Fn22911(m, 83202184)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	ax = *(*int32)(unsafe.Add(a, _consts[128]))
	ay = *(*int32)(unsafe.Add(a, _consts[133]))
	Fn15624(m, j, 2, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = base.I32_div_s(c-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	aD = Fn15631(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = base.I32_div_s(c-aH, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aG+aI))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85130
	r = Fn15228(m, l, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85131
	Fn9042(m, f, r)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		aL = 0
		*(*int32)(unsafe.Add(a, _consts[134])) = f
		aM = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aM
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8944(m *base.Module) {
	a := m.M
	var t, u, b, v, w, x, e, y, z, A, B, f, C, k, D, E int32
	var F, l, G, H, I, c, J, K, L, N, O, P, Q, d, g, R int32
	var S, T, n, U, V, W, X, Y, Z, aa, ab, ac, h, ad, ae, af int32
	var o, ag, ah, ai, i, aj, ak, al, am, p, an, ao, ap, aq, ar, as int32
	var at, au, av, j, aw, ax, ay, az, q, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, r, aJ, aK, aL, aM int32
	var s int64
	_, _ = t, aL
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 365145234604036
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = Fn25510(m, 82575928)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = Fn22907(m, w, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85018
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	A = Fn3469(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = A
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 85019
	f = Fn22911(m, 82890488)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85020
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = *(*int32)(unsafe.Add(a, _consts[136]))
	if k&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = k | 1
	Fn8944(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85021
	E = Fn25522(m, 82890488)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = Fn1569(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85022
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	H = Fn25510(m, 83183456)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = Fn22907(m, H, 8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85023
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	K = Fn15630(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = base.I32_div_s(c-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85024
	g = Fn22911(m, 83202184)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85025
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	S = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn15622(m, g, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85026
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	X = Fn15629(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85027
	h = Fn22911(m, 83202184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85028
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ae = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn15622(m, h, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85029
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	i = Fn22911(m, 83202184)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85030
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	al = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn15624(m, i, 1, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = base.I32_div_s(c-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85031
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aq = Fn15629(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = base.I32_div_s(c-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85032
	j = Fn22911(m, 83202184)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85033
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	ax = *(*int32)(unsafe.Add(a, _consts[137]))
	ay = *(*int32)(unsafe.Add(a, _consts[138]))
	Fn15624(m, j, 1, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = base.I32_div_s(c-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85034
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	aD = Fn15631(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = base.I32_div_s(c-aH, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aG+aI))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85035
	r = Fn15228(m, l, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 85036
	Fn9042(m, f, r)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		aL = 0
		*(*int32)(unsafe.Add(a, _consts[139])) = f
		aM = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aM
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, D, b, E, d, F, l, n, h, G, c, H, I, J, g, K int32
	var o, L, N, O, P, e, Q, p, R, S, q, r, T, U, V, W int32
	var s, X, i, Y, t, Z, u, aa, ab, v, ac, ad, w, ae, af, x int32
	var ag, ah, y, j, ai, aj, ak, z, al, A, am, an, f, ao, ap int32
	var k, B int64
	C = 0
	D = m.G0
	b = D - 64
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 20366734917638
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	if l2 == C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4743
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	d = Fn9009(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4744
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4745
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 12097
	if h == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if G != 3 {
		f = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4746
	c = Fn9010(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4747
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	I = Fn9022(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4748
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4749
	g = Fn21141(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4750
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4751
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	L = Fn21128(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4752
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	O = Fn21138(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn21141(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4755
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	R = Fn21131(m, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4756
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	r = Fn5754(m, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4757
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+128))
	s = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, r, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if s != 0 {
		f = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4758
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	i = Fn22911(m, 82752720)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4759
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	Z = 0
	u = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	aa = *(*int32)(unsafe.Add(a, _consts[141]))
	Fn5645(m, i, u, aa, Z, e, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4760
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4761
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	ac = Fn10548(m, d, i, 0, v, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = ac
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ao
	m.G0 = b + 64
	return f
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
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4769
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4770
	z = Fn21141(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4771
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4772
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	am = Fn9004(m, l0, d, z, A, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = am
	goto c
e:
	y = b + 20
	B = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(y))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4766
	j = Fn22911(m, 82591976)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4767
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn1610(m, j)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4768
	Fn22925(m, j)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4764
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4765
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	ag = Fn9004(m, l0, d, g, x, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = ag
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4762
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4763
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	ae = Fn9004(m, l0, d, e, w, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = ae
	goto c
}
func Fn9467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, D, b, E, k, F, v, G, w, H, x, I, c, J, l, n int32
	var K, L, y, N, O, P, o, Q, R, e, S, T, U, p, V, z int32
	var f, W, X, g, Y, h, Z, aa, ab, ac, ad, d, ae, af, ag, ah int32
	var i, q, ai, aj, j, r, ak, al, am, an, ao, s, A, ap, B, aq int32
	var t, ar, as, at, au, av int32
	var u int64
	_, _ = ai, ar
	C = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 472901669093382
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	if l5 == C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110107
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	k = Fn17999(m, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110108
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	v = Fn18016(m, l5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110110
	if l1 == 0 {
		goto b
	}
	w = Fn17649(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110111
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = Fn18271(m, l5, w)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110112
	c = Fn22911(m, 82919384)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110113
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = Fn22911(m, 82673568)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110114
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	Fn4057(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110115
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	o = Fn22911(m, 82646704)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110116
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	Fn3419(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = 0
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110118
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if l == e {
		goto b
	}
	p = Fn4071(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110120
	if p == z {
		goto b
	}
	f = Fn4085(m, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110121
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110122
	X = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if base.B2i32(X != 0) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110124
	g = Fn4097(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110126
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h != 0 {
		goto g
	}
	d = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110127
	ae = Fn17810(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		i = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110129
	if d == 0 {
		goto b
	}
	ag = Fn1703(m, d, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = ag
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110131
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if q == 0 {
		goto b
	}
	ai = Fn3413(m, q, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110132
	if j == r {
		s = r
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+16))
	if uint32(am+-1) < 2 {
		s = j
		goto d
	}
	an = Fn25607(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = an
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110133
	A = Fn9593(m, c, i, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110134
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	B = Fn9593(m, c, s, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110136
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	if t == 0 {
		goto b
	}
	ar = Fn4068(m, t, A, B)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110122
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if at != 0 {
		goto f
	}
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = au
	m.G0 = b + 48
	return c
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
a:
	return 0
g:
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+16))
	if uint32(ab+-1) < 2 {
		d = h
		goto c
	}
	ac = Fn25607(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
	goto c
}
func Fn9830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, z, b, A, n, j, B, C, D, E, c, F, o, G, H, I int32
	var J, d, K, k, L, p, N, O, P, Q, e, R, q, S, T, U int32
	var V, f, W, r, X, Y, Z, aa, ab, s, ac, ad, ae, af, g, ag int32
	var l, ah, t, ai, aj, ak, al, h, am, u, an, ao, ap, aq, i, ar int32
	var v, as, at, au, av, aw, ax, ay int32
	var w int64
	var az, x, aA float64
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 796467325304837
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == y {
		goto b
	}
	az = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	j = Fn9815(m, b, az)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185443
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185444
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+192))
	c = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l1, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 185445
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185446
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	o = Fn13819(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185447
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185448
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+192))
	d = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185449
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	k = Fn12395(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185451
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == 0 {
		goto b
	}
	p = Fn12321(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185453
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if d == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+192))
	e = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185454
	q = Fn12062(m, float64(-15))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185456
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	if e == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+192))
	f = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185458
	if f == r {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+120))
	m.T0[Z].(func(*base.Module, int32, int32))(m, f, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185459
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+30)))
	if base.B2i32(ab == 61) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185460
	s = Fn13819(m, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185461
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+192))
	g = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185462
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	l = Fn12395(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185464
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if l == 0 {
		goto b
	}
	t = Fn12321(m, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185466
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if g == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+192))
	h = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185467
	u = Fn12062(m, float64(-13))
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185469
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	if h == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+192))
	i = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, u)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185471
	if i == v {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(as+at<<3)+120))
	m.T0[au].(func(*base.Module, int32, int32))(m, i, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 185472
	x = float64(0)
	aA = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn13823(m, l2, c, x, aA, x, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ax
	m.G0 = b + 48
	return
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
a:
	return
}
func Fn10796(m *base.Module) {
	a := m.M
	var H, I, b, J, s, K, c, k, l, L, N, t, u, O, v, P int32
	var w, x, Q, y, R, e, S, z, T, U, n, V, d, W, A, X int32
	var f, Y, B, Z, aa, C, D, ab, o, ac, ad, ae, p, af, g, ag int32
	var E, ah, q, ai, aj, ak, h, al, am, r, an, i, ao, F, ap, aq int32
	var ar, as, G, at, au, av, aw int32
	var j int64
	_, _ = H, av
	H = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 419936132399112
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	if s&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = s | 1
	Fn10796(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97775
	c = 0
	k = 1
	l = Fn5108(m, c, c, c, c, c, k, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn5109(m, l, 58, 59)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97777
	t = 1
	u = Fn5111(m, l, t, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97778
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	v = Fn5121(m, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97779
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = 1
	x = Fn5110(m, w, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97780
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = Fn5113(m, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97781
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	e = Fn5112(m, v, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97782
	T = *(*int32)(unsafe.Add(a, _consts[143]))
	U = *(*int32)(unsafe.Add(a, _consts[144]))
	n = Fn5117(m, T, U, 1, 2, z, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97783
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	d = Fn5126(m, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97784
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = Fn5133(m, n, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97785
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	f = Fn5127(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97786
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	B = Fn5133(m, A, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97787
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	aa = *(*int32)(unsafe.Add(a, _consts[145]))
	C = -1
	D = Fn5102(m, aa, 0, B, 3, C, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	o = Fn5134(m, e, -536870869)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	Fn5103(m, e, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 97790
	Fn5103(m, n, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97791
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	p = Fn5114(m, 58)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97792
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	g = Fn5126(m, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97793
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	E = Fn5133(m, p, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97794
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	q = Fn5141(m, E, -536870849)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97795
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	Fn5103(m, d, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97796
	Fn5103(m, o, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97797
	al = *(*int32)(unsafe.Add(a, _consts[146]))
	am = *(*int32)(unsafe.Add(a, _consts[147]))
	r = Fn5117(m, al, am, 1, 2, h, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97798
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	i = Fn5126(m, 3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	F = Fn5133(m, r, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97800
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	Fn5103(m, p, F)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 97801
	Fn5103(m, g, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97802
	Fn5103(m, q, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97803
	Fn5103(m, r, i)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97804
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn5103(m, i, g)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		av = 0
		*(*int32)(unsafe.Add(a, _consts[148])) = D
		aw = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aw
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn11380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, u, b, v, i, w, d, c, x, j, y, k, z, A, l, B int32
	var C, n, D, E, F, f, G, e, H, I, J, g, K, L, N, o int32
	var O, P, Q, R, p, S, T, U, V, W, X, Y, Z, q, aa, ab int32
	var r, ac, h, ad, ae, af int32
	var s int64
	_ = L
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 546684912271364
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	i = Fn21101(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 0 {
		h = t
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127286
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127287
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	c = Fn1702(m, l3, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 99 < c {
		goto m
	}
	switch c + -68 {
	case 0:
		goto g
	case 1, 2, 3:
		goto d
	case 4:
		goto h
	default:
	}
	switch c + -83 {
	case 0:
		goto i
	case 1, 2, 3:
		goto d
	case 4:
		goto j
	default:
	}
	if c == 77 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127304
	f = Fn22911(m, 82573472)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127305
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	e = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127306
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127307
	J = *(*int32)(unsafe.Add(a, _consts[149]))
	g = Fn1572(m, e, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127309
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	L = Fn1572(m, g, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127310
	o = Fn1573(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127311
	Fn1605(m, f, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127312
	Fn22925(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22930(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return h
a:
	return 0
e:
	h = 1
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127290
	T = Fn1709(m, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 2 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127291
	V = Fn1702(m, l3, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 105 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127292
	X = Fn1702(m, l3, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 73 {
		goto l
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127293
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127294
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z <= 2 {
		goto c
	}
	q = (l1 + 15) & -4
	aa = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aa + d
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127313
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127314
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R <= 0 {
		goto c
	}
	p = (l1 + 15) & -4
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = S + d
	goto e
j:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127300
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127301
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C <= 0 {
		goto c
	}
	n = (l1 + 15) & -4
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127302
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127303
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	E = Fn10776(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E*d + D
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127298
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127299
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A <= 3 {
		goto c
	}
	l = (l1 + 15) & -4
	B = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B + d
	goto e
o:
	if c != 109 {
		goto d
	}
	goto k
h:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127288
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127289
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	j = 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y <= j {
		goto c
	}
	k = (l1 + 15) & -4
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z + d
	h = j
	goto f
m:
	switch c + -100 {
	case 0:
		goto g
	case 1, 2, 3:
		goto d
	case 4:
		goto h
	default:
	}
	switch c + -115 {
	case 0:
		goto i
	case 1, 2, 3:
		goto d
	case 4:
		goto j
	default:
		goto o
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127295
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab <= 0 {
		goto c
	}
	r = (l1 + 15) & -4
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127297
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + d*30
	goto e
}
func Fn12035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, b, z, f, A, B, C, D, E, c, F, G, H, I, J int32
	var K, L, N, O, h, P, Q, R, S, p, T, d, i, U, V, W int32
	var X, Y, j, q, Z, aa, ab, k, ac, ad, ae, af, ag, ah, e, ai int32
	var aj, ak, al, am, an, ao, ap, n, aq, g, ar, as, at, au, av, r int32
	var aw, s, ax, o, ay, t, u, az, l, v, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI int32
	var w int64
	_ = aA
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 409404872589317
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	f = Fn22911(m, 82646704)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95323
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn3419(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95324
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95325
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+224))
	c = m.T0[E].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95326
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95327
	G = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95328
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+104))
	h = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95330
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if uint32(S+-3065) < 2 {
		d = h
		goto g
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
	d = p
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95332
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+116))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 2 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95334
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto b
	}
	q = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+100))
	k = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, j, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95335
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		e = q
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+16))
	if uint32(af+-1) < 2 {
		e = k
		goto d
	}
	ag = Fn25607(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = ag
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95336
	ai = *(*int32)(unsafe.Add(a, _consts[150]))
	aj = Fn1714(m, ai, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95337
	al = *(*int32)(unsafe.Add(a, _consts[151]))
	am = Fn1714(m, al, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95339
	if e == 0 {
		goto b
	}
	ao = Fn1714(m, e, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95340
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	n = Fn22911(m, 83447408)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95342
	if g == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+116))
	au = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95344
	r = Fn3496(m, g, 1, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95345
	Fn21319(m, n, r, s)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = n
j:
	if l == 0 {
		goto c
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95349
	if f == v {
		goto b
	}
	aA = Fn3413(m, f, l)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95327
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)+108))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto f
	}
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aH
	m.G0 = b + 48
	return f
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95346
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = Fn22911(m, 83447408)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95347
	Fn21319(m, o, t, u)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = o
	goto j
}
func Fn12251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, ah, b, ai, g, aj, ak, al, k, am, B, an, C, D, p, E int32
	var F, G, H, c, ao, ap, q, aq, ar, l, as, I, at, J, K, r int32
	var L, N, O, P, d, au, av, s, Q, R, t, aw, S, T, u, ax int32
	var U, V, W, v, e, ay, X, w, Y, Z, aa, x, ab, ac, ad, y int32
	var ae, af, n, az, aA, aB int32
	var z, aC, aD, A, f, o, aE, aF, h, aG, i, aH, j float64
	ag = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 3737
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	if l1 == ag {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3738
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3739
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	k = Fn22907(m, 82492040, 3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = float64(0.00390625)
	*(*float64)(unsafe.Add(a, uint32(b+48))) = base.F64_mul(base.F64_convert_i32_s(al), z)
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_mul(base.F64_convert_i32_s(ak), z)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_mul(base.F64_convert_i32_s(aj), z)
	B = b + 32
	an = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(an-16)+12)) = B
	if C < 1 {
		goto f
	}
	D = B
	p = (k + 19) & -8
	E = C
g:
	F = (D + 7) & -8
	aC = *(*float64)(unsafe.Add(a, uint32(F)))
	*(*float64)(unsafe.Add(a, uint32(p))) = aC
	G = 8
	H = E + -1
	if H != 0 {
		D = F + G
		p = p + G
		E = H
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3740
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = Fn12252(m, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3741
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3742
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap <= 0 {
		goto b
	}
	q = (c + 19) & -8
	aD = *(*float64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3743
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq <= 1 {
		goto b
	}
	A = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3744
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar <= 2 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(q)+16))
	if base.F64_gt(A, float64(40)) == 0 {
		goto e
	}
	if base.F64_lt(A, float64(60)) == 0 {
		goto e
	}
	if base.F64_gt(f, float64(50)) == 0 {
		goto h
	}
	o = base.F64_add(f, float64(-50))
d:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 3745
	l = Fn22907(m, 82492040, 3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = 16
	*(*float64)(unsafe.Add(a, uint32(b+I))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(b))) = aD
	at = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(at-I)+12)) = b
	if J < 1 {
		goto i
	}
	K = b
	r = (l + 19) & -8
	L = J
j:
	N = (K + 7) & -8
	aE = *(*float64)(unsafe.Add(a, uint32(N)))
	*(*float64)(unsafe.Add(a, uint32(r))) = aE
	O = 8
	P = L + -1
	if P != 0 {
		K = N + O
		r = r + O
		L = P
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3746
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	d = Fn12253(m, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3747
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3749
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av <= 0 {
		goto b
	}
	s = (d + 19) & -8
	aF = *(*float64)(unsafe.Add(a, uint32(s)))
	h = base.F64_mul(aF, float64(255))
	if base.F64_lt(base.F64_abs(h), float64(2.147483648e+09)) == 0 {
		goto k
	}
	t = base.I32_trunc_sat_f64_s(h)
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3751
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aw <= 1 {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(s)+8))
	i = base.F64_mul(aG, float64(255))
	if base.F64_lt(base.F64_abs(i), float64(2.147483648e+09)) == 0 {
		goto m
	}
	u = base.I32_trunc_sat_f64_s(i)
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3752
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax <= 2 {
		goto b
	}
	aH = *(*float64)(unsafe.Add(a, uint32(s)+16))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	j = base.F64_mul(aH, float64(255))
	if base.F64_lt(base.F64_abs(j), float64(2.147483648e+09)) == U {
		goto o
	}
	v = base.I32_trunc_sat_f64_s(j)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3754
	e = Fn22911(m, 83047504)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3755
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	X = 0
	if X < t {
		goto q
	}
	w = X
r:
	Y = 255
	if w < Y {
		goto s
	}
	Z = Y
t:
	aa = 0
	if aa < u {
		goto u
	}
	x = aa
v:
	ab = 255
	if x < ab {
		goto w
	}
	ac = ab
x:
	ad = 0
	if ad < v {
		goto y
	}
	y = ad
z:
	ae = 255
	if y < ae {
		goto A
	}
	af = ae
B:
	n = 255
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af & n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac & n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z & n
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, _consts[0])) = az
	m.G0 = b + 80
	return e
b:
	Fn22930(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	o = base.F64_sub(float64(100), f)
	goto d
h:
	if base.F64_lt(f, float64(50)) == 0 {
		o = f
		goto d
	}
	o = base.F64_add(f, float64(50))
	goto d
k:
	if base.F64_gt(h, float64(0)) != 0 {
		goto C
	}
	Q = -2147483648
D:
	if base.F64_ne(h, h) != 0 {
		goto E
	}
	R = Q
F:
	t = R
	goto l
C:
	Q = 2147483647
	goto D
E:
	R = 0
	goto F
m:
	if base.F64_gt(i, float64(0)) != 0 {
		goto G
	}
	S = -2147483648
H:
	if base.F64_ne(i, i) != 0 {
		goto I
	}
	T = S
J:
	u = T
	goto n
G:
	S = 2147483647
	goto H
I:
	T = 0
	goto J
o:
	if base.F64_gt(j, float64(0)) != 0 {
		goto K
	}
	V = -2147483648
L:
	if base.F64_ne(j, j) != 0 {
		goto M
	}
	W = V
N:
	v = W
	goto p
K:
	V = 2147483647
	goto L
M:
	W = 0
	goto N
q:
	w = t
	goto r
s:
	Z = w
	goto t
u:
	x = u
	goto v
w:
	ac = x
	goto x
y:
	y = v
	goto z
A:
	af = y
	goto B
}
func Fn12563(m *base.Module, l0 int32) {
	a := m.M
	var L, N, b, O, d, P, r, Q, l, R, s, S, n, T, e, U int32
	var V, g, W, h, t, X, u, c, o, Y, Z, aa, i, p, v, ab int32
	var ac, ad, w, x, ae, y, z, A, af, j, q, ag, ah, ai, B, aj int32
	var C, D, ak, al, am, an, f, ao, k, ap, aq, ar, as, E, at, F int32
	var G, au, av, aw, ax, ay int32
	var H int64
	var I, az, J, K float64
	_, _ = al, av
	L = 0
	N = m.G0
	b = N - 48
	m.G0 = b
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 694642240651269
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	d = Fn12560(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161735
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	I = Fn12562(m, d, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161736
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	l = Fn22911(m, 82673568)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161737
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	Fn4059(m, l, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	n = Fn4071(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161740
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if n == 0 {
		goto b
	}
	e = Fn4085(m, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161741
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161742
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if base.B2i32(V != 0) == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161744
	g = Fn4097(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161746
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	u = X << 3
	c = *(*int32)(unsafe.Add(a, uint32(t+u)+16))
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
		i = h
		p = t
		v = u
		goto h
	}
c:
	o = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	i = o
	p = aa
	v = Z << 3
h:
	ab = *(*int32)(unsafe.Add(a, uint32(p+v)+16))
	if uint32(ab+-1863) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161747
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(p+ac<<3)+16))
	if uint32(ad+-1863) < 4294967294 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161749
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	z = w
	A = i
j:
	az = Fn12562(m, A, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = base.F64_sub(I, az)
	if base.F64_eq(J, float64(0)) != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161752
	if j == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+16))
	if 4294967293 < uint32(ai+-6497) {
		C = j
		goto k
	}
	B = Fn25607(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	C = B
k:
	D = Fn12555(m, C, J)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161754
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if q == 0 {
		goto b
	}
	al = Fn4068(m, q, i, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161742
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if an != 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161755
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ao != 1 {
		goto e
	}
	K = base.F64_mul(base.F64_sub(float64(10), I), float64(0.5))
	if base.F64_gt(K, float64(0)) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161757
	k = Fn4067(m, f, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+16))
	if 4294967293 < uint32(as+-6497) {
		F = k
		goto l
	}
	E = Fn25607(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	F = E
l:
	G = Fn12555(m, F, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161761
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	av = Fn4068(m, f, d, G)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ax
	m.G0 = b + 48
	return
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
a:
	return
i:
	x = Fn25607(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 161749
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	if x == 0 {
		goto b
	}
	z = y
	A = x
	goto j
}
func Fn13012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, b, E, F, G, H, e, I, J, K, L, N, f, O, P int32
	var Q, g, c, R, h, S, T, U, V, W, p, X, Y, Z, aa, ab int32
	var ac, d, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, q, au, r, i, av, j, k, s, t, u, aw, v, ax int32
	var ay, az, aA, aB, aC, aD, aE, w, l, aF, x, y, z, aG, aH, aI int32
	var A, aJ, aK, aL, aM, aN, n, aO, o, aP, B, aQ, aR, aS, aT int32
	C = 0
	D = m.G0
	b = D - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	if l1 == C {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if base.B2i32(uint32(H+-3847) < 2) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 101459
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-3847) < 2 {
		f = l1
		goto e
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 101461
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	if e == 0 {
		goto b
	}
	O = Fn12026(m, e, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = O
f:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 101462
	c = Fn22911(m, 83080312)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	p = 2048
	X = base.I32_div_s(c-W, p)
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = base.I32_div_s(c-Z, p)
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 101465
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ab = Fn25510(m, 82583664)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = Fn22907(m, ab, 8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn25522(m, 83043088)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn25522(m, 83043368)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn25522(m, 83043512)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn25522(m, 83052328)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn25522(m, 83117688)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn25522(m, 83045880)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn25522(m, 83039216)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn25522(m, 83041896)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = as
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ao
	q = 16
	*(*int32)(unsafe.Add(a, uint32(b+q))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	au = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = au - q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	if r < 1 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = (d + 15) & -4
	k = av
	s = r
h:
	t = 4
	u = k + t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	v = s + -1
	if v != 0 {
		j = j + t
		k = u
		s = v
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 101466
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	ax = Fn21113(m, l1, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto i
	}
	if l1 == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+16))
	if base.B2i32(uint32(aB+-4677) < 2) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 101467
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)+16))
	if base.B2i32(uint32(aE+-4677) < 2) == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 101469
	y = w
	z = l1
k:
	aG = Fn12115(m, z, y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = aG
l:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	aM = base.I32_div_s(c-aL, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aK+aM))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = aN
	m.G0 = b + 64
	return c
b:
	Fn22909(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Q
	goto f
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 101470
	n = Fn22911(m, 82591976)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 101471
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 101472
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	o = Fn1944(m, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 101474
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	if o == 0 {
		goto b
	}
	B = Fn1942(m, o)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 101475
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	Fn1605(m, n, B)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 101476
	Fn22925(m, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = aI
	goto l
j:
	l = Fn25607(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 101469
	if l == 0 {
		goto b
	}
	y = x
	z = l
	goto k
}
func Fn13228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, B, b, C, g, D, E, F, c, G, H, q, r, I, d, J int32
	var K, L, h, N, i, O, s, P, Q, t, R, S, T, u, U, V int32
	var W, v, e, X, Y, Z, j, aa, k, ab, w, ac, ad, x, ae, af int32
	var ag, l, f, ah, ai, aj, n, ak, o, al, y, am, an, z, ao, ap int32
	var aq, ar, as, A, at, au, av, aw, ax int32
	_, _, _, _, _, _, _ = P, S, ac, af, am, ap, ar
	p = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 460171386028036
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == p {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[152]))
	E = Fn1714(m, g, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 107143
	c = Fn22911(m, 82569200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107144
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn1584(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107145
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = Fn13236(m, b, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107146
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	d = Fn22911(m, 82569200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107147
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107148
	L = *(*int32)(unsafe.Add(a, _consts[153]))
	h = Fn1572(m, d, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107150
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107152
	if i == s {
		goto b
	}
	P = Fn1586(m, i, 59)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107153
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	t = Fn1573(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107154
	S = Fn1723(m, c, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107155
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	U = *(*int32)(unsafe.Add(a, _consts[154]))
	V = Fn1714(m, U, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107156
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	e = Fn22911(m, 82569200)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107157
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107158
	Z = *(*int32)(unsafe.Add(a, _consts[155]))
	j = Fn1572(m, e, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	k = Fn1572(m, j, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107162
	if k == w {
		goto b
	}
	ac = Fn1586(m, k, 59)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107163
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	x = Fn1573(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107164
	af = Fn1723(m, c, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107165
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	f = Fn22911(m, 82569200)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107166
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107167
	aj = *(*int32)(unsafe.Add(a, _consts[156]))
	n = Fn1572(m, f, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	o = Fn1572(m, n, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107171
	if o == y {
		goto b
	}
	am = Fn1586(m, o, 59)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107172
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	z = Fn1573(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107173
	ap = Fn1723(m, c, z)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	if l2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107174
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ar = Fn1723(m, c, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107175
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	A = Fn1573(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 107176
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 107177
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	au = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn13211(m, l1, au, A)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aw
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn13562(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var A, B, b, C, D, E, h, F, f, G, H, r, i, I, c, J int32
	var K, g, l, L, n, N, O, d, P, Q, s, t, R, u, e, S int32
	var j, T, U, v, V, k, W, o, X, p, Y, w, x, Z, y, aa int32
	var ab, ac, q, ad, ae, af int32
	var z int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as float64
	_ = A
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, _consts[158]))
	if D != E {
		goto d
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137526
	h = Fn22911(m, 83102656)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137527
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137528
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if G <= 5 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137529
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H <= 6 {
		goto b
	}
	r = (f + 19) & -8
	ag = *(*float64)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ah = *(*float64)(unsafe.Add(a, uint32(r)+48))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ag
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137531
	i = Fn13563(m, h, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137532
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137533
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J <= 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137534
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K <= 4 {
		goto b
	}
	g = (c + 19) & -8
	ai = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137535
	aj = *(*float64)(unsafe.Add(a, uint32(g)+32))
	l = Fn22911(m, 83107800)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137536
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn22907(m, 82492040, 7)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137537
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= 0 {
		goto b
	}
	d = (n + 19) & -8
	ak = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_mul(l3, ak)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137538
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= 1 {
		goto b
	}
	al = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_mul(l3, al)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137539
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= 2 {
		goto b
	}
	am = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(l2, am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aj
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137540
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if i == s {
		goto c
	}
	an = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = an
	ao = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137541
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn13557(m, l, n, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = l
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 32
	return y
f:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 137552
	q = Fn22911(m, 82591976)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137553
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Fn1610(m, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137554
	Fn22925(m, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22930(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137542
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == u {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137543
	j = Fn22911(m, 83102656)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137544
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U <= 0 {
		goto b
	}
	v = (e + 19) & -8
	ap = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137545
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V <= 1 {
		goto b
	}
	aq = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = ap
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137547
	k = Fn13563(m, j, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137548
	o = Fn22911(m, 83107800)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137549
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = Fn22907(m, 82492040, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137550
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if k == 0 {
		goto c
	}
	w = (p + 19) & -8
	ar = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(w))) = ar
	as = *(*float64)(unsafe.Add(a, uint32(k)+16))
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 137551
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Fn13557(m, o, p, x)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		y = o
		goto e
	}
a:
	return 0
}
func Fn14033(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, K, b, q, r, s, t, u, v, j, w, x, L, y, z, N int32
	var O, A, B, C, c, d, e, h, f, k, P, i, Q, R, S, T int32
	var U, V, W, D, X, E, Y, l, Z, aa, n, ab, ac, F, ad, ae int32
	var af, G, H, o, I, J, ag, p, ah, ai, aj, ak, al int32
	var am int64
	g = 0
	K = m.G0
	b = K - 224
	m.G0 = b
	q = b + 196
	r = b + 204
	s = b + 200
	t = -1
	u = g
	v = g
	j = g
	w = g
	x = g
c:
	if t == 1 {
		c = u
		d = v
		e = j
		h = w
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 101665
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	z = *(*int32)(unsafe.Add(a, _consts[159]))
	if z&1 != 0 {
		A = y
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = z | 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = s
	Fn14035(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+188))
	A = O
e:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 16
	B = b + 16
	C = b + 12
	if C == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	c = q
	d = s
	e = b + 188
	h = 0
	f = r
d:
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 101666
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	k = Fn22911(m, 83128704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 101667
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	i = Fn22911(m, 83126656)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = base.I32_div_s(i-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 101669
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn14036(m, k, l0, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	F = k
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 224
	return F
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto i
a:
	af = int32(m.ExcTag)
	am = int64(m.ExcVals[0])
	m.ExcPending = 0
	if af == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn95(m, D, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(W)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if h != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	X = 0
	E = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 101670
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn13983(m, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 101671
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	l = Fn22911(m, 83130152)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 101672
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn21080(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 101673
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	n = Fn22911(m, 83128704)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 101674
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn14036(m, n, l0, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	F = n
	goto h
k:
	G = int32(am)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	I = b + 12
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if J == 0 {
		goto b
	}
	if I == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if ag == I {
		goto n
	}
	p = 0
o:
	if p != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(b)+220))
		ai = *(*int32)(unsafe.Add(a, uint32(b)+216))
		aj = *(*int32)(unsafe.Add(a, uint32(b)+212))
		ak = *(*int32)(unsafe.Add(a, uint32(b)+208))
		t = p
		u = aj
		v = ah
		j = ak
		w = H
		x = ai
		goto c
	}
	Fn95(m, o, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p = J
	goto o
}
func Fn14045(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, K, b, q, r, s, t, u, v, i, w, x, L, y, z, N int32
	var O, A, B, C, c, d, e, h, f, j, P, k, Q, R, S, T int32
	var D, U, E, V, l, W, X, n, Y, Z, F, aa, ab, ac, G, H int32
	var o, I, J, ad, p, ae, af, ag, ah, ai int32
	var aj int64
	g = 0
	K = m.G0
	b = K - 224
	m.G0 = b
	q = b + 196
	r = b + 204
	s = b + 200
	t = -1
	u = g
	v = g
	i = g
	w = g
	x = g
c:
	if t == 1 {
		c = u
		d = v
		e = i
		h = w
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 101655
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	z = *(*int32)(unsafe.Add(a, _consts[159]))
	if z&1 != 0 {
		A = y
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = z | 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = s
	Fn14035(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+188))
	A = O
e:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 16
	B = b + 16
	C = b + 12
	if C == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	c = q
	d = s
	e = b + 188
	h = 0
	f = r
d:
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 101656
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	j = Fn22911(m, 83128704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 101657
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	k = Fn22911(m, 83126920)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 101658
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn14016(m, k, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 101659
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn14036(m, j, l0, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	F = j
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 224
	return F
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto i
a:
	ac = int32(m.ExcTag)
	aj = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ac == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn95(m, D, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
g:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(T)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if h != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	U = 0
	E = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 101660
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn13983(m, E)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 101661
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	l = Fn22911(m, 83129896)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 101662
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn21080(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 101663
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	n = Fn22911(m, 83128704)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 101664
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn14036(m, n, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	F = n
	goto h
k:
	G = int32(aj)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	I = b + 12
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if J == 0 {
		goto b
	}
	if I == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if ad == I {
		goto n
	}
	p = 0
o:
	if p != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+220))
		af = *(*int32)(unsafe.Add(a, uint32(b)+216))
		ag = *(*int32)(unsafe.Add(a, uint32(b)+212))
		ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
		t = p
		u = ag
		v = ae
		i = ah
		w = H
		x = af
		goto c
	}
	Fn95(m, o, H)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p = J
	goto o
}
func Fn14055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, L, b, s, t, u, v, w, N, j, O, P, x, y, d, c int32
	var e, Q, R, S, T, U, V, W, X, Y, Z, z, aa, A, k, ab int32
	var B, f, ac, ad, ae, l, af, ag, ah, ai, C, D, aj, ak, al, am int32
	var n, an, g, ao, ap, aq, ar, E, as, h, at, au, av, o, aw, ax int32
	var ay, az, F, G, aA, aB, aC, aD, aE, p, aF, aG, aH, H, I, q int32
	var J, aI, r, aJ int32
	var K, aK int64
	_, _, _ = N, ah, ay
	i = 0
	L = m.G0
	b = L - 208
	m.G0 = b
	s = l0 + 8
	t = -1
	u = i
	v = i
	w = i
f:
	if t == 1 {
		d = u
		c = v
		e = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 5
	N = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if O != 0 {
		p = j
		goto c
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(P)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		p = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 4
	y = b + 4
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	d = 0
	c = x
	e = b + 176
g:
	if d != 0 {
		goto i
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101675
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+100))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = base.I32_div_s(l0-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	p = aE
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.G0 = b + 208
	return aF
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto k
b:
	goto l
a:
	aH = int32(m.ExcTag)
	aK = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aH == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return 0
o:
	Fn95(m, z, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if d != 1 {
		goto o
	}
	aa = 0
	A = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101676
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A
	k = Fn1696(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101677
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = B
	f = Fn22911(m, 82569200)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101678
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	Fn1584(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101679
	ae = *(*int32)(unsafe.Add(a, _consts[161]))
	l = Fn1572(m, f, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101681
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	if l != 0 {
		goto p
	}
	Fn22909(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
p:
	ah = Fn1572(m, l, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101682
	D = Fn1573(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101684
	if k != 0 {
		goto q
	}
	Fn22909(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
q:
	Fn1794(m, k, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if am == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101685
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	n = Fn1696(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101687
	if g != 0 {
		goto r
	}
	Fn22909(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101696
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	Fn13983(m, A)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
r:
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+128))
	E = m.T0[ar].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101688
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = E
	h = Fn22911(m, 82569200)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101689
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	Fn1584(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101690
	av = *(*int32)(unsafe.Add(a, _consts[162]))
	o = Fn1572(m, h, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101692
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	if o != 0 {
		goto s
	}
	Fn22909(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
s:
	ay = Fn1572(m, o, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101693
	G = Fn1573(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 101695
	if n != 0 {
		goto t
	}
	Fn22909(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
t:
	Fn1794(m, n, G)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
m:
	H = int32(aK)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if J == 0 {
		goto e
	}
	if b == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if aI == b {
		goto u
	}
	r = 0
v:
	if r != 0 {
		goto w
	}
	Fn95(m, q, I)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = r
	u = I
	v = c
	w = e
	goto f
e:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	r = J
	goto v
}
func Fn14177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, b, H, e, f, c, I, J, K, t, L, g, h, N, u int32
	var O, P, Q, R, S, v, T, i, j, U, w, V, W, X, Y, x int32
	var Z, k, l, aa, y, ab, ac, ad, ae, z, af, n, o, ag, A, ah int32
	var ai, aj, ak, B, al, p, q, am, C, an, ao, ap, aq, D, ar, r int32
	var s, as, E, at, au, d, av, aw int32
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	e = *(*int32)(unsafe.Add(a, _consts[163]))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 == F {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143089
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if I != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143090
	J = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if J&1 != 0 {
		goto g
	}
	Fn18312(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143092
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == L {
		goto b
	}
	h = Fn18001(m, g, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143094
	if h == u {
		goto b
	}
	O = Fn18234(m, h, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = av
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if f != e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143111
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if aj&1 != 0 {
		goto i
	}
	Fn18312(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143113
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	al = 0
	p = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == al {
		goto b
	}
	q = Fn18001(m, p, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143115
	if q == C {
		goto b
	}
	an = Fn18234(m, q, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143106
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if ad&1 != 0 {
		goto j
	}
	Fn18312(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143108
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	af = 0
	n = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == af {
		goto b
	}
	o = Fn18001(m, n, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143110
	if o == A {
		goto b
	}
	ah = Fn18234(m, o, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143095
	if c == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if Q != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143096
	R = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if R&1 != 0 {
		goto l
	}
	Fn18312(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143098
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	T = 0
	i = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == T {
		goto b
	}
	j = Fn18001(m, i, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143100
	if j == w {
		goto b
	}
	V = Fn18234(m, j, l1)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		d = V
		goto c
	}
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143101
	X = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if X&1 != 0 {
		goto m
	}
	Fn18312(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143103
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	Z = 0
	k = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == Z {
		goto b
	}
	l = Fn18001(m, k, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143105
	if l == y {
		goto b
	}
	ab = Fn18234(m, l, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = ab
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143116
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if ap&1 != 0 {
		goto n
	}
	Fn18312(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143118
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	ar = 0
	r = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if r == ar {
		goto b
	}
	s = Fn18001(m, r, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143120
	if s == E {
		goto b
	}
	at = Fn18234(m, s, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = at
	goto c
}
func Fn14360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, w, b, x, y, z, A, c, B, n, C, D, E, F, o, G int32
	var e, p, H, I, f, J, K, L, N, O, P, i, Q, q, R, r int32
	var S, T, g, s, d, U, V, W, X, Y, Z, j, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, h, al, t, am, an, ao, ap, aq, k int32
	var u, ar, as, at, au, av int32
	var v int64
	_, _, _, _, _, _, _, _, _, _ = z, H, S, W, Y, ab, ad, af, aj, as
	l = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 431768767299589
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if l2 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if y != 0 {
		goto g
	}
	if l5 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100531
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100532
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	z = Fn1586(m, l1, 123)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	c = Fn22911(m, 82646704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100534
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	Fn3617(m, c, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100535
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	D = Fn14504(m, l0, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100536
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn3708(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100537
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if c == o {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G < 1 {
		goto j
	}
	e = 0
k:
	if e == 0 {
		goto l
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100538
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100539
	H = Fn1586(m, l1, 124)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100540
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	f = Fn3618(m, c, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100542
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f != 0 {
		goto m
	}
	i = 0
c:
	Fn14360(m, l0, l1, i, l3, l4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = e + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q < R {
		e = q
		goto k
	}
j:
	if l5 != 0 {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100544
	if l1 == r {
		goto b
	}
	S = Fn1586(m, l1, 125)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = au
	m.G0 = b + 48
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
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if g == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100545
	d = Fn22911(m, 82569200)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100546
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100547
	W = Fn1586(m, d, 112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100548
	Y = Fn1626(m, d, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100549
	j = Fn1573(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100550
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100551
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	ab = Fn1586(m, l1, 60)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100552
	ad = Fn1723(m, l1, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100553
	af = Fn1586(m, l1, 62)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100555
	ah = Fn3917(m, l4, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100556
	aj = Fn3462(m, l4, g, j)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100558
	if l3 == 0 {
		goto b
	}
	h = Fn4007(m, l3, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100560
	if h == t {
		k = 0
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+16))
	if uint32(ao+-3073) < 4 {
		k = h
		goto f
	}
	ap = Fn25607(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	k = ap
f:
	u = Fn14356(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100562
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if l1 == 0 {
		goto b
	}
	as = Fn1723(m, l1, u)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto d
	}
a:
	return
m:
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if 4294967293 < uint32(N+-5019) {
		i = f
		goto c
	}
	O = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = O
	goto c
}
func Fn14388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, B, b, C, k, d, D, E, F, G, t, H, c, l, I, J int32
	var K, L, N, O, n, o, P, p, e, Q, R, S, T, u, U, q int32
	var f, g, V, W, X, Y, v, Z, aa, ab, ac, ad, r, h, ae, af int32
	var ag, ah, w, ai, s, i, j, aj, ak, al, am, x, an, y, ao, ap int32
	var aq, ar, as, at int32
	var z int64
	var au, av, aw, ax float64
	_ = I
	A = 0
	B = m.G0
	b = B - 64
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 246964914487301
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == A {
		goto b
	}
	d = Fn3383(m, k, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57503
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if 4294967293 < uint32(G+-4665) {
		c = d
		goto f
	}
	t = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	c = t
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57505
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 433851826438144
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, _consts[171]))
	L = Fn14257(m, l, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	if L != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l4 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57507
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn14386(m, b, l1, n, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57508
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57510
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	e = Fn3383(m, p, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if uint32(T+-4653) < 2 {
		q = e
		goto g
	}
	u = Fn25607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	q = u
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57512
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	g = Fn22911(m, 83039216)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(q)+16))
	av = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57513
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = au
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57514
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57515
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+192))
	v = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57517
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	if f == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+148))
	m.T0[ac].(func(*base.Module, int32, int32))(m, f, v)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57519
	r = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		goto b
	}
	h = Fn3383(m, r, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+16))
	if uint32(ah+-4653) < 2 {
		s = h
		goto h
	}
	w = Fn25607(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	s = w
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57521
	i = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = Fn22911(m, 83039216)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57522
	ax = *(*float64)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = ax
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57524
	if l1 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+192))
	x = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57526
	if i == y {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+148))
	m.T0[aq].(func(*base.Module, int32, int32))(m, i, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = as
	m.G0 = b + 64
	return
b:
	Fn22909(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn16866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, b, t, f, g, u, h, v, n, d, w, c, x, y, z int32
	var A, B, C, o, D, E, F, G, H, I, J, i, K, L, N, O int32
	var P, Q, R, j, S, T, U, V, W, X, Y, k, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, l int32
	var as, at, au, av, aw, p, q, ax, ay, az, aA, aB, aC, aD, aE, r int32
	var aF, aG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = A, E, H, N, P, U, W, ab, ad, ag, am, at, av, ax, aA
	e = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 59789
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59790
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	g = Fn20799(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59792
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	h = Fn19197(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59793
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59795
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if f == 0 {
		goto b
	}
	d = Fn15613(m, f, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59796
	c = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59797
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59798
	z = *(*int32)(unsafe.Add(a, _consts[172]))
	A = Fn1723(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59799
	C = *(*int32)(unsafe.Add(a, _consts[173]))
	o = Fn15667(m, d, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59800
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	E = Fn1723(m, c, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	H = Fn1723(m, c, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59802
	J = *(*int32)(unsafe.Add(a, _consts[174]))
	i = Fn15667(m, d, J, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59803
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	L = *(*int32)(unsafe.Add(a, _consts[175]))
	N = Fn1723(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59804
	P = Fn1723(m, c, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59805
	R = *(*int32)(unsafe.Add(a, _consts[176]))
	j = Fn15667(m, d, R, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59806
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	T = *(*int32)(unsafe.Add(a, _consts[177]))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59807
	W = Fn1723(m, c, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59808
	Y = *(*int32)(unsafe.Add(a, _consts[178]))
	k = Fn15667(m, d, Y, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	aa = *(*int32)(unsafe.Add(a, _consts[179]))
	ab = Fn1723(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59810
	ad = Fn1723(m, c, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59811
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	af = *(*int32)(unsafe.Add(a, _consts[180]))
	ag = Fn1723(m, c, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59812
	ai = *(*int32)(unsafe.Add(a, _consts[181]))
	aj = Fn15667(m, d, ai, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59813
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	al = *(*int32)(unsafe.Add(a, _consts[182]))
	am = Fn1723(m, c, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59814
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ao = Fn20800(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59815
	aq = Fn20800(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = aq + -2
	if l < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 59816
	as = *(*int32)(unsafe.Add(a, _consts[183]))
	at = Fn1723(m, c, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59817
	av = Fn1626(m, c, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 59818
	if l == 1 {
		goto i
	}
	p = 40884
j:
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	ax = Fn1723(m, c, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 59819
	az = *(*int32)(unsafe.Add(a, _consts[185]))
	aA = Fn1723(m, c, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 59820
	aC = Fn1573(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = aC
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aF
	m.G0 = b + 32
	return r
b:
	Fn22909(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	aE = *(*int32)(unsafe.Add(a, _consts[186]))
	r = aE
	goto k
i:
	p = 40880
	goto j
}
func Fn18509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, L, b, N, e, f, c, O, s, P, Q, R, h, S, T, U int32
	var V, t, W, u, X, Y, Z, v, g, aa, ab, ac, i, ad, j, w int32
	var ae, k, x, af, l, y, ag, n, ah, z, o, A, B, ai, C, p int32
	var aj, D, E, ak, F, al, q, am, an, ao, ap, aq, ar, as, at, au int32
	var d, av, aw int32
	var G int64
	var H, I, J, K float64
	r = 0
	L = m.G0
	b = L - 48
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 727898172424198
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == r {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169478
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	c = Fn5827(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169479
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169480
	s = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	P = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if P&1 != 0 {
		goto g
	}
	Fn9366(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	R = *(*int32)(unsafe.Add(a, _consts[188]))
	if s != R {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169482
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	S = Fn5813(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169483
	H = float64(0)
	U = Fn13749(m, H, H)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = av
	m.G0 = b + 48
	return d
b:
	Fn22909(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169512
	K = float64(0)
	at = Fn13749(m, K, K)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		d = at
		goto c
	}
a:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169484
	t = Fn18170(m, f, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169485
	u = Fn17720(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169486
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	Y = Fn18007(m, f, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169488
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	if l1 == 0 {
		goto b
	}
	g = Fn5562(m, l1, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169490
	ab = Fn3474(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169491
	i = Fn17649(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169493
	j = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	w = Fn9364(m, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169495
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		goto b
	}
	x = Fn5813(m, k)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169497
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if l == 0 {
		goto b
	}
	y = Fn5548(m, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169498
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	n = Fn18443(m, w, x, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169499
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169501
	A = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if n == 0 {
		goto b
	}
	B = Fn18003(m, n, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169503
	if i == C {
		goto b
	}
	p = Fn17680(m, i, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169505
	D = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	if p == 0 {
		goto b
	}
	E = Fn17976(m, p, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169506
	F = Fn18457(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	q = Fn12484(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169509
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	an = Fn12499(m, q, E, F, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169511
	J = float64(0)
	ar = Fn13749(m, J, J)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = ar
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169510
	I = float64(0)
	ap = Fn13749(m, I, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = ap
	goto c
}
func Fn18544(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, b, A, l, d, B, e, C, n, q, f, D, E, F, G int32
	var g, H, I, J, K, L, r, N, O, P, Q, h, R, o, p, s int32
	var S, T, U, V, i, W, c, X, Y, Z, aa, ab, ac, ad, j, ae int32
	var af, ag, ah, k, ai, t, aj, ak, al, am, an, ao int32
	var u, ap, v, w, x float64
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 797699980918787
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == y {
		goto b
	}
	d = Fn12079(m, l, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185730
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	u = float64(24)
	e = Fn13622(m, u, u)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185731
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185732
	ap = *(*float64)(unsafe.Add(a, uint32(n)+24))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if e == q {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185733
	f = Fn22911(m, 83039216)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185734
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = float64(4)
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = v
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185735
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185736
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+192))
	g = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185738
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+120))
	m.T0[K].(func(*base.Module, int32, int32))(m, g, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185739
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	r = Fn12181(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185740
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+192))
	h = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185741
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185743
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	s = Fn12321(m, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185745
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if h == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+192))
	i = m.T0[V].(func(*base.Module, int32, int32) int32)(m, h, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185746
	c = Fn22911(m, 83119808)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185747
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn13868(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185748
	w = float64(0)
	Fn13873(m, c, w, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185749
	Fn13873(m, c, float64(6), float64(-5))
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185750
	Fn13873(m, c, float64(4), float64(0))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185751
	Fn13873(m, c, float64(6), float64(5))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185752
	x = float64(0)
	Fn13873(m, c, x, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185753
	j = Fn22911(m, 83039216)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = float64(4)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = float64(12)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185756
	if i == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+192))
	k = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, i, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185758
	if k == t {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+120))
	m.T0[al].(func(*base.Module, int32, int32))(m, k, c)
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
}
func Fn18731(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var X, Y, b, Z, c, aa, N, z, ab, ac, A, ad, ae, af, ag, B int32
	var ah, O, ai, aj, ak, p, al, P, am, an, ao, C, ap, D, aq, E int32
	var ar, F, as, G, at, H, au, j, av, aw, k, ax, ay, az, Q, aA int32
	var aB, aC, q, aD, aE, l, aF, aG, n, aH, aI, aJ, aK, aL, aM, aN int32
	var R, o, S, d, T, aO, aP, U, e, aQ, aR, aS, r, s, aT, aU float64
	var aV, aW, f, aX, t, u, aY, aZ, a0, a1, g, V, a2, v, w, a3 float64
	var a4, a5, a6, h, a7, a8, x, y, a9, ba, bb, bc, i, bd, W float64
	var I, J, K, L int64
	_ = X
	X = 0
	Y = m.G0
	b = Y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188780
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	c = Fn22911(m, 83323976)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188781
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	z = Fn22911(m, 83119808)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188782
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	Fn13868(m, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = base.I32_div_s(c-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4617315517961601024
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188784
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	R = base.F64_add(l2, float64(-1.5707963267948966))
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	o = base.F64_div(base.F64_mul(R, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(o)), float64(0.05)) == A {
		goto h
	}
	d = float64(0)
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188786
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	if B == 0 {
		goto b
	}
	T = float64(0)
	Fn13873(m, B, T, T)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	O = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = base.I32_div_s(c-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188787
	p = Fn22911(m, 83102656)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188789
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	aO = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = aP
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = aO
	P = 0
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = base.I32_div_s(c-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if C == P {
		goto b
	}
	Fn13873(m, C, float64(-9), float64(-4))
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188793
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if D == 0 {
		goto b
	}
	Fn13873(m, D, float64(-5), float64(0))
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188795
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	if E == 0 {
		goto b
	}
	Fn13873(m, E, float64(-9), float64(4))
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	if F == 0 {
		goto b
	}
	U = float64(0)
	Fn13873(m, F, U, U)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188799
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	if G == 0 {
		goto b
	}
	e = base.F64_add(d, float64(1.5707963267948966))
	Fn13876(m, G, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188801
	if H == 0 {
		goto b
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	aR = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	au = m.G0
	j = au - 16
	m.G0 = j
	I = int64(uint64(base.I64_reinterpret_f64(d))>>32) & 2147483647
	if 1072243195 < uint64(I) {
		goto i
	}
	if uint64(I) < 1044816030 {
		f = float64(1)
		goto c
	}
	aS = Fn25648(m, d, float64(0))
	a = m.M
	f = aS
c:
	m.G0 = j + 16
	aw = m.G0
	k = aw - 16
	m.G0 = k
	J = int64(uint64(base.I64_reinterpret_f64(d))>>32) & 2147483647
	if 1072243195 < uint64(J) {
		goto j
	}
	if uint64(J) < 1045430272 {
		g = d
		goto d
	}
	aX = Fn25647(m, d, float64(0), 0)
	a = m.M
	g = aX
d:
	m.G0 = k + 16
	V = float64(5)
	ay = Fn13875(m, H, base.F64_add(aR, base.F64_mul(g, V)), base.F64_sub(aQ, base.F64_mul(f, V)))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = base.I32_div_s(c-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188802
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	q = Fn22911(m, 83102656)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188803
	aE = m.G0
	l = aE - 16
	m.G0 = l
	K = int64(uint64(base.I64_reinterpret_f64(e))>>32) & 2147483647
	if 1072243195 < uint64(K) {
		goto k
	}
	if uint64(K) < 1045430272 {
		h = e
		goto e
	}
	a2 = Fn25647(m, e, float64(0), 0)
	a = m.M
	h = a2
e:
	m.G0 = l + 16
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	aG = m.G0
	n = aG - 16
	m.G0 = n
	L = int64(uint64(base.I64_reinterpret_f64(e))>>32) & 2147483647
	if 1072243195 < uint64(L) {
		goto l
	}
	if uint64(L) < 1044816030 {
		i = float64(1)
		goto f
	}
	a8 = Fn25648(m, e, float64(0))
	a = m.M
	i = a8
f:
	m.G0 = n + 16
	bd = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	W = float64(5)
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = base.F64_sub(a7, base.F64_mul(h, W))
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = base.F64_sub(bd, base.F64_mul(i, W))
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	aL = base.I32_div_s(c-aK, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aJ+aL))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aM
	m.G0 = b + 32
	return c
a:
	return 0
h:
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), o)), float64(0.05)) != 0 {
		d = float64(1.5707963267948966)
		goto g
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), o)), float64(0.05)) != 0 {
		d = float64(3.141592653589793)
		goto g
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), o)), float64(0.05)) != 0 {
		d = float64(4.71238898038469)
		goto g
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), o)), float64(0.05)) != 0 {
		goto m
	}
	S = R
n:
	d = S
	goto g
m:
	S = float64(0)
	goto n
b:
	Fn22909(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if 2146435071 < uint64(I) {
		goto o
	}
	av = Fn25643(m, d, j)
	a = m.M
	r = *(*float64)(unsafe.Add(a, uint32(j)+8))
	s = *(*float64)(unsafe.Add(a, uint32(j)))
	switch av & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	aT = Fn25648(m, s, r)
	a = m.M
	f = aT
	goto c
o:
	f = base.F64_sub(d, d)
	goto c
r:
	aW = Fn25647(m, s, r, 1)
	a = m.M
	f = aW
	goto c
q:
	aV = Fn25648(m, s, r)
	a = m.M
	f = base.F64_neg(aV)
	goto c
p:
	aU = Fn25647(m, s, r, 1)
	a = m.M
	f = base.F64_neg(aU)
	goto c
j:
	if 2146435071 < uint64(J) {
		goto s
	}
	ax = Fn25643(m, d, k)
	a = m.M
	t = *(*float64)(unsafe.Add(a, uint32(k)+8))
	u = *(*float64)(unsafe.Add(a, uint32(k)))
	switch ax & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	aY = Fn25647(m, u, t, 1)
	a = m.M
	g = aY
	goto d
s:
	g = base.F64_sub(d, d)
	goto d
v:
	a1 = Fn25648(m, u, t)
	a = m.M
	g = base.F64_neg(a1)
	goto d
u:
	a0 = Fn25647(m, u, t, 1)
	a = m.M
	g = base.F64_neg(a0)
	goto d
t:
	aZ = Fn25648(m, u, t)
	a = m.M
	g = aZ
	goto d
k:
	if 2146435071 < uint64(K) {
		goto w
	}
	aF = Fn25643(m, e, l)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(l)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l)))
	switch aF & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	a3 = Fn25647(m, w, v, 1)
	a = m.M
	h = a3
	goto e
w:
	h = base.F64_sub(e, e)
	goto e
z:
	a6 = Fn25648(m, w, v)
	a = m.M
	h = base.F64_neg(a6)
	goto e
y:
	a5 = Fn25647(m, w, v, 1)
	a = m.M
	h = base.F64_neg(a5)
	goto e
x:
	a4 = Fn25648(m, w, v)
	a = m.M
	h = a4
	goto e
l:
	if 2146435071 < uint64(L) {
		goto A
	}
	aH = Fn25643(m, e, n)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(n)+8))
	y = *(*float64)(unsafe.Add(a, uint32(n)))
	switch aH & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	a9 = Fn25648(m, y, x)
	a = m.M
	i = a9
	goto f
A:
	i = base.F64_sub(e, e)
	goto f
D:
	bc = Fn25647(m, y, x, 1)
	a = m.M
	i = bc
	goto f
C:
	bb = Fn25648(m, y, x)
	a = m.M
	i = base.F64_neg(bb)
	goto f
B:
	ba = Fn25647(m, y, x, 1)
	a = m.M
	i = base.F64_neg(ba)
	goto f
}
func Fn20676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, z, b, A, c, B, C, D, E, n, F, e, G, H, o, I int32
	var J, K, f, L, N, p, O, P, Q, g, R, S, q, T, U, V int32
	var h, W, X, r, Y, Z, aa, i, ab, ac, s, ad, ae, af, d, ag int32
	var t, j, ah, ai, u, aj, ak, al, v, am, an, ao, ap, aq, ar, k int32
	var as, at, l, au, av, w, aw, ax, ay, az, aA, aB int32
	var x int64
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 29691108917252
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	c = Fn22911(m, 83419224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6914
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	C = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if C&1 != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6915
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	Fn5500(m, c, l2, n, E, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4617315517961601024
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6916
	e = Fn22911(m, 82645600)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6917
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn3393(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6918
	f = Fn22911(m, 82673568)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6919
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn4057(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = base.I32_div_s(c-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6920
	g = Fn22911(m, 82645600)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6921
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn3393(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6922
	h = Fn22911(m, 82646704)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6923
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn3419(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6924
	i = Fn22911(m, 82646704)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6925
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn3419(m, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = base.I32_div_s(c-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6926
	d = Fn22911(m, 83426352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6927
	t = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	j = Fn22911(m, 82683728)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6928
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn4338(m, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 0
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	al = base.I32_div_s(d-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 50
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6929
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, _consts[190]))
	if v&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = v | 1
	Fn20574(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[191]))
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = base.I32_div_s(d-aq, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ap+ar))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6930
	k = Fn22911(m, 82646704)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6931
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn3419(m, k)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		l = 0
		au = *(*int32)(unsafe.Add(a, _consts[3]))
		av = *(*int32)(unsafe.Add(a, _consts[4]))
		w = 2048
		aw = base.I32_div_s(d-av, w)
		*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(l)
		*(*int64)(unsafe.Add(a, uint32(d)+48)) = -1
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
		ax = *(*int32)(unsafe.Add(a, _consts[3]))
		ay = *(*int32)(unsafe.Add(a, _consts[4]))
		az = base.I32_div_s(c-ay, w)
		*(*uint8)(unsafe.Add(a, uint32(ax+az))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
		*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(l)
		aA = *(*int32)(unsafe.Add(a, _consts[192]))
		*(*int32)(unsafe.Add(a, uint32(c)+120)) = aA
		aB = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aB
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn21081(m *base.Module, l0 int32) {
	a := m.M
	var g, F, b, j, k, l, q, h, r, s, t, u, G, H, I, J int32
	var K, L, v, w, e, c, i, f, d, n, N, O, x, P, Q, R int32
	var y, S, T, U, V, W, z, X, A, Y, Z, aa, ab, ac, ad, B int32
	var C, o, D, E, ae, p, af, ag, ah, ai, aj int32
	var ak int64
	g = 0
	F = m.G0
	b = F - 224
	m.G0 = b
	j = b + 196
	k = b + 204
	l = b + 200
	q = -1
	h = g
	r = g
	s = g
	t = g
	u = g
d:
	if q == 1 {
		e = h
		c = r
		i = s
		f = t
		d = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 17098
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	I = Fn25522(m, 83436656)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	Fn1612(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 16
	v = b + 16
	w = b + 12
	if w == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	e = b + 188
	c = j
	i = 0
	f = k
	d = l
e:
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 17099
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	n = Fn1696(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 17101
	if l0 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ad = int32(m.ExcTag)
	ak = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ad == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(W)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if i != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	X = 0
	A = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = 17105
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Y = Fn25522(m, 83436656)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn1614(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 17106
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22925(m, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	x = Fn19442(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 17103
	if n != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn1794(m, n, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = 17104
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	S = Fn25522(m, 83436656)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn1614(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 224
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn95(m, z, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
i:
	B = int32(ak)
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	D = b + 12
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if E == 0 {
		goto c
	}
	if D == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if ae == D {
		goto m
	}
	p = 0
n:
	if p != 0 {
		af = *(*int32)(unsafe.Add(a, uint32(b)+220))
		ag = *(*int32)(unsafe.Add(a, uint32(b)+216))
		ah = *(*int32)(unsafe.Add(a, uint32(b)+212))
		ai = *(*int32)(unsafe.Add(a, uint32(b)+208))
		q = p
		h = ai
		r = ah
		s = C
		t = ag
		u = af
		goto d
	}
	Fn95(m, o, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	p = E
	goto n
}
func Fn21124(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, F, b, j, k, p, h, q, r, s, t, G, H, l, I, J int32
	var K, L, u, v, e, c, d, i, f, N, O, w, P, x, Q, y int32
	var R, S, T, U, V, W, z, X, A, Y, Z, aa, ab, ac, ad, B int32
	var C, n, D, E, ae, o, af, ag, ah, ai, aj int32
	var ak int64
	g = 0
	F = m.G0
	b = F - 224
	m.G0 = b
	j = b + 204
	k = b + 200
	p = -1
	h = g
	q = g
	r = g
	s = g
	t = g
d:
	if p == 1 {
		e = h
		c = q
		d = r
		i = s
		f = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 16226
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
	l = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k
	I = Fn25522(m, 83438520)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k
	Fn1612(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 16
	u = b + 16
	v = b + 12
	if v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	e = b + 188
	c = l
	d = k
	i = 0
	f = j
e:
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16227
	N = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
	if N&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn2562(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
h:
	w = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = 16228
	if l0 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ad = int32(m.ExcTag)
	ak = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ad == 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(W)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if i != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	X = 0
	A = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = 16232
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Y = Fn25522(m, 83438520)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn1614(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16233
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22925(m, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 16229
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	x = Fn2185(m, l0, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 16230
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	y = Fn21091(m, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = 16231
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	S = Fn25522(m, 83438520)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn1614(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 224
	return y
l:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn95(m, z, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
j:
	B = int32(ak)
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	n = *(*int32)(unsafe.Add(a, uint32(B)))
	D = b + 12
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if E == 0 {
		goto c
	}
	if D == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae == D {
		goto m
	}
	o = 0
n:
	if o != 0 {
		af = *(*int32)(unsafe.Add(a, uint32(b)+220))
		ag = *(*int32)(unsafe.Add(a, uint32(b)+216))
		ah = *(*int32)(unsafe.Add(a, uint32(b)+212))
		ai = *(*int32)(unsafe.Add(a, uint32(b)+208))
		p = o
		h = ai
		q = ah
		r = af
		s = C
		t = ag
		goto d
	}
	Fn95(m, n, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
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
	o = E
	goto n
}
func Fn22205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Q, R, b, S, i, j, d, T, U, V, W, t, X, u, e, Y int32
	var Z, aa, ab, v, ac, c, w, x, y, z, A, k, l, n, B, ad int32
	var f, ae, o, p, C, af, ag, ah, q, D, ai, g, aj, E, ak, al int32
	var am, F, an, G, ao, H, I, h, ap, aq, ar, as, at, r, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD int32
	var J int64
	var K, aE, aF, L, aG, s, N, aH, O, aI, P float32
	Q = 0
	R = m.G0
	b = R - 48
	m.G0 = b
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 892176376528901
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == Q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207728
	j = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	d = Fn3580(m, j, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207731
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if W&-2 == 872 {
		u = d
		goto d
	}
	t = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	u = t
d:
	e = Fn3580(m, u, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+16))
	if ab&-4 == 8148 {
		c = e
		goto e
	}
	v = Fn25607(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if v == 0 {
		goto a
	}
	c = v
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = l5 + w + -1
	if x <= l5 {
		goto f
	}
	y = 15
	z = -4
	A = l5 << 2
	k = (l3+y)&z + A
	l = l5
	n = A + (l2+y)&z + 4
	B = w + -1
	K = float32(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207734
	if l3 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207735
	if l5 < 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad <= l {
		goto c
	}
	aE = *(*float32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207736
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207737
	f = l + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae <= f {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207738
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207739
	aF = *(*float32)(unsafe.Add(a, uint32(o)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	C = Fn2054(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207741
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	if p == 0 {
		goto a
	}
	L = base.F32_add(K, base.F32_add(aE, aF))
	ag = Fn3383(m, p, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		s = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207742
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	D = Fn2054(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207744
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if q == 0 {
		goto a
	}
	g = Fn3383(m, q, D)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207747
	if g == E {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+16))
	if am&-2 == 8194 {
		G = g
		goto i
	}
	F = Fn25607(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if F == 0 {
		goto a
	}
	G = F
i:
	aG = Fn22861(m, G, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	s = base.F32_add(L, aG)
h:
	H = 4
	I = B + -1
	if I != 0 {
		k = k + H
		l = f
		n = n + H
		B = I
		K = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	h = x
	N = s
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207749
	if h < 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap <= h {
		goto c
	}
	aH = *(*float32)(unsafe.Add(a, uint32((l3+15)&-4+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207750
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+100))
	r = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207751
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if r != 0 {
		goto k
	}
a:
	Fn22909(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	O = base.F32_add(N, aH)
	aI = *(*float32)(unsafe.Add(a, uint32(r)+20))
	if base.F32_gt(aI, O) != 0 {
		goto l
	}
	P = O
m:
	*(*float32)(unsafe.Add(a, uint32(c)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207752
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+100))
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aD
	m.G0 = b + 48
	return aB
c:
	Fn22930(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207748
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	if l3 == 0 {
		goto a
	}
	h = l5
	N = float32(0)
	goto j
l:
	P = float32(0)
	goto m
}
func Fn22749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, j, w, x, h, y, z, d, A, k, B, o, C int32
	var D, p, E, F, i, G, H, g, I, e, J, K, L, N, O, P int32
	var Q, q, R, l, n, S, T, c, U, V, W, X, Y, Z, f, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var r int64
	var s, ak, al float32
	_, _, _ = K, V, ab
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 894766241808388
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if l1 == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208331
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[195]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = Fn21858(m, j, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208333
	s = Fn21871(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208334
	d = Fn22911(m, 83472496)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208336
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if B&255 != 0 {
		goto c
	}
	o = 116
d:
	C = *(*int32)(unsafe.Add(a, _consts[196]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = Fn21894(m, k, o, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208337
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn21862(m, d, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208338
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn22911(m, 83472496)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208339
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn21862(m, i, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if base.F32_gt(base.F32_abs(s), float32(1e-07)) != 0 {
		goto e
	}
	l = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208346
	n = Fn22911(m, 83472760)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208347
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208348
	ak = *(*float32)(unsafe.Add(a, uint32(d)+20))
	Fn21865(m, n, l, ak, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208349
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	c = Fn22911(m, 83491128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208350
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 908690525782016
	Fn21921(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -36028799174836225
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208351
	Fn22244(m, c, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208352
	f = Fn22911(m, 83490600)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208353
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	al = *(*float32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 0
	*(*float32)(unsafe.Add(a, uint32(f)+24)) = base.F32_mul(al, float32(-0.5))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208354
	Fn22244(m, c, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 208355
	Fn22244(m, c, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 48
	return c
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
c:
	o = 84
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208340
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	g = Fn22911(m, 83472760)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208341
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	e = Fn22911(m, 83490600)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208342
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*float32)(unsafe.Add(a, uint32(e)+20)) = base.F32_neg(s)
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208343
	Fn21863(m, g, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208345
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if g == q {
		goto b
	}
	Fn21864(m, g, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = g
	goto f
}
func Fn23586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, L, u, N, O, P, h, Q, R, c, S, v, w, i int32
	var j, k, x, y, T, U, V, W, X, Y, z, A, e, Z, aa, l int32
	var B, C, ab, ac, ad, d, ae, n, f, o, af, g, ag, ah, ai, p int32
	var aj, ak, D, al, am, an, E, F, ao, q, ap, aq, r, ar, as, G int32
	var s, H, at, I, au, av, aw, ax int32
	var t, ay int64
	_ = au
	J = 0
	t = 0
	K = m.G0
	b = K - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 158827890606087
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	u = *(*int32)(unsafe.Add(a, _consts[197]))
	if u&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[197])) = u | 1
	Fn23481(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36981
	O = *(*int32)(unsafe.Add(a, _consts[198]))
	Fn23484(m, O, l2, 2, 2147483647)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36982
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36983
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Q = Fn25510(m, 83699336)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = Fn22907(m, Q, h+-1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h < 2 {
		goto g
	}
	v = 15
	w = -4
	i = (c + v) & w
	j = (l2+v)&w + 4
	k = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36984
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36985
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	y = Fn24247(m, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36986
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U < k {
		goto c
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	z = 4
	A = k + 1
	if h != A {
		i = i + z
		j = j + z
		k = A
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36987
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 83686488)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36988
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn24412(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36989
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	if l1 == 0 {
		goto b
	}
	B = 15
	C = -4
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36990
	Fn23904(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36991
	ac = Fn25510(m, 82571160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = Fn22907(m, ac, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l < 1 {
		goto d
	}
	n = (c + B) & C
	f = 0
	o = (d + 15) & -4
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36992
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af <= f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36994
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+104))
	p = m.T0[ai].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak <= f {
		goto c
	}
	D = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	an = base.I32_div_s(d-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p == D {
		goto e
	}
	E = 4
	F = f + 1
	if l == F {
		goto d
	}
	n = n + E
	f = F
	o = o + E
	goto j
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36996
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36997
	ay = int64(*(*int32)(unsafe.Add(a, uint32(q)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn24161(m, ay+1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36998
	Fn23669(m, l1, 8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar <= 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32((l2+B)&C)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37000
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	s = 0
	H = Fn23913(m, l1, G, d, s, as, s, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37002
	if r == I {
		goto b
	}
	au = Fn3413(m, r, H)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36989
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	goto i
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ao
	m.G0 = b + 48
	return e
	goto e
}
func Fn24437(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var L, N, b, O, x, P, k, Q, R, y, S, l, T, U, V, W int32
	var c, n, X, o, z, Y, p, Z, aa, ab, ac, d, A, ad, B, C int32
	var ae, q, af, ag, D, ah, r, ai, aj, E, ak, s, al, am, an, ao int32
	var ap, F, aq int32
	var t, u, G, H, g, v, ar, w, h, as, I, J, K, i, j, e float64
	var f float64
	L = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	switch l0 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
		F = L
	}
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	m.G0 = b + 32
	return F
b:
	ao = Fn1980(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = ao
	goto o
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30528
	f = e
	goto b
d:
	Fn22909(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i = float64(1)
	if base.F64_eq(l1, i) != 0 {
		e = i
		goto c
	}
	if base.F64_eq(l2, float64(0)) != 0 {
		e = i
		goto c
	}
	if base.F64_ne(l1, float64(-1)) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30512
	if base.F64_eq(base.F64_abs(l2), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		e = i
		goto c
	}
p:
	if base.F64_ne(l1, l1)|base.F64_ne(l2, l2) == 0 {
		goto q
	}
	e = math.Float64frombits(uint64(0x7ff8000000000000))
	goto c
m:
	if base.F64_ne(l2, float64(0)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30507
	z = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	Y = *(*int32)(unsafe.Add(a, _consts[200]))
	p = Fn24163(m, z, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30509
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto d
	}
	Fn22925(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if base.F64_ne(l2, float64(0)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30502
	y = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	S = *(*int32)(unsafe.Add(a, _consts[201]))
	l = Fn24163(m, y, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto d
	}
	Fn22925(m, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if base.F64_ne(l2, float64(0)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30498
	x = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	P = *(*int32)(unsafe.Add(a, _consts[202]))
	k = Fn24163(m, x, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto d
	}
	Fn22925(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30497
	f = base.F64_mul(l1, l2)
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30496
	f = base.F64_sub(l1, l2)
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30495
	f = base.F64_add(l1, l2)
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30501
	f = base.F64_div(l1, l2)
	goto b
a:
	return 0
s:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30506
	V = 0
	W = m.G0
	c = W - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	t = Fn25657(m, l1, l2)
	a = m.M
	u = base.F64_div(base.F64_sub(l1, t), l2)
	if base.F64_eq(t, float64(0)) != 0 {
		g = u
		goto u
	}
	G = float64(0)
	if base.F64_lt(t, G)^base.F64_lt(l2, G) != 0 {
		goto v
	}
	H = u
w:
	g = H
u:
	if base.F64_eq(g, float64(0)) != 0 {
		goto x
	}
	v = base.F64_floor(g)
	if base.F64_gt(base.F64_sub(g, v), float64(0.5)) == 0 {
		w = v
		o = n
		goto f
	}
	w = base.F64_add(v, float64(1))
	o = n
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = o
	m.G0 = c + 16
	f = w
	goto b
v:
	H = base.F64_add(u, float64(-1))
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 30494
	ar = Fn2121(m, float64(0), base.F64_div(l1, l2))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ar
	o = X
	goto f
r:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30511
	ab = 0
	ac = m.G0
	d = ac - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	h = Fn25657(m, l1, l2)
	a = m.M
	if base.F64_ne(h, float64(0)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 30493
	as = Fn2121(m, float64(0), l2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	K = as
	B = ad
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = d + 16
	f = K
	goto b
y:
	I = float64(0)
	if base.F64_lt(h, I)^base.F64_lt(l2, I) != 0 {
		goto A
	}
	J = h
B:
	K = J
	B = A
	goto z
A:
	J = base.F64_add(l2, h)
	goto B
q:
	if base.F64_ne(l1, float64(0)) != 0 {
		goto g
	}
	if base.F64_lt(l2, float64(0)) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30513
	C = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	ae = *(*int32)(unsafe.Add(a, _consts[203]))
	q = Fn24163(m, C, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30515
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == 0 {
		goto d
	}
	Fn22925(m, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.F64_lt(l1, float64(0)) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30516
	if base.F64_eq(base.F64_abs(l2), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30517
	if base.F64_eq(l2, base.F64_nearest(l2)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30518
	D = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	ah = *(*int32)(unsafe.Add(a, _consts[205]))
	r = Fn24163(m, D, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		goto d
	}
	Fn22925(m, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30521
	j = Fn1564(m, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30522
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		e = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30523
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		e = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30524
	if base.F64_eq(base.F64_abs(l2), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		e = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30525
	E = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	ak = *(*int32)(unsafe.Add(a, _consts[207]))
	s = Fn24163(m, E, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30527
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if s == 0 {
		goto d
	}
	Fn22925(m, s)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24667(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var y, z, b, A, B, C, D, E, F, G, H, I, J, f, K, o int32
	var p, L, g, N, O, q, P, h, Q, R, r, s, S, c, T, U int32
	var V, W, i, X, Y, Z, aa, t, ab, j, ac, u, ad, ae, af, ag int32
	var k, ah, v, w, ai, l, aj, ak, al, am int32
	var d, n float64
	var x, an, e int64
	_, _ = V, Z
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	if l1 == y {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if D&-2 == 738 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if base.B2i32(G&-2 == 750) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32589
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if base.B2i32(J&-2 == 750) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32590
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = l1
h:
	d = *(*float64)(unsafe.Add(a, uint32(o)+8))
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	if base.F64_ge(d, float64(2.534023008e+11)) != 0 {
		goto d
	}
	if base.F64_lt(d, float64(-6.21355968e+10)) != 0 {
		goto d
	}
	n = base.F64_floor(d)
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	e = base.I64_trunc_sat_f64_s(n)
e:
	if uint64(e+62135596800) <= 315537897599 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32611
	w = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	ai = *(*int32)(unsafe.Add(a, _consts[209]))
	l = Fn24163(m, w, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32613
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l != 0 {
		goto l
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
l:
	Fn22925(m, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = b + 32
	return e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32608
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+16))
	if base.B2i32(ag&-2 == 738) == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32610
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = l1
n:
	an = int64(*(*int32)(unsafe.Add(a, uint32(v)+8)))
	e = an
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32597
	r = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = Fn24180(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32598
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	c = Fn22911(m, 82569200)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32599
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32600
	V = Fn1586(m, c, 39)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32601
	i = Fn1572(m, c, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32603
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[210]))
	Z = Fn1572(m, i, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32604
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	t = Fn1573(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32605
	j = Fn24163(m, r, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32607
	if j == u {
		goto b
	}
	Fn22925(m, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32590
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	o = f
	goto h
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32594
	q = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	P = *(*int32)(unsafe.Add(a, _consts[211]))
	h = Fn24163(m, q, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32596
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	Fn22925(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32591
	p = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	L = *(*int32)(unsafe.Add(a, _consts[209]))
	g = Fn24163(m, p, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32593
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	Fn22925(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if base.F64_gt(n, float64(0)) != 0 {
		goto o
	}
	x = int64(-9223372036854775807 - 1)
p:
	e = x
	goto e
o:
	x = 9223372036854775807
	goto p
m:
	k = Fn25607(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32610
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	v = k
	goto n
}
