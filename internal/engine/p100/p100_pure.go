package p100

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p99"
	"math"
	"unsafe"
)

func Fn379(m *base.Module) {
	a := m.M
	var p, q, b, r, d, s, j, t, u, v, w, x, y, k, z, A int32
	var B, C, e, D, E, F, G, H, I, J, K, l, L, N, O, P int32
	var f, Q, R, S, T, U, V, W, X, n, Y, Z, aa, ab, g, ac int32
	var ad, ae, af, ag, ah, ai, aj, o, ak, al, am, an, c, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, i, aD, aE, aF int32
	var aG, aH, aI, h, aJ, aK, aL, aM int32
	_ = p
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104244
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = Fn22911(m, 82507864)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104245
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 447720275836928
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(d-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	k = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = base.I32_div_s(d-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	*(*int32)(unsafe.Add(a, _consts[5])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104246
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	e = Fn22911(m, 82507864)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104247
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 447720275836928
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = base.I32_div_s(e-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	l = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = base.I32_div_s(e-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	*(*int32)(unsafe.Add(a, _consts[8])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104248
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	f = Fn22911(m, 82507864)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104249
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 447720275836928
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	X = base.I32_div_s(f-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	n = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = base.I32_div_s(f-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	*(*int32)(unsafe.Add(a, _consts[11])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	g = Fn22911(m, 82507864)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104251
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 447720275836928
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = base.I32_div_s(g-ai, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ah+aj))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	o = 0
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	am = base.I32_div_s(g-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = af
	an = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	*(*int32)(unsafe.Add(a, _consts[14])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104252
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	c = Fn22911(m, 82507864)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104253
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
	as = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 447720275836928
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = base.I32_div_s(c-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	az = base.I32_div_s(c-ay, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ax+az))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = aA
	*(*int32)(unsafe.Add(a, _consts[17])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104254
	aB = Fn25510(m, 82507864)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = Fn22907(m, aB, 5)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		aE = 0
		aF = *(*int32)(unsafe.Add(a, _consts[5]))
		aG = *(*int32)(unsafe.Add(a, _consts[3]))
		aH = *(*int32)(unsafe.Add(a, _consts[4]))
		aI = base.I32_div_s(i-aH, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(aG+aI))) = uint8(aE)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = aF
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[18])) = i
		aJ = *(*int32)(unsafe.Add(a, _consts[8]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aJ
		aK = *(*int32)(unsafe.Add(a, _consts[11]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = aK
		aL = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = aL
		aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aM
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn765(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, A, b, B, C, D, c, E, j, F, e, G, H, k, I, f int32
	var J, K, l, L, g, N, O, n, P, h, Q, R, o, S, T, U int32
	var p, V, W, X, q, Y, Z, r, aa, ab, s, ac, ad, t, ae, af int32
	var i, ag, u, ah, v, ai, d, aj, w, ak, x, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, y, ax, ay, az, aA, aB, aC, aD int32
	_, _, _, _ = z, ap, as, aA
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146215
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	C = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if C&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146216
	c = Fn24809(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146217
	j = Fn536(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146218
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	e = Fn24936(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146219
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146220
	k = Fn536(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146221
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	f = Fn24937(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146222
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if K+H == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146223
	l = Fn537(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146224
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	g = Fn24936(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146225
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146226
	n = Fn537(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146227
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	h = Fn24937(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146228
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if R+O == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146229
	o = Fn536(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146230
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	T = Fn24896(m, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 146231
	p = Fn537(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146232
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	W = Fn24896(m, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if T < W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146233
	q = Fn537(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146234
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn764(m, q, 0-c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146241
	i = Fn24944(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146242
	u = Fn536(m, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146243
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = Fn537(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146244
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	d = Fn763(m, u, v, i, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146245
	w = Fn537(m, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146246
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = Fn536(m, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146247
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	am = Fn763(m, w, x, i, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if d == am {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146248
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	ap = Fn24794(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146249
	ar = *(*int32)(unsafe.Add(a, _consts[21]))
	as = Fn24794(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146250
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn24945(m, l2, 0-i)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146251
	Fn24945(m, l1, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146252
	Fn752(m, l0, l1, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146253
	y = Fn24918(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146255
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	ay = Fn24897(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn760(m, d, y, ay)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aC
		m.G0 = b + 32
		return
	}
a:
	return
c:
	Fn22909(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146239
	t = Fn536(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146240
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	Fn764(m, t, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146237
	s = Fn537(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146238
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	Fn764(m, s, 0-c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146235
	r = Fn536(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 146236
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Fn764(m, r, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn967(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, N, b, O, P, Q, R, S, T, U, V, W, h, r, s, i int32
	var X, j, Y, t, Z, c, k, aa, l, ab, ac, ad, e, ae, af, ag int32
	var ah, ai, aj, ak, al, d, am, an, ao, u, ap, v, aq, w, f, ar int32
	var x, y, g, as, z, n, at, au, A, o, av, B, C, D, aw, E int32
	var F, ax, ay, az, G, p, aA, q, H, I, aB, aC, J, aD, aE, aF int32
	var K int64
	L = 0
	N = m.G0
	b = N - 48
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 633434661715973
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if Q&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147484
	if l0 == 0 {
		goto b
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	V = base.I32_div_s(l0-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+764)) = l1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+548)))
	h = 1
	r = (W + h) & 65535
	if uint32(h) < uint32(r) {
		goto g
	}
	s = h
h:
	*(*uint16)(unsafe.Add(a, uint32(l0)+548)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147485
	i = Fn24822(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147486
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147487
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn24859(m, l1, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147488
	t = Fn626(m, l0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if t == 0 {
		goto i
	}
	c = t
j:
	if l2 < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147489
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	k = Fn24880(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147490
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = Fn24866(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147493
	ac = Fn24810(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = Fn24729(m, l, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147494
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if e != 0 {
		goto k
	}
	d = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147496
	am = Fn24901(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+548)))
	if am == ao {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147497
	u = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	Fn24861(m, u, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147498
	Fn966(m, l0, l1, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147499
	w = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	f = Fn24822(m, w)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147500
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147501
	y = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	g = Fn24822(m, y)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147502
	z = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	n = Fn24822(m, z)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147503
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147504
	au = *(*int32)(unsafe.Add(a, uint32(n)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	o = Fn24822(m, A)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147505
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	C = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147506
	D = Fn24727(m, au, B, C)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147507
	if g == E {
		goto b
	}
	F = 0
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	az = base.I32_div_s(g-ay, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ax+az))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147508
	G = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	p = Fn24822(m, G)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147510
	I = Fn24860(m, H)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147512
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	if q == 0 {
		goto b
	}
	Fn24730(m, q, x, I)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147513
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	J = Fn627(m, l0, l1, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if J != 0 {
		c = J
		goto j
	}
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aE
	m.G0 = b + 48
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = r
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147495
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	ak = Fn901(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if c != ak {
		goto e
	}
	d = c
	goto c
k:
	af = *(*int32)(unsafe.Add(a, _consts[23]))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+16))
	if uint32(ah+-5333) < 2 {
		d = e
		goto c
	}
	ai = Fn25607(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = ai
	goto c
}
func Fn992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, c, o, p, q, f, r, s, t, u, v int32
	var d, w, x, y, g, z, h, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, e, a2, a3, a4, a5, a6 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = F, I, L, P, S, V, Y, ab, ae, ah, ak, an, aq, at, aw, az
	_, _, _, _, _, _, _, _, _ = aC, aF, aI, aL, aO, aR, aU, aX, a0
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141761
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if l&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141762
	c = Fn22911(m, 83713752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141763
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	p = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn24747(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141764
	f = Fn512(m, l0, l1, 2, c, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141765
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l0 == 0 {
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141766
	d = Fn22911(m, 83713752)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141767
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn24747(m, d, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141768
	g = Fn512(m, l0, l1, 2, d, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = g
	D = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if g|D == h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141769
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	F = Fn24794(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141770
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	I = Fn24794(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141771
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	L = Fn24794(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141772
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	P = Fn24794(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141773
	R = *(*int32)(unsafe.Add(a, _consts[30]))
	S = Fn24794(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141774
	U = *(*int32)(unsafe.Add(a, _consts[31]))
	V = Fn24794(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141775
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	Y = Fn24794(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141776
	aa = *(*int32)(unsafe.Add(a, _consts[33]))
	ab = Fn24794(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141777
	ad = *(*int32)(unsafe.Add(a, _consts[34]))
	ae = Fn24794(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141778
	ag = *(*int32)(unsafe.Add(a, _consts[35]))
	ah = Fn24794(m, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141779
	aj = *(*int32)(unsafe.Add(a, _consts[36]))
	ak = Fn24794(m, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141780
	am = *(*int32)(unsafe.Add(a, _consts[37]))
	an = Fn24794(m, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141781
	ap = *(*int32)(unsafe.Add(a, _consts[38]))
	aq = Fn24794(m, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141782
	as = *(*int32)(unsafe.Add(a, _consts[39]))
	at = Fn24794(m, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141783
	av = *(*int32)(unsafe.Add(a, _consts[40]))
	aw = Fn24794(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141784
	ay = *(*int32)(unsafe.Add(a, _consts[41]))
	az = Fn24794(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141785
	aB = *(*int32)(unsafe.Add(a, _consts[36]))
	aC = Fn24794(m, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141786
	aE = *(*int32)(unsafe.Add(a, _consts[42]))
	aF = Fn24794(m, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141787
	aH = *(*int32)(unsafe.Add(a, _consts[43]))
	aI = Fn24794(m, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141788
	aK = *(*int32)(unsafe.Add(a, _consts[44]))
	aL = Fn24794(m, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141789
	aN = *(*int32)(unsafe.Add(a, _consts[45]))
	aO = Fn24794(m, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141790
	aQ = *(*int32)(unsafe.Add(a, _consts[41]))
	aR = Fn24794(m, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141791
	aT = *(*int32)(unsafe.Add(a, _consts[36]))
	aU = Fn24794(m, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141792
	aW = *(*int32)(unsafe.Add(a, _consts[46]))
	aX = Fn24794(m, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141793
	aZ = *(*int32)(unsafe.Add(a, _consts[47]))
	a0 = Fn24794(m, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141794
	e = Fn22911(m, 82591976)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141795
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1610(m, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141796
	Fn22925(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = a6
	m.G0 = b + 32
	return
c:
	Fn22909(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, I, b, J, K, L, N, O, c, P, o, v, w, Q, p, R int32
	var q, x, e, S, T, U, V, W, X, d, y, Y, r, z, f, Z int32
	var s, aa, ab, ac, ad, ae, g, A, h, af, ag, ah, ai, aj, ak, t int32
	var al, B, am, C, i, an, ao, ap, aq, ar, as, j, k, at, au, av int32
	var aw, ax, ay, u, az, D, aA, aB, l, aC, aD, aE, aF, aG, aH, n int32
	var E, aI, F, aJ, aK, aL, aM, aN int32
	var G int64
	H = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 509842682806277
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	L = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if L&1 != 0 {
		goto k
	}
	Fn25031(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118708
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118709
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O <= 0 {
		goto c
	}
	c = (l3 + 15) & -4
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == 0 {
		goto l
	}
	o = l0
	v = l1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118710
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	w = Fn537(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118711
	p = Fn24916(m, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118712
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118714
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == 0 {
		goto b
	}
	x = 0
	e = Fn24729(m, q, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		d = x
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[23]))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+16))
	if uint32(V+-5335) < 2 {
		d = e
		goto d
	}
	W = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
d:
	y = v + -1
	if y != 0 {
		o = d
		v = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118716
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < Y {
		r = d
		goto e
	}
c:
	Fn22930(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
n:
	Fn1220(m, n, F)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aM
	m.G0 = b + 48
	return r
b:
	Fn22909(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118717
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118718
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	f = Fn24721(m, l2, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118719
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	s = 0
	if f == s {
		g = s
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[23]))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+16))
	if ac&-2 == 5360 {
		g = f
		goto f
	}
	ad = Fn25607(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = ad
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118720
	A = P + -1
	h = Fn24721(m, l2, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118721
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		t = s
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+16))
	if uint32(ai+-5327) < 170 {
		t = h
		goto g
	}
	aj = Fn25607(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = aj
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118723
	if g == 0 {
		goto b
	}
	Fn1220(m, g, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118724
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	B = 0
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am <= B {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118725
	i = Fn24721(m, l2, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118726
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		j = B
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[23]))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+16))
	if aq&-2 == 5360 {
		j = i
		goto h
	}
	ar = Fn25607(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = ar
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118727
	k = Fn24721(m, l2, A)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118728
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k != 0 {
		goto o
	}
	u = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118730
	if j == 0 {
		goto b
	}
	Fn1220(m, j, u)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118731
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	D = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA <= D {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118732
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	l = Fn24721(m, l2, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		n = D
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, _consts[23]))
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD+aE<<3)+16))
	if aF&-2 == 5360 {
		n = l
		goto j
	}
	aG = Fn25607(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	n = aG
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118734
	E = Fn536(m, r)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118735
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = Fn24882(m, E)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118737
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if n != 0 {
		goto n
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	r = l0
	goto e
o:
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<3)+16))
	if uint32(aw+-5327) < 170 {
		u = k
		goto i
	}
	ax = Fn25607(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	u = ax
	goto i
}
func Fn1718(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, b, T, x, U, V, W, y, X, z, k, Y, d, Z, e int32
	var l, A, B, n, aa, o, f, ab, C, ac, ad, ae, af, ag, D, E int32
	var ah, ai, h, i, F, G, H, j, aj, ak, I, J, K, g, al, am int32
	var p, an, q, r, ao, ap, s, aq, c, ar, as, at, au, av, L, aw int32
	var ax, t, ay, az, aA, u, aB, aC, aD, aE, N, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, O, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var v, aZ, a0, a1, a2, w, a3, a4 int32
	var P, Q int64
	_, _, _, _, _ = R, aE, aK, aN, aT
	R = 0
	S = m.G0
	b = S - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 45990509805570
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 46110768889857
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	U = Fn1719(m, b, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	if U != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10709
	y = Fn1704(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10710
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if y == 0 {
		goto b
	}
	z = 4
	k = Fn84(m, 20, z)
	a = m.M
	if k == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(z)<<5 | 4
	d = k + 16
h:
	Z = m.G0
	e = Z - 16
	m.G0 = e
	l = Fn25552(m, 68806225, 4)
	a = m.M
	A = 10240
	if l < A {
		goto i
	}
	B = A
j:
	if l == -1 {
		goto k
	}
	n = B
l:
	aa = Fn83(m, n)
	a = m.M
	o = n
	f = aa
m:
	ab = Fn25107(m, f, o)
	a = m.M
	if ab == f {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	if C == 68 {
		goto o
	}
	ac = Fn25111(m, C)
	a = m.M
	ad = Fn25620(m, ac, e+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = ae ^ -1
d:
	m.G0 = e + 16
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == 0 {
		goto p
	}
	P = *(*int64)(unsafe.Add(a, uint32(d+-8)))
	F = base.I32_wrap_i64(P)
	G = int32(1) << (uint(F) % 32)
	Fn86(m, d-G, int32(int64(G)+int64(base.I32_wrap_i64(int64(uint64(P)>>5)))), F)
	a = m.M
p:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10711
	if h < 1 {
		goto q
	}
	H = 0
r:
	j = Fn22907(m, 82491784, h^H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = ak << 1
	if I == 0 {
		goto s
	}
	base.MemoryCopy(m, (j+15)&-4, i, I)
s:
	if i == 0 {
		goto t
	}
	Q = *(*int64)(unsafe.Add(a, uint32(i+-8)))
	J = base.I32_wrap_i64(Q)
	K = int32(1) << (uint(J) % 32)
	Fn86(m, i-K, int32(int64(K)+int64(base.I32_wrap_i64(int64(uint64(Q)>>5)))), J)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10712
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	g = Fn22911(m, 82575928)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10713
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1720(m, g, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if h < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10715
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	an = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 63
	if r == an {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ao == 0 {
		w = g
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 62
	if s == ap {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	aq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10717
	c = Fn22911(m, 82569200)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10718
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1721(m, c, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10719
	at = Fn1702(m, g, aq+-1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, _consts[49])))
	if at != av {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10720
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	L = Fn1704(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10722
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	if L == 0 {
		goto b
	}
	ax = Fn25566(m)
	a = m.M
	if ax == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10724
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t == 0 {
		goto b
	}
	ay = Fn1702(m, t, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint16)(unsafe.Add(a, _consts[49])))
	if ay != aA {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10728
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 12657268621312
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, _consts[23]))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR<<3)+128))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aP, O)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10729
	aX = Fn1573(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	w = aX
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = a3
	m.G0 = b + 48
	return w
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = a2
	goto e
g:
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = 48
	d = Y
	goto h
i:
	B = l
	goto j
k:
	n = 1024
	goto l
w:
	ah = Fn25620(m, 68766910, e+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	Fn88(m, f)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = ai ^ -1
	goto d
o:
	D = o << 1
	E = Fn89(m, f, D)
	a = m.M
	if E != 0 {
		o = D
		f = E
		goto m
	}
	goto w
n:
	af = Fn25620(m, f, e+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	Fn88(m, f)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = ag
	goto d
q:
	H = -1
	goto r
u:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10730
	v = Fn22911(m, 82576768)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10731
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	Fn1605(m, v, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10732
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, v)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10726
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == 0 {
		goto b
	}
	aB = Fn1702(m, u, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, _consts[49])))
	if aB == aD {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10727
	aE = 0
	N = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 12657268621312
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, _consts[23]))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+aI<<3)+128))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, N)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = aM
	goto c
}
func Fn5687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, p, b, q, h, r, c, d, s, t, u, l, v, n, i, w int32
	var e, x, y, z, f, A, B, C, D, g, E, F, G, H, I, o int32
	var J, K, L, N, j, O, P, Q, R, S int32
	_, _, _ = B, F, H
	k = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if l1 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34364
	h = Fn22907(m, 82491528, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34365
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34367
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[23]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+104))
	l = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, h, c, l1-c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == -1 {
		goto f
	}
	n = l + c
	if l1 <= n {
		goto c
	}
	c = n
	goto e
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34381
	j = Fn22911(m, 82573472)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34382
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	P = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn1605(m, j, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34383
	Fn22925(m, j)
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
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 34368
	i = Fn22911(m, 82571424)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34369
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	e = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34370
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34371
	z = *(*int32)(unsafe.Add(a, _consts[52]))
	f = Fn1572(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34373
	B = Fn1626(m, f, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34374
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	g = Fn1572(m, f, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34375
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34376
	F = Fn1626(m, g, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34377
	H = Fn1586(m, g, 41)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34378
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn1573(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34379
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1605(m, i, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34380
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto g
}
func Fn6429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, H, b, I, J, K, L, N, O, c, P, Q, R, i, S, T int32
	var U, e, V, W, t, X, f, Y, Z, aa, j, ab, k, ac, u, ad int32
	var ae, af, ag, ah, v, ai, aj, ak, al, w, am, l, an, n, x, d int32
	var o, ao, y, ap, g, aq, ar, as, p, at, q, au, av, r, aw, z int32
	var A, ax, B, ay, C, az, aA, aB, aC, aD, D, aE, aF int32
	var s, E, F, G int64
	_ = ae
	h = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 313618511953927
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if l1 == h {
		c = h
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if L&-2 == 1454 {
		c = l1
		goto d
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73021
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73022
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	P = *(*int32)(unsafe.Add(a, _consts[54]))
	Q = Fn15667(m, l3, P, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73023
	i = Fn22911(m, 83442056)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73024
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	T = Fn25510(m, 82575928)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = Fn22907(m, T, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73025
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	W = *(*int32)(unsafe.Add(a, _consts[54]))
	t = Fn15667(m, l3, W, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73026
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	f = Fn22911(m, 82569200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73027
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	Fn1584(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73028
	aa = *(*int32)(unsafe.Add(a, _consts[55]))
	j = Fn1572(m, f, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73030
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	k = Fn1572(m, j, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73032
	if k == u {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[56]))
	ae = Fn1572(m, k, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73033
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ag = Fn1573(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = base.I32_div_s(e-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73034
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	Fn21184(m, i, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73036
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if c == w {
		goto b
	}
	Fn5778(m, c, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73037
	l = Fn18072(m, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73038
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73039
	n = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73041
	x = *(*int32)(unsafe.Add(a, uint32(n)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	if l == 0 {
		goto b
	}
	d = b + 20
	o = Fn18079(m, l, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73042
	ap = *(*int32)(unsafe.Add(a, _consts[57]))
	g = Fn15667(m, l3, ap, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73043
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73044
	ar = Fn1709(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73045
	if ar != 0 {
		goto g
	}
	p = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	at = *(*int32)(unsafe.Add(a, _consts[58]))
	q = Fn6387(m, c, l3, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73046
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	av = *(*int32)(unsafe.Add(a, _consts[59]))
	r = Fn6387(m, c, l3, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if r == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73047
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	A = Fn12308(m, o, z)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73048
	B = Fn5530(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73049
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = Fn12457(m, B, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73050
	aA = Fn6066(m, c, q, C, r, A)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	D = aA
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aE
	m.G0 = b + 48
	return D
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = Fn8461(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	D = aC
	goto k
f:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73053
	goto c
g:
	p = g
	goto h
i:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73052
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73051
	goto c
}
func Fn6434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, H, b, I, J, K, L, N, O, c, P, Q, R, i, S, T int32
	var U, e, V, W, t, X, f, Y, Z, aa, j, ab, k, ac, u, ad int32
	var ae, af, ag, ah, v, ai, aj, ak, al, w, am, l, an, n, x, d int32
	var o, ao, y, z, ap, A, aq, g, ar, as, at, p, au, q, av, aw int32
	var r, ax, B, ay, C, az, aA, aB, aC, aD, D, aE, aF int32
	var s, E, F, G int64
	_ = ae
	h = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 313025806467079
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if l1 == h {
		c = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if L&-2 == 1454 {
		c = l1
		goto c
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72883
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72884
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	P = *(*int32)(unsafe.Add(a, _consts[54]))
	Q = Fn15667(m, l3, P, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72885
	i = Fn22911(m, 83442056)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72886
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	T = Fn25510(m, 82575928)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = Fn22907(m, T, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72887
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	W = *(*int32)(unsafe.Add(a, _consts[54]))
	t = Fn15667(m, l3, W, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	f = Fn22911(m, 82569200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72889
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	Fn1584(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72890
	aa = *(*int32)(unsafe.Add(a, _consts[55]))
	j = Fn1572(m, f, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72892
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	k = Fn1572(m, j, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72894
	if k == u {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[56]))
	ae = Fn1572(m, k, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ag = Fn1573(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = base.I32_div_s(e-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72896
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	Fn21184(m, i, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72898
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if c == w {
		goto b
	}
	Fn5778(m, c, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72899
	l = Fn18072(m, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72900
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72901
	n = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72903
	x = *(*int32)(unsafe.Add(a, uint32(n)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	if l == 0 {
		goto b
	}
	d = b + 20
	o = Fn18079(m, l, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72904
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	z = Fn12308(m, o, y)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72905
	aq = *(*int32)(unsafe.Add(a, _consts[57]))
	g = Fn15667(m, l3, aq, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72906
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72907
	as = Fn1709(m, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72908
	if as != 0 {
		goto g
	}
	p = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	au = *(*int32)(unsafe.Add(a, _consts[58]))
	q = Fn6387(m, c, l3, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	aw = *(*int32)(unsafe.Add(a, _consts[59]))
	r = Fn6387(m, c, l3, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if r != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72910
d:
	aC = Fn8461(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	D = aC
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aE
	m.G0 = b + 48
	return D
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72915
	goto d
g:
	p = g
	goto h
i:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72914
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72911
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	B = Fn5530(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72912
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = Fn12457(m, B, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 72913
	aA = Fn6066(m, c, q, C, r, z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	D = aA
	goto k
}
func Fn6512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, x, b, y, h, i, z, j, A, n, d, B, c, C, D, E int32
	var k, F, G, o, H, p, q, I, J, K, r, L, e, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, l, Z, aa, ab, ac, ad, s int32
	var t, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, u, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, v, aA, aB, aC, aD, f, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, w, aS, aT int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = J, R, T, aa, ac, ae, ah, an, ar, ax, aB, aI, aK, aN
	g = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 74829
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74830
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	i = Fn20799(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74832
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	j = Fn19197(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74833
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74835
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if h == 0 {
		goto b
	}
	d = Fn15613(m, h, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74836
	c = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74837
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74838
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	k = Fn15667(m, d, E, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[62]))
	o = Fn1952(m, k, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if o != 0 {
		goto g
	}
	p = 74842
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if o != 0 {
		goto i
	}
	q = 45088
j:
	I = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	J = Fn1723(m, c, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74843
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	L = *(*int32)(unsafe.Add(a, _consts[64]))
	e = Fn15667(m, d, L, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74844
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	O = Fn1708(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74845
	Q = *(*int32)(unsafe.Add(a, _consts[65]))
	R = Fn1723(m, c, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74846
	T = Fn1723(m, c, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74847
	V = Fn20800(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74848
	X = Fn20800(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = X + -2
	if l < 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 74849
	Z = *(*int32)(unsafe.Add(a, _consts[66]))
	aa = Fn1723(m, c, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74850
	ac = Fn1626(m, c, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74851
	if l == 1 {
		goto k
	}
	s = 40884
l:
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	ae = Fn1723(m, c, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 74852
	ag = *(*int32)(unsafe.Add(a, _consts[67]))
	ah = Fn1723(m, c, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 74853
	aj = *(*int32)(unsafe.Add(a, _consts[54]))
	ak = Fn15667(m, d, aj, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74854
	am = *(*int32)(unsafe.Add(a, _consts[68]))
	an = Fn1723(m, c, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74855
	ap = *(*int32)(unsafe.Add(a, _consts[54]))
	u = Fn15667(m, d, ap, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74856
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	ar = Fn1723(m, c, u)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74857
	at = *(*int32)(unsafe.Add(a, _consts[69]))
	au = Fn15667(m, d, at, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74858
	aw = *(*int32)(unsafe.Add(a, _consts[70]))
	ax = Fn1723(m, c, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74859
	az = *(*int32)(unsafe.Add(a, _consts[69]))
	v = Fn15667(m, d, az, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74860
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	aB = Fn1723(m, c, v)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74861
	aD = *(*int32)(unsafe.Add(a, _consts[71]))
	f = Fn15667(m, d, aD, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74862
	aF = Fn1708(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74863
	aH = *(*int32)(unsafe.Add(a, _consts[72]))
	aI = Fn1723(m, c, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74864
	aK = Fn1723(m, c, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 74865
	aM = *(*int32)(unsafe.Add(a, _consts[73]))
	aN = Fn1723(m, c, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74866
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aP = Fn1573(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	w = aP
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aS
	m.G0 = b + 32
	return w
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
a:
	return 0
f:
	aR = *(*int32)(unsafe.Add(a, _consts[74]))
	w = aR
	goto o
g:
	p = 74841
	goto h
i:
	q = 45084
	goto j
k:
	s = 40880
	goto l
}
func Fn7141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, b, ac, D, ad, g, ae, af, n, d, ag, ah, ai, o, h int32
	var aj, E, ak, F, p, q, al, am, an, G, H, I, ao, J, ap, r int32
	var aq, ar, as, s, t, u, at, v, e, au, av, aw, i, ax, K, ay int32
	var L, w, x, az, aA, aB, N, O, P, aC, y, aD, aE, aF, Q, R int32
	var aG, z, aH, A, aI, S, j, aJ, B, aK, aL, aM, aN int32
	var k, T, c, l, U, V, C, W, f, X, Y, Z, aO float64
	aa = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 868614185943044
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	k = Fn7132(m, D, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 202241
	g = Fn22911(m, 83101624)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202242
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	T = float64(0)
	Fn13485(m, g, T, T)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202244
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto b
	}
	d = Fn3477(m, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202245
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202246
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(ah < ai) == 0 {
		s = g
		goto i
	}
	o = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202247
	h = Fn3478(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202250
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[23]))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	F = ak << 3
	p = *(*int32)(unsafe.Add(a, uint32(E+F)+16))
	if uint32(p+-7665) < 168 {
		goto e
	}
	if uint32(p+-7835) < 4294965232 {
		goto e
	}
	if 1785 < uint32(p+-5855) {
		G = h
		H = E
		I = F
		goto k
	}
e:
	q = Fn25607(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, _consts[23]))
	G = q
	H = an
	I = am << 3
k:
	ao = *(*int32)(unsafe.Add(a, uint32(H+I)+228))
	J = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, G, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202252
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	if o == 0 {
		goto b
	}
	r = Fn13586(m, o, J)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202246
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ar < as {
		o = r
		goto j
	}
	s = r
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202254
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == 0 {
		goto b
	}
	u = Fn6848(m, t, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202256
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if v == 0 {
		goto b
	}
	e = Fn3477(m, v)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202257
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202258
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if av < aw {
		goto l
	}
	W = float64(0)
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202265
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	if u == Q {
		goto b
	}
	R = Fn13583(m, u, float64(0), W)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202267
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	if s == 0 {
		goto b
	}
	z = Fn13586(m, s, R)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202268
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if A == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	f = float64(100)
	if base.F64_ne(f, f) != 0 {
		Y = f
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto c
	}
	Z = k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202270
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	if z == S {
		goto b
	}
	j = Fn13583(m, z, base.F64_mul(base.F64_convert_i32_s(aI), float64(20)), Z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202271
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	B = Fn22911(m, 82797704)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202272
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202273
	aO = *(*float64)(unsafe.Add(a, uint32(j)+8))
	Fn6762(m, B, j, base.F64_mul(aO, float64(0.5)), float64(0))
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aM
		m.G0 = b + 32
		return B
	}
a:
	return 0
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
l:
	c = float64(0)
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202259
	i = Fn3478(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202262
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[23]))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	L = ay << 3
	w = *(*int32)(unsafe.Add(a, uint32(K+L)+16))
	if uint32(w+-7665) < 168 {
		goto g
	}
	if uint32(w+-7835) < 4294965232 {
		goto g
	}
	if 1785 < uint32(w+-5855) {
		N = i
		O = K
		P = L
		goto p
	}
g:
	x = Fn25607(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	aB = *(*int32)(unsafe.Add(a, _consts[23]))
	N = x
	O = aB
	P = aA << 3
p:
	aC = *(*int32)(unsafe.Add(a, uint32(O+P)+228))
	y = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, N, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202263
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if y == 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(y)+16))
	if base.F64_ne(c, c) != 0 {
		V = c
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto d
	}
	C = l
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202258
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aE < aF {
		c = C
		goto o
	}
	W = base.F64_mul(C, float64(0.5))
	goto m
h:
	C = V
	goto q
d:
	if base.F64_ge(c, l) != 0 {
		goto r
	}
	U = l
s:
	V = U
	goto h
r:
	U = c
	goto s
f:
	Z = Y
	goto n
c:
	if base.F64_ge(f, k) != 0 {
		goto t
	}
	X = k
u:
	Y = X
	goto f
t:
	X = f
	goto u
}
func Fn7186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, aa, b, ab, o, p, f, ac, g, ad, D, ae, E, q, r, af int32
	var ag, ah, F, G, H, ai, h, aj, s, i, ak, I, al, J, t, u int32
	var am, an, ao, K, L, N, ap, j, aq, v, e, ar, as, at, au, av int32
	var aw, w, O, ax, x, ay, y, z, az, A, aA, P, Q, k, aB, B int32
	var aC, aD, aE, aF int32
	var R, C, c, d, aG, aH, l, S, T, U, n, V, W, X, Y, aI float64
	var aJ float64
	_ = as
	Z = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 870078769790979
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == Z {
		goto a
	}
	R = float64(0)
	p = o
	C = float64(30)
	c = R
	d = R
	f = 0
i:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ac <= f {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202582
	g = Fn3618(m, p, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202585
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	E = ae << 3
	q = *(*int32)(unsafe.Add(a, uint32(D+E)+16))
	if uint32(q+-7665) < 168 {
		goto e
	}
	if uint32(q+-7835) < 4294965232 {
		goto e
	}
	if 1785 < uint32(q+-5855) {
		F = g
		G = D
		H = E
		goto k
	}
e:
	r = Fn25607(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = *(*int32)(unsafe.Add(a, _consts[23]))
	F = r
	G = ah
	H = ag << 3
k:
	ai = *(*int32)(unsafe.Add(a, uint32(G+H)+228))
	h = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, F, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202587
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto a
	}
	i = Fn3618(m, s, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202590
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[23]))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	J = al << 3
	t = *(*int32)(unsafe.Add(a, uint32(I+J)+16))
	if uint32(t+-7665) < 168 {
		goto f
	}
	if uint32(t+-7835) < 4294965232 {
		goto f
	}
	if 1785 < uint32(t+-5855) {
		K = i
		L = I
		N = J
		goto l
	}
f:
	u = Fn25607(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if u == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = *(*int32)(unsafe.Add(a, _consts[23]))
	K = u
	L = ao
	N = an << 3
l:
	ap = *(*int32)(unsafe.Add(a, uint32(L+N)+228))
	j = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, K, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202591
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202592
	if h == 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(j)+16))
	aH = *(*float64)(unsafe.Add(a, uint32(h)+16))
	l = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_ne(c, c) != 0 {
		T = c
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto c
	}
	U = l
m:
	n = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_ne(d, d) != 0 {
		W = d
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(n, float64(0)) != 0 {
		goto d
	}
	X = n
n:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202581
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if v != 0 {
		p = v
		C = base.F64_add(C, base.F64_add(aG, aH))
		c = U
		d = X
		f = f + 1
		goto i
	}
a:
	Fn22909(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 202593
	e = Fn22911(m, 82797704)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202594
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819591429226496
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 819660148703232
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	Y = base.F64_add(d, c)
	Fn13485(m, e, Y, C)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4503599627370496
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_mul(Y, float64(0.5))
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202596
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if w == av {
		goto a
	}
	O = Fn6848(m, w, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202597
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	x = Fn6700(m, e, O)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202599
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	if y == 0 {
		goto a
	}
	z = Fn6611(m, y, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202600
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if A == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202601
	aA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	if z == P {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202603
	aI = *(*float64)(unsafe.Add(a, uint32(z)+16))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	if x == Q {
		goto a
	}
	k = Fn6770(m, x, float64(0), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_s(aA), float64(20)), float64(40)), aI))
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202604
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	B = Fn22911(m, 82797704)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202606
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if k == 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(k)+8))
	Fn6762(m, B, k, base.F64_mul(aJ, float64(0.5)), float64(0))
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aE
		m.G0 = b + 64
		return B
	}
b:
	return 0
g:
	U = T
	goto m
c:
	if base.F64_ge(c, l) != 0 {
		goto o
	}
	S = l
p:
	T = S
	goto g
o:
	S = c
	goto p
h:
	X = W
	goto n
d:
	if base.F64_ge(d, n) != 0 {
		goto q
	}
	V = n
r:
	W = V
	goto h
q:
	V = d
	goto r
}
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, E, b, F, G, H, I, g, J, h, K, L, N, k, O, l int32
	var s, P, t, c, Q, u, R, e, S, v, T, d, U, w, V, W int32
	var X, Y, Z, aa, ab, x, n, y, ac, o, z, i, ad, ae, af, ag int32
	var j, ah, ai, aj, ak, A, al, p, am, B, C, an, f, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax int32
	var D int64
	var ay, az, aA, aB, q, aC, aD float64
	r = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 876276407599109
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if l1 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204025
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	G = *(*int32)(unsafe.Add(a, _consts[23]))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+184))
	g = m.T0[I].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204027
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[23]))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+228))
	k = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204029
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto b
	}
	ay = *(*float64)(unsafe.Add(a, uint32(k)+40))
	if base.F64_ne(ay, float64(2.2250738585072014e-308)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204031
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l == 0 {
		goto b
	}
	s = Fn6602(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204032
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	c = Fn6904(m, s, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204033
	u = Fn7302(m, l0, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204034
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204035
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	e = Fn12188(m, l2, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204036
	v = Fn7303(m, l0, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204038
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	d = Fn12188(m, l3, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204039
	if e == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204040
	if d == 0 {
		goto b
	}
	az = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204041
	if c == 0 {
		goto b
	}
	aA = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204042
	Fn6911(m, c, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204043
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	q = base.F64_mul(base.F64_add(az, aA), float64(0.5))
	Fn6907(m, c, aB, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204044
	aC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Fn6907(m, c, aC, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204045
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+120))
	m.T0[aa].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204047
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if n == x {
		goto b
	}
	y = Fn6602(m, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204049
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if o == 0 {
		goto b
	}
	i = Fn6602(m, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204051
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[23]))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+224))
	j = m.T0[ag].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204053
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[23]))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+104))
	A = m.T0[ak].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204054
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	p = Fn6906(m, y, z, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204055
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = Fn6598(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204057
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	if p == 0 {
		goto b
	}
	f = Fn6901(m, p, B, C)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204058
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204059
	Fn6907(m, f, aD, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204060
	Fn6911(m, f, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 204061
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	au = *(*int32)(unsafe.Add(a, uint32(at+ar<<3)+120))
	m.T0[au].(func(*base.Module, int32, int32))(m, l1, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aw
	m.G0 = b + 48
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
func Fn7398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, F, b, G, t, H, I, J, K, f, L, g, o, u, N, O int32
	var P, d, Q, v, h, R, i, S, p, j, w, k, T, U, V, W int32
	var x, X, q, Y, l, Z, y, aa, ab, z, r, A, ac, B, ad, ae int32
	var af, c, n, ag, e, ah, C, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar int32
	var s int64
	var as, at, au, av, aw, ax, ay, az, D, aA float64
	_ = E
	E = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 902067686211590
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	as = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	t = Fn12063(m, as)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210030
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210031
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	I = *(*int32)(unsafe.Add(a, _consts[23]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+192))
	f = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l1, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210032
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210034
	u = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+228))
	d = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210035
	if d == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210036
	at = *(*float64)(unsafe.Add(a, uint32(d)+40))
	if base.F64_ne(at, float64(2.2250738585072014e-308)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210037
	h = Fn22911(m, 83102656)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210038
	au = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	av = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_add(av, float64(6))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210039
	i = Fn22911(m, 83102656)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 210040
	aw = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	ax = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = ax
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210041
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210043
	j = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if j == 0 {
		goto b
	}
	k = Fn17739(m, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210045
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[23]))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+104))
	x = m.T0[W].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210046
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	q = Fn6906(m, j, w, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210048
	if q == 0 {
		goto b
	}
	l = Fn6897(m, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210049
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	aa = Fn12477(m, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210051
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if r == 0 {
		goto b
	}
	A = Fn6992(m, r, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210052
	B = Fn6598(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210054
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	if l == 0 {
		goto b
	}
	ae = Fn6901(m, l, A, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = ae
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 210055
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210056
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = Fn12188(m, l2, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 210057
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210058
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	e = Fn12188(m, l3, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210059
	if e == C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210060
	if c == 0 {
		goto b
	}
	ay = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210061
	Fn6911(m, c, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210062
	if n == 0 {
		goto b
	}
	az = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210063
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	D = base.F64_add(ay, float64(-14))
	Fn6907(m, c, az, D)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210064
	aA = *(*float64)(unsafe.Add(a, uint32(e)+8))
	Fn6907(m, c, aA, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210065
	Fn6911(m, c, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 210067
	if f == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[23]))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+120))
	m.T0[ao].(func(*base.Module, int32, int32))(m, f, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	m.G0 = b + 48
	return
a:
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
}
func Fn7525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, b, H, I, J, K, d, L, f, N, O, P, g, Q, l int32
	var c, R, S, T, U, n, o, V, W, X, Y, Z, p, q, aa, x int32
	var h, ab, r, s, ac, y, i, ad, t, z, ae, u, A, j, af, ag int32
	var ah, ai, k, aj, ak, al, am, B, an, v, ao, C, D, ap, e, aq int32
	var ar, as, at, au, av, aw, ax, ay, az int32
	var w, E int64
	var aA, aB, aC float64
	F = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 905568084557830
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	if l1 == F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210845
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	I = *(*int32)(unsafe.Add(a, _consts[23]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+184))
	d = m.T0[K].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210847
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+228))
	g = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210848
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210849
	aA = *(*float64)(unsafe.Add(a, uint32(g)+40))
	if base.F64_ne(aA, float64(2.2250738585072014e-308)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210850
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if c == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l == R {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l != S {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210852
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	T = Fn7485(m, c, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = T
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210858
	q = Fn6768(m, g, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210860
	if q == x {
		goto b
	}
	h = Fn6761(m, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210862
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if r == 0 {
		goto b
	}
	s = Fn7478(m, r, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210863
	if s == y {
		goto b
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210864
	aB = *(*float64)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn22911(m, 83102656)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210865
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = aB
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210867
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	if t == 0 {
		goto b
	}
	z = Fn6602(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210869
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if u == 0 {
		goto b
	}
	j = Fn6602(m, u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210871
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+224))
	k = m.T0[ai].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210873
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[23]))
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+104))
	B = m.T0[am].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210874
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	v = Fn6906(m, z, A, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210875
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	D = Fn6598(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210877
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if v == 0 {
		goto b
	}
	e = Fn6901(m, v, C, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210878
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210879
	Fn6911(m, e, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210880
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn6911(m, e, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210881
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<3)+120))
	m.T0[aw].(func(*base.Module, int32, int32))(m, l1, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ay
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210857
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Y = Fn7486(m, c, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = Y
	goto f
e:
	n = b + 24
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(n))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210853
	o = Fn22911(m, 82587408)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210854
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1610(m, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 210855
	Fn22925(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7964(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, af, b, ag, w, c, ah, ai, aj, o, ak, al, am, an, F, ao int32
	var x, ap, aq, G, ar, as, at, H, au, av, aw, ax, ay, az, aA, j int32
	var aB, p, y, aC, d, I, aD, aE, J, K, q, z, aF, e, L, aG int32
	var aH, N, O, r, A, aI, s, B, aJ, f, P, aK, aL, Q, R, C int32
	var g, aM, aN, aO, t, aP, aQ, aR, aS, S, aT, D, aU, aV, E, h int32
	var aW, aX, aY, u, aZ, a0, a1, a2, T, a3, U, a4, a5, a6, a7, k int32
	var a8, i, V, a9, ba, W, X, bb, bc, v, bd int32
	var be, bf, Y, bg, bh, Z, bi, bj, aa, l, ab, n, ac, bk, bl, ad float64
	ae = 0
	af = m.G0
	b = af - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 426133770207235
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if w == ae {
		goto a
	}
	c = Fn3477(m, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99218
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99219
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(ai < aj) == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99247
	o = Fn3478(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99249
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[23]))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+16))
	if 4294967293 < uint32(an+-5681) {
		x = o
		goto i
	}
	F = Fn25607(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if F == 0 {
		goto a
	}
	x = F
i:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aq = *(*int32)(unsafe.Add(a, _consts[75]))
	if ap != aq {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99250
	G = Fn7961(m, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if G != 0 {
		v = G
		goto d
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99219
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if as < at {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	au = *(*int32)(unsafe.Add(a, _consts[76]))
	if H == au {
		goto k
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	aw = *(*int32)(unsafe.Add(a, _consts[77]))
	if H == aw {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99220
	ax = Fn7965(m, l0, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99221
	az = Fn7965(m, l0, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99222
	j = Fn7947(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99223
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99225
	p = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto a
	}
	y = 0
	aC = m.G0
	d = aC - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	be = *(*float64)(unsafe.Add(a, uint32(p)+24))
	bf = *(*float64)(unsafe.Add(a, uint32(p)+16))
	Y = base.F64_sub(be, bf)
	if base.F64_ge(Y, float64(0)) == y {
		J = I
		K = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 103270
	aD = Fn1843(m, Y)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aE
	K = base.B2i32(aD == 0)
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = d + 16
	if K == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99227
	q = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto a
	}
	z = 0
	aF = m.G0
	e = aF - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	bg = *(*float64)(unsafe.Add(a, uint32(q)+24))
	bh = *(*float64)(unsafe.Add(a, uint32(q)+16))
	Z = base.F64_sub(bg, bh)
	if base.F64_ge(Z, float64(0)) == z {
		N = L
		O = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 103270
	aG = Fn1843(m, Z)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	N = aH
	O = base.B2i32(aG == 0)
n:
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = e + 16
	if O == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if r != 0 {
		goto o
	}
e:
	v = 0
d:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = bd
	m.G0 = b + 32
	return v
a:
	Fn22909(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	bb = *(*int32)(unsafe.Add(a, _consts[78]))
	v = bb
	goto d
o:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99228
	a8 = m.G0
	i = a8 - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	bk = *(*float64)(unsafe.Add(a, uint32(r)+24))
	bl = *(*float64)(unsafe.Add(a, uint32(r)+16))
	ad = base.F64_sub(bk, bl)
	if base.F64_ge(ad, float64(0)) == k {
		W = V
		X = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 103270
	a9 = Fn1843(m, ad)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	W = ba
	X = base.B2i32(a9 == 0)
p:
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = i + 16
	if X != 0 {
		v = k
		goto d
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99234
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if C == 0 {
		goto a
	}
	g = Fn3477(m, C)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99235
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99236
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(aN < aO) == 0 {
		goto e
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99237
	t = Fn3478(m, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99239
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[23]))
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR<<3)+16))
	if 4294967293 < uint32(aS+-5681) {
		D = t
		goto r
	}
	S = Fn25607(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if S == 0 {
		goto a
	}
	D = S
r:
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aV = *(*int32)(unsafe.Add(a, _consts[75]))
	if aU != aV {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99241
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	if E == 0 {
		goto a
	}
	h = Fn3477(m, E)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99242
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99243
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aX < aY {
		goto t
	}
	ac = float64(0)
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99246
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if base.F64_eq(base.F64_abs(ac), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto c
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99236
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(a6 < a7) == 0 {
		goto e
	}
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99229
	A = Fn7944(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99230
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if A == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99232
	s = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if s == 0 {
		goto a
	}
	B = 0
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	bi = *(*float64)(unsafe.Add(a, uint32(s)+24))
	bj = *(*float64)(unsafe.Add(a, uint32(s)+16))
	aa = base.F64_sub(bi, bj)
	if base.F64_ge(aa, float64(0)) == B {
		Q = P
		R = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 103270
	aK = Fn1843(m, aa)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = aL
	R = base.B2i32(aK == 0)
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = f + 16
	if R != 0 {
		goto e
	}
	goto c
t:
	l = float64(0)
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99244
	u = Fn3478(m, h)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99245
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if u == 0 {
		n = l
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[23]))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a0+a1<<3)+16))
	if a2&-2 == 750 {
		U = u
		goto x
	}
	T = Fn25607(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if T == 0 {
		n = l
		goto f
	}
	U = T
x:
	ab = *(*float64)(unsafe.Add(a, uint32(U)+8))
	if base.F64_gt(ab, float64(0)) == 0 {
		n = l
		goto f
	}
	n = base.F64_add(l, ab)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99243
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a4 < a5 {
		l = n
		goto w
	}
	ac = n
	goto u
}
func Fn8024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, F, b, G, e, H, I, l, c, J, K, L, g, N, O, P int32
	var Q, R, r, s, S, t, h, n, u, v, T, d, U, V, W, X int32
	var w, Y, Z, aa, ab, i, ac, o, ad, x, j, ae, y, af, ag, f int32
	var k, ah, z, ai, aj, ak, A, al, am, an, ao, ap, aq, ar, as, at int32
	var au int32
	var B int64
	var p, C, D, av, aw, ax, ay, az, aA, E float64
	q = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 706835652804614
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == q {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	if H != 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if I == 0 {
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164575
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(e)+56))
	c = Fn3477(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164577
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(K < L) == 0 {
		goto c
	}
	if base.F64_gt(p, float64(0)) != 0 {
		goto g
	}
	C = float64(91)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164578
	g = Fn3478(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164579
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164580
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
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
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = at
	m.G0 = b + 48
	return
a:
	return
g:
	C = base.F64_mul(base.F64_mul(base.F64_add(p, float64(1)), float64(140)), float64(0.5))
	goto d
h:
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if uint32(R+-6843) < 4294967294 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164580
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	h = g
	n = r
j:
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	if n == 0 {
		goto b
	}
	v = Fn7996(m, n, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164583
	d = Fn8025(m, l0, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164584
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164585
	V = *(*int32)(unsafe.Add(a, _consts[23]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+184))
	w = m.T0[X].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164587
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+152))
	i = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164588
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o == 0 {
		goto b
	}
	if base.F64_ne(p, float64(0)) != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ad != 1 {
		goto e
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164589
	j = Fn22911(m, 83102656)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	D = float64(0)
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = D
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = D
	f = j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164593
	k = Fn22911(m, 83039216)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164594
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if f == 0 {
		goto b
	}
	ax = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164595
	if i == 0 {
		goto b
	}
	ay = *(*float64)(unsafe.Add(a, uint32(i)+8))
	az = *(*float64)(unsafe.Add(a, uint32(f)+16))
	aA = *(*float64)(unsafe.Add(a, uint32(i)+16))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164596
	E = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_sub(az, base.F64_mul(aA, E))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_sub(ax, base.F64_mul(ay, E))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164597
	ai = *(*int32)(unsafe.Add(a, _consts[23]))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+192))
	A = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l1, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164598
	an = *(*int32)(unsafe.Add(a, _consts[23]))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<3)+148))
	m.T0[ap].(func(*base.Module, int32, int32))(m, d, A)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164577
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ar < as {
		goto d
	}
	goto c
i:
	s = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164580
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	if s == 0 {
		goto b
	}
	h = s
	n = t
	goto j
e:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164592
	av = *(*float64)(unsafe.Add(a, uint32(h)+24))
	aw = *(*float64)(unsafe.Add(a, uint32(h)+32))
	af = Fn8022(m, C, base.F64_mul(base.F64_add(av, aw), float64(0.5)))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = af
	goto k
}
func Fn8087(m *base.Module) {
	a := m.M
	var P, Q, b, R, h, S, T, d, U, V, i, j, W, k, X, l int32
	var n, Y, E, Z, o, p, aa, q, ab, ac, c, ad, ae, r, s, F int32
	var af, f, ag, t, u, G, ah, H, ai, v, w, I, aj, ak, x, y int32
	var J, al, am, g, an, ao, ap, z, aq, ar, e, as, at, A, B, K int32
	var au, L, av, C, D, N, aw, O, ax, ay, az int32
	P = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181137
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	h = Fn8102(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181138
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181139
	d = Fn22907(m, 82492552, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181140
	V = 0
	i = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == V {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181141
	if j < 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W <= j {
		goto a
	}
	k = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(k+j<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181142
	X = 0
	l = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == X {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181143
	if n < 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y <= n {
		goto a
	}
	E = 2
	*(*int32)(unsafe.Add(a, uint32(k+n<<(uint(E)%32)))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181144
	Z = 0
	o = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == Z {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181145
	if p < 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa <= p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+p<<2))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181146
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn8037(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181147
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181148
	c = Fn22907(m, 82492552, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181149
	ae = 0
	r = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == ae {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181150
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	if s < F {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af <= s {
		goto a
	}
	f = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(f+s<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181151
	ag = 0
	t = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if t == ag {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181152
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	if u < G {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah <= u {
		goto a
	}
	H = 2
	*(*int32)(unsafe.Add(a, uint32(f+u<<(uint(H)%32)))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181153
	ai = 0
	v = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == ai {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181154
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if w < I {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj <= w {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+w<<2))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181155
	ak = 0
	x = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if x == ak {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181156
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	if y < J {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al <= y {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+y<<2))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181158
	am = 0
	g = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == am {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[23]))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<3)+72))
	z = m.T0[ap].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181159
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	if z == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181160
	e = Fn22907(m, 82492552, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181161
	at = 0
	A = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if A == at {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181162
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	if B < K {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if au <= B {
		goto a
	}
	L = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(L+B<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181163
	av = 0
	C = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if C == av {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181164
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if D < N {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aw <= D {
		goto a
	}
	O = 2
	*(*int32)(unsafe.Add(a, uint32(L+D<<(uint(O)%32)))) = O
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ax
	m.G0 = b + 32
	return
c:
	return
a:
	Fn22930(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, b, O, d, P, Q, g, c, o, p, u, v, e, R, S int32
	var h, T, i, U, V, W, X, w, Y, x, q, Z, aa, y, z, A int32
	var B, ab, ac, f, ad, ae, j, af, k, l, ag, ah, ai, aj, C, ak int32
	var D, E, n, al, am, an, ao, F, ap, G, r, aq, ar, H, as, at int32
	var au int32
	var s int64
	var av, aw, I, ax, ay, az, aA, aB, aC, J, t, aD, K, aE, aF, aG float64
	var aH float64
	_, _, _ = L, Z, aq
	L = 0
	N = m.G0
	b = N - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 786193763532806
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	d = Fn22911(m, 82646704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183052
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183053
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if g == 0 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(g)+16))
	aw = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	I = base.F64_sub(aw, av)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183055
	if c == 0 {
		goto b
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183056
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u < p {
		goto e
	}
	v = p
f:
	if v < 1 {
		goto c
	}
	e = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183057
	R = Fn3618(m, c, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183058
	h = Fn22911(m, 83102656)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183059
	ay = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	i = Fn3618(m, c, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183061
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[23]))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if X&-2 == 750 {
		x = i
		goto i
	}
	w = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	x = w
i:
	az = *(*float64)(unsafe.Add(a, uint32(x)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183062
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183063
	aA = *(*float64)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_sub(ay, base.F64_mul(aB, base.F64_div(base.F64_sub(az, aA), I)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_mul(base.F64_div(ax, base.F64_convert_i32_s(p)), base.F64_add(base.F64_convert_i32_u(e), float64(0.5)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183065
	if d == 0 {
		goto b
	}
	Z = Fn3413(m, d, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183056
	y = e + 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z < A {
		goto j
	}
	B = A
k:
	if y < B {
		e = y
		goto g
	}
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = at
	m.G0 = b + 48
	return d
a:
	return 0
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
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ab == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183066
	if c == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ac < 1 {
		goto c
	}
	f = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183067
	ad = Fn3618(m, c, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183068
	j = Fn22911(m, 83102656)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183070
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = Fn3618(m, o, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183072
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[23]))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+16))
	if aj&-2 == 750 {
		D = l
		goto n
	}
	C = Fn25607(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	D = C
n:
	aC = *(*float64)(unsafe.Add(a, uint32(D)+8))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183074
	if k == E {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(k)+24))
	t = *(*float64)(unsafe.Add(a, uint32(k)+16))
	if base.F64_ne(J, t) != 0 {
		goto o
	}
	K = float64(0)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183075
	aE = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	n = Fn3618(m, c, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183077
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if n == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[23]))
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+16))
	if ao&-2 == 750 {
		G = n
		goto q
	}
	F = Fn25607(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	G = F
q:
	aF = *(*float64)(unsafe.Add(a, uint32(G)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183078
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183079
	aG = *(*float64)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_sub(aE, base.F64_mul(aH, base.F64_div(base.F64_sub(aF, aG), I)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183081
	if d == 0 {
		goto b
	}
	aq = Fn3413(m, d, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
m:
	H = f + 1
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H < as {
		f = H
		goto l
	}
	goto c
e:
	v = u
	goto f
j:
	B = z
	goto k
o:
	aD = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	K = base.F64_add(base.F64_mul(aD, base.F64_div(base.F64_sub(aC, t), base.F64_sub(J, t))), float64(0))
	goto p
}
func Fn8343(m *base.Module) {
	a := m.M
	var D, E, b, F, G, H, d, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, r, ac, s, h, ad, i int32
	var j, t, u, v, ae, w, af, ag, x, ah, y, ai, e, aj, ak, k int32
	var al, am, l, an, n, ao, z, ap, aq, ar, f, as, g, at, au, o int32
	var av, aw, p, ax, q, ay, A, az, aA, aB, aC, aD, aE, c, aF, B int32
	var aG, C, aH, aI, aJ, aK, aL, aM int32
	_, _, _ = aq, aA, aK
	D = 0
	E = m.G0
	b = E - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 3
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 63479
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = Fn25510(m, 82575928)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = Fn22907(m, G, 18)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[93]))
	K = *(*int32)(unsafe.Add(a, _consts[94]))
	L = *(*int32)(unsafe.Add(a, _consts[95]))
	N = *(*int32)(unsafe.Add(a, _consts[96]))
	O = *(*int32)(unsafe.Add(a, _consts[97]))
	P = *(*int32)(unsafe.Add(a, _consts[98]))
	Q = *(*int32)(unsafe.Add(a, _consts[99]))
	R = *(*int32)(unsafe.Add(a, _consts[100]))
	S = *(*int32)(unsafe.Add(a, _consts[101]))
	T = *(*int32)(unsafe.Add(a, _consts[102]))
	U = *(*int32)(unsafe.Add(a, _consts[103]))
	V = *(*int32)(unsafe.Add(a, _consts[104]))
	W = *(*int32)(unsafe.Add(a, _consts[105]))
	X = *(*int32)(unsafe.Add(a, _consts[106]))
	Y = *(*int32)(unsafe.Add(a, _consts[107]))
	Z = *(*int32)(unsafe.Add(a, _consts[108]))
	aa = *(*int32)(unsafe.Add(a, _consts[109]))
	ab = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+60))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+56))) = Y
	*(*int32)(unsafe.Add(a, uint32(b+52))) = X
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b+44))) = V
	*(*int32)(unsafe.Add(a, uint32(b+40))) = U
	*(*int32)(unsafe.Add(a, uint32(b+36))) = T
	*(*int32)(unsafe.Add(a, uint32(b+32))) = S
	*(*int32)(unsafe.Add(a, uint32(b+28))) = R
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = P
	r = 16
	*(*int32)(unsafe.Add(a, uint32(b+r))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	ac = m.G0
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = ac - r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	if s < 1 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = (d + 15) & -4
	j = ad
	t = s
d:
	u = 4
	v = j + u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	w = t + -1
	if w != 0 {
		i = i + u
		j = v
		t = w
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63480
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	af = Fn3469(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 63481
	x = Fn8438(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63482
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	y = Fn8438(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63483
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	e = Fn22911(m, 82569200)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63484
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	Fn1584(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63485
	k = Fn1572(m, e, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63487
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	if k == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[112]))
	l = Fn1572(m, k, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63489
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	if l == 0 {
		goto b
	}
	n = Fn1572(m, l, y)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63491
	if n == z {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[113]))
	aq = Fn1572(m, n, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 63492
	f = Fn1573(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63493
	g = Fn22911(m, 82569200)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63494
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	Fn1584(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63495
	o = Fn1572(m, g, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63497
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	if o == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[115]))
	p = Fn1572(m, o, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63499
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	if p == 0 {
		goto b
	}
	q = Fn1572(m, p, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63501
	if q == A {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[116]))
	aA = Fn1572(m, q, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63502
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = Fn1573(m, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 63503
	c = Fn22911(m, 82755664)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63504
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	B = Fn22911(m, 82866848)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 63505
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
		C = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(C)
		aH = *(*int32)(unsafe.Add(a, _consts[3]))
		aI = *(*int32)(unsafe.Add(a, _consts[4]))
		aJ = base.I32_div_s(c-aI, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(aH+aJ))) = uint8(C)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
		aK = 0
		*(*int32)(unsafe.Add(a, _consts[118])) = c
		aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int32)(unsafe.Add(a, _consts[0])) = aL
		m.G0 = b + 112
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, c, u, v, w, i, x, d, y, z, j, A, f int32
	var B, k, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, l, n, V, W, X, Y, g, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, h, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var e, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, o, aO, aP, aQ, aR, aS, p, aT, aU int32
	var q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r, F, H, L, O, R, T, W, ab, ad, ag, al, an, aq, ax, az
	_, _, _ = aF, aL, aP
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 278249456271364
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64786
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64787
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64788
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	w = *(*int32)(unsafe.Add(a, _consts[119]))
	i = Fn15668(m, l2, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64789
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn5512(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64790
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	z = *(*int32)(unsafe.Add(a, _consts[120]))
	j = Fn15668(m, l2, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	f = Fn5512(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64792
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if d == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64793
	C = Fn1709(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64794
	E = *(*int32)(unsafe.Add(a, _consts[121]))
	F = Fn1723(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64795
	H = Fn1723(m, c, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	l = 89311708
	n = 64796
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = Fn1723(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64802
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Y = *(*int32)(unsafe.Add(a, _consts[122]))
	g = Fn15667(m, l2, Y, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64803
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	aa = *(*int32)(unsafe.Add(a, _consts[123]))
	ab = Fn1723(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64804
	ad = Fn1723(m, c, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64805
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	af = *(*int32)(unsafe.Add(a, _consts[124]))
	ag = Fn1723(m, c, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64806
	ai = *(*int32)(unsafe.Add(a, _consts[125]))
	h = Fn15667(m, l2, ai, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64807
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	ak = *(*int32)(unsafe.Add(a, _consts[70]))
	al = Fn1723(m, c, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64808
	an = Fn1723(m, c, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64809
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ap = *(*int32)(unsafe.Add(a, _consts[126]))
	aq = Fn1723(m, c, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64810
	as = *(*int32)(unsafe.Add(a, _consts[71]))
	e = Fn15668(m, l2, as, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64811
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	au = Fn1708(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64812
	aw = *(*int32)(unsafe.Add(a, _consts[127]))
	ax = Fn1723(m, c, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64813
	az = Fn1723(m, c, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64814
	aB = *(*int32)(unsafe.Add(a, _consts[128]))
	aC = Fn15667(m, l2, aB, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64815
	aE = *(*int32)(unsafe.Add(a, _consts[129]))
	aF = Fn1723(m, c, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64816
	aH = *(*int32)(unsafe.Add(a, _consts[54]))
	aI = Fn15667(m, l2, aH, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64817
	aK = *(*int32)(unsafe.Add(a, _consts[68]))
	aL = Fn1723(m, c, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64818
	aN = *(*int32)(unsafe.Add(a, _consts[54]))
	o = Fn15667(m, l2, aN, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64819
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	aP = Fn1723(m, c, o)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 64820
	aR = Fn1573(m, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	p = aR
k:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aT
	m.G0 = b + 32
	return p
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	K = *(*int32)(unsafe.Add(a, _consts[121]))
	L = Fn1723(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64798
	O = Fn1723(m, c, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64799
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[130]))
	R = Fn1723(m, c, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64800
	T = Fn1723(m, c, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = 89313588
	n = 64801
	goto f
e:
	J = *(*int32)(unsafe.Add(a, _consts[131]))
	p = J
	goto k
}
func Fn10004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, B, b, C, D, E, F, d, G, g, H, I, J, h, K, i int32
	var L, N, O, e, P, j, Q, R, S, k, T, f, U, r, c, V int32
	var l, n, W, X, Y, Z, v, aa, ab, ac, ad, ae, s, af, o, p int32
	var ag, w, ah, x, ai, aj, ak, al, q, y, am, an, ao, ap, z, aq int32
	var A, ar, as, at, au, av, aw int32
	var t int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF float64
	u = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 752916356923399
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	if l1 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175303
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+184))
	d = m.T0[F].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175305
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[23]))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+152))
	h = m.T0[J].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175307
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[23]))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+152))
	e = m.T0[O].(func(*base.Module, int32, int32) int32)(m, i, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175309
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[23]))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+152))
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, j, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	f = Fn10005(m, l0, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175311
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	ax = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175312
	if k == 0 {
		goto b
	}
	ay = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175313
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175315
	az = *(*float64)(unsafe.Add(a, uint32(e)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if r == 0 {
		goto b
	}
	c = Fn12079(m, r, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175316
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = Fn22911(m, 83039216)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175317
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = az
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = base.F64_mul(base.F64_sub(ax, ay), float64(0.5))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175318
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175319
	X = *(*int32)(unsafe.Add(a, _consts[23]))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+192))
	v = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175321
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	if l == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+148))
	m.T0[ad].(func(*base.Module, int32, int32))(m, l, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175322
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	if h == 0 {
		goto b
	}
	aB = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175323
	aC = *(*float64)(unsafe.Add(a, uint32(e)+16))
	aD = *(*float64)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	s = Fn13052(m, c, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175324
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	p = Fn22911(m, 83039216)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175325
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_add(aD, aC)
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = base.F64_mul(base.F64_sub(aA, aB), float64(0.5))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175327
	if s == 0 {
		goto b
	}
	w = Fn12994(m, s, p)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175329
	if o == x {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[23]))
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+148))
	m.T0[ak].(func(*base.Module, int32, int32))(m, o, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aF = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175330
	y = Fn12063(m, base.F64_mul(base.F64_sub(aF, aE), float64(0.5)))
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175331
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	an = *(*int32)(unsafe.Add(a, _consts[23]))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<3)+192))
	z = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 175333
	if q == A {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+148))
	m.T0[at].(func(*base.Module, int32, int32))(m, q, z)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = av
	m.G0 = b + 48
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
a:
	return
}
func Fn10066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, u, v, f, w, e, x, y, z, A, g int32
	var h, i, j, B, C, D, E, F, G, H, I, J, k, K, L, N int32
	var O, P, Q, R, l, S, T, U, V, W, X, Y, d, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, n, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, o, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW int32
	var p int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = q, C, E, H, L, P, T, W, ab, ad, ay, aE, aK, aO, aR
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 302739359793156
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70488
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70489
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70490
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	v = *(*int32)(unsafe.Add(a, _consts[61]))
	f = Fn15667(m, l2, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70491
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	e = Fn5742(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70492
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = *(*int32)(unsafe.Add(a, _consts[132]))
	z = Fn15667(m, l2, y, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70493
	g = 89354172
	h = 89352968
	i = 70495
	j = 70494
f:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = Fn1723(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	E = Fn1723(m, c, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = Fn1723(m, c, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70499
	J = *(*int32)(unsafe.Add(a, _consts[119]))
	k = Fn15668(m, l2, J, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	L = Fn1723(m, c, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70501
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = *(*int32)(unsafe.Add(a, _consts[130]))
	P = Fn1723(m, c, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70502
	R = *(*int32)(unsafe.Add(a, _consts[120]))
	l = Fn15668(m, l2, R, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70503
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	T = Fn1723(m, c, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	V = *(*int32)(unsafe.Add(a, _consts[133]))
	W = Fn1723(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70505
	Y = *(*int32)(unsafe.Add(a, _consts[69]))
	d = Fn15667(m, l2, Y, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	aa = *(*int32)(unsafe.Add(a, _consts[70]))
	ab = Fn1723(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70507
	ad = Fn1723(m, c, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70509
	if e == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[134]))
	ag = Fn1714(m, e, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70510
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ai = *(*int32)(unsafe.Add(a, _consts[135]))
	aj = Fn1736(m, d, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70511
	al = *(*int32)(unsafe.Add(a, _consts[136]))
	am = Fn1736(m, d, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70512
	ao = *(*int32)(unsafe.Add(a, _consts[137]))
	ap = Fn1736(m, d, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70513
	ar = *(*int32)(unsafe.Add(a, _consts[138]))
	as = Fn1736(m, d, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70514
	au = *(*int32)(unsafe.Add(a, _consts[139]))
	av = Fn1736(m, d, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70515
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ax = *(*int32)(unsafe.Add(a, _consts[140]))
	ay = Fn1723(m, c, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70516
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	aA = *(*int32)(unsafe.Add(a, _consts[128]))
	aB = Fn15667(m, l2, aA, n)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70517
	aD = *(*int32)(unsafe.Add(a, _consts[129]))
	aE = Fn1723(m, c, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70518
	aG = *(*int32)(unsafe.Add(a, _consts[120]))
	aH = Fn15667(m, l2, aG, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70519
	aJ = *(*int32)(unsafe.Add(a, _consts[141]))
	aK = Fn1723(m, c, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70520
	aM = *(*int32)(unsafe.Add(a, _consts[120]))
	o = Fn15667(m, l2, aM, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70521
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	aO = Fn1723(m, c, o)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 70522
	aQ = *(*int32)(unsafe.Add(a, _consts[142]))
	aR = Fn1723(m, c, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 70523
	aT = Fn1573(m, c)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aV
		m.G0 = b + 32
		return aT
	}
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 70496
	g = 89351028
	h = 89353000
	i = 70498
	j = 70497
	goto f
}
func Fn10088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, K, b, L, N, l, d, O, P, n, e, Q, o, g, R, p int32
	var q, S, T, U, r, V, W, X, s, Y, Z, t, aa, ab, h, u int32
	var ac, v, ad, i, ae, w, x, y, af, z, ag, A, ah, ai, aj, ak int32
	var al, am, B, c, an, C, ao, D, ap, E, F, f, aq, ar, as, at int32
	var au, av, j, aw, ax, G, ay, az, aA, aB, aC, aD, H, aE, aF, aG int32
	var aH, aI int32
	var k int64
	var I float64
	_ = as
	J = 0
	K = m.G0
	b = K - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 746121718661127
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	Fn18404(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173721
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173722
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	O = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if O&1 != 0 {
		goto c
	}
	Fn13372(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173723
	n = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	e = Fn13354(m, l, n, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173725
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	R = 0
	p = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if g == R {
		goto b
	}
	q = Fn12499(m, g, e, p, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173726
	I = float64(2)
	T = Fn13745(m, q, I, I)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	X = base.I32_div_s(l0-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	if d == r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173727
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if Y&1 != 0 {
		goto e
	}
	Fn19281(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173728
	t = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	aa = Fn17688(m, d, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		B = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173730
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	u = Fn17720(m, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173731
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = Fn18007(m, d, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173732
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	i = Fn12484(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173733
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	x = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	y = Fn13354(m, w, x, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173735
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	ag = 0
	A = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	if i == ag {
		goto b
	}
	ah = Fn12499(m, i, y, A, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	am = base.I32_div_s(l0-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(aj)
	B = ah
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173736
	c = Fn22911(m, 82943144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173737
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	C = Fn13439(m, 8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173739
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = Fn18168(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173740
	if e == E {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173741
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn22911(m, 82569200)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173742
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1584(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173743
	as = Fn1586(m, f, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173744
	au = Fn1573(m, f)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		j = 0
		aw = *(*int32)(unsafe.Add(a, _consts[3]))
		ax = *(*int32)(unsafe.Add(a, _consts[4]))
		G = 2048
		ay = base.I32_div_s(c-ax, G)
		*(*uint8)(unsafe.Add(a, uint32(aw+ay))) = uint8(j)
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4620693217682128896
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
		az = *(*int32)(unsafe.Add(a, _consts[3]))
		aA = *(*int32)(unsafe.Add(a, _consts[4]))
		aB = base.I32_div_s(l0-aA, G)
		*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aC
		aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aD
		m.G0 = b + 48
		return
	}
a:
	return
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
d:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173736
	aE = Fn22911(m, 82943144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173737
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	aG = Fn13439(m, 8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173739
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	goto b
}
func Fn10445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, af, b, ag, c, ah, d, ai, aj, ak, u, al, v, w, x, y int32
	var am, z, A, an, i, B, C, D, e, f, ao, ap, E, aq, F, j int32
	var k, g, l, ar, h, as, at, au, G, av, H, I, J, K, aw, L int32
	var N, ax, n, O, P, Q, ay, az, R, aA, aB, S, T, aC, U, o int32
	var p, q, aD, aE, V, aF, aG, aH, W, aI, X, r, aJ, s, Y, Z int32
	var aK, aa, ab, aL, ac, ad, ae, aM, aN, aO, aP int32
	_ = aE
	t = 0
	af = m.G0
	b = af - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 427370720788484
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == t {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ah == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99506
	d = Fn3618(m, c, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99507
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99509
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	aM = Fn13753(m, ad, ae)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	m.G0 = b + 48
	return aM
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99518
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if p == 0 {
		goto b
	}
	q = Fn17649(m, p)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99519
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aE = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 443708776382464
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if aF&1 != 0 {
		W = V
		goto h
	}
	Fn18312(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	W = aH
h:
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99521
	X = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	if q == aI {
		goto b
	}
	r = Fn17680(m, q, X)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99522
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99524
	Y = *(*int32)(unsafe.Add(a, uint32(s)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	if r == 0 {
		goto b
	}
	Z = Fn17976(m, r, Y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99525
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = Fn10422(m, Z, aa)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
		ac = 99526
		ad = ab
		goto c
	}
a:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, _consts[23]))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u+al<<3)+16))
	if uint32(v+-7397) < 4294966542 {
		goto d
	}
	if uint32(v+-6645) < 750 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99509
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	i = d
	B = u
	C = w
	D = x
	e = l0 + 28
	f = l0 + 64
i:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(B+ao<<3)+100))
	E = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, i, C, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99510
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == F {
		goto b
	}
	k = j
	g = 1
	l = E
j:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if g < ar {
		goto k
	}
	ac = 99516
	ad = l
	goto c
d:
	y = Fn25607(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99509
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if y == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[23]))
	i = y
	B = an
	C = z
	D = A
	e = l0 + 28
	f = l0 + 64
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99511
	h = Fn3618(m, k, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99512
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99514
		at = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
		au = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[23]))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G+av<<3)+16))
	if uint32(H+-7397) < 4294966542 {
		goto e
	}
	if uint32(H+-6645) < 750 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99514
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	n = h
	O = G
	P = I
	Q = J
l:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(O+ay<<3)+100))
	R = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, n, P, Q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99515
	S = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = Fn13751(m, l, R, S)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99510
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == U {
		goto b
	}
	k = o
	g = g + 1
	l = T
	goto j
e:
	K = Fn25607(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99514
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	if K == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[23]))
	n = K
	O = ax
	P = L
	Q = N
	goto l
}
func Fn11154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64) {
	a := m.M
	var x, y, b, z, f, A, c, B, n, C, d, D, q, E, F, G int32
	var H, e, I, J, K, L, o, N, O, P, Q, g, R, S, T, r int32
	var U, V, s, h, W, X, Y, Z, t, i, aa, ab, ac, ad, u, j int32
	var ae, af, ag, ah, ai, aj, ak, al, k, am, an, ao, ap, v, aq, ar int32
	var as, at, au, av, aw, ax int32
	var p int64
	var ay, az, aA, aB, aC, aD, aE, w, aF, aG, aH, aI, aJ, l float64
	_ = x
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 691249216487430
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	f = Fn11116(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160945
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160946
	c = Fn18004(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160947
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = Fn17957(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160948
	d = Fn11151(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160950
	ay = *(*float64)(unsafe.Add(a, uint32(c)+8))
	q = Fn12062(m, ay)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160951
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160952
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	F = *(*int32)(unsafe.Add(a, _consts[23]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+192))
	e = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l1, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160953
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160954
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+184))
	o = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160955
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160956
	O = *(*int32)(unsafe.Add(a, _consts[23]))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+152))
	g = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160957
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	az = Fn11150(m, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160958
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160959
	if l2 == 0 {
		goto b
	}
	aA = *(*float64)(unsafe.Add(a, uint32(g)+16))
	T = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == r {
		goto d
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	V = *(*int32)(unsafe.Add(a, _consts[153]))
	if r == V {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160963
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+100))
	aB = m.T0[Y].(func(*base.Module, int32, int32) float64)(m, h, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160965
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[23]))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+100))
	aC = m.T0[ac].(func(*base.Module, int32, int32) float64)(m, i, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160967
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[23]))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+104))
	aD = m.T0[ag].(func(*base.Module, int32, int32) float64)(m, j, u)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160968
	aE = Fn11152(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160969
	if n == 0 {
		goto b
	}
	w = base.F64_add(aC, aD)
	aF = *(*float64)(unsafe.Add(a, uint32(n)+32))
	l = base.F64_add(base.F64_add(w, base.F64_mul(base.F64_sub(base.F64_sub(w, aB), aE), float64(-0.5))), aF)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160971
	k = Fn22911(m, 83039216)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160972
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_mul(base.F64_sub(az, aA), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160973
	an = *(*int32)(unsafe.Add(a, _consts[23]))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<3)+192))
	v = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160974
	as = *(*int32)(unsafe.Add(a, _consts[23]))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(as+at<<3)+148))
	m.T0[au].(func(*base.Module, int32, int32))(m, d, v)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = aw
		m.G0 = b + 48
		return
	}
a:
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160970
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[154]))
	if aj != al {
		goto f
	}
	aH = *(*float64)(unsafe.Add(a, uint32(g)+8))
	aI = *(*float64)(unsafe.Add(a, uint32(c)+16))
	l = base.F64_sub(base.F64_sub(l3, aH), aI)
	goto c
e:
	aG = *(*float64)(unsafe.Add(a, uint32(c)+32))
	l = base.F64_add(l4, aG)
	goto c
f:
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+32))
	l = aJ
	goto c
}
func Fn11363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, C, b, D, e, E, F, G, H, I, f, J, K, L, N, O int32
	var P, g, Q, R, S, T, U, h, V, W, X, i, Y, Z, aa, j int32
	var ab, ac, ad, k, ae, l, af, n, ag, ah, ai, o, aj, ak, al, am int32
	var an, p, ao, ap, aq, q, ar, as, at, r, au, av, aw, s, ax, ay int32
	var az, t, aA, aB, aC, u, aD, aE, aF, aG, aH, v, aI, aJ, aK, w int32
	var aL, aM, aN, x, aO, aP, aQ, y, aR, z, aS, A, aT, aU, aV, B int32
	var aW, aX, aY, aZ, a0, c, a1, a2 int32
	d = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95731
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95732
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	E = *(*int32)(unsafe.Add(a, _consts[23]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+100))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95733
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[23]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+100))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95734
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Q = *(*int32)(unsafe.Add(a, _consts[23]))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+100))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		c = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95735
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	V = *(*int32)(unsafe.Add(a, _consts[23]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+100))
	i = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95736
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Z = Fn2052(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95737
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+100))
	k = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95738
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = Fn11772(m, k)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95739
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+100))
	o = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l1, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95740
	ak = Fn2052(m, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95741
	am = Fn2869(m, ak, l, Z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = am
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = a1
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95749
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	aI = *(*int32)(unsafe.Add(a, _consts[23]))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aI+aJ<<3)+100))
	w = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l1, v)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95750
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	aM = Fn2052(m, w)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95751
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	aO = *(*int32)(unsafe.Add(a, _consts[23]))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO+aP<<3)+100))
	y = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, l1, x)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95752
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	z = Fn11772(m, y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95753
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	aT = *(*int32)(unsafe.Add(a, _consts[23]))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aT+aU<<3)+100))
	B = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, l1, A)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95754
	aX = Fn2052(m, B)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95755
	aZ = Fn2869(m, aX, z, aM)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		c = aZ
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95742
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	ao = *(*int32)(unsafe.Add(a, _consts[23]))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+100))
	q = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95743
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	as = Fn2052(m, q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95744
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<3)+100))
	s = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l1, r)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95745
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	ay = Fn2052(m, s)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95746
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	aA = *(*int32)(unsafe.Add(a, _consts[23]))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB<<3)+100))
	u = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l1, t)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95747
	aE = Fn2052(m, u)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95748
	aG = Fn2875(m, aE, ay, as)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = aG
	goto b
}
func Fn11967(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, b, C, D, E, e, v, F, G, H, w, f, x, I, J int32
	var K, L, c, g, N, O, h, P, Q, i, R, S, j, T, U, k int32
	var V, W, l, X, Y, d, Z, n, o, aa, p, ab, q, ac, ad, ae int32
	var y, r, s, af, ag, ah, ai, z, aj, ak, al, am, an, t, ao, ap int32
	var aq, ar, u, as, at, au, av int32
	_, _, _, _, _, _, _, _, _ = A, J, N, P, R, T, V, X, aj
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44380
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	Fn11959(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44381
	Fn11968(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if e == 92 {
		goto h
	}
	if e != 34 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44382
	v = Fn11970(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44383
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	Fn11959(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return v
	}
a:
	return 0
j:
	Fn22925(m, u)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn22930(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44416
	ar = *(*int32)(unsafe.Add(a, _consts[155]))
	u = Fn11971(m, l0, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44418
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if u != 0 {
		goto j
	}
	goto b
i:
	if 31 < uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44412
	an = *(*int32)(unsafe.Add(a, _consts[156]))
	t = Fn11971(m, l0, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44414
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == 0 {
		goto b
	}
	Fn22925(m, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44385
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = Fn1822(m, f, w, x, I+(x^-1))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44386
	Fn11959(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if 109 < c {
		goto m
	}
	if 97 < c {
		goto n
	}
	if c == 34 {
		goto f
	}
	if c == 47 {
		goto f
	}
	if c != 92 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44409
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	N = Fn1586(m, g, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44410
	Fn11959(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44411
	Fn11968(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44397
	d = Fn22907(m, 82491784, 4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = (d + 13) & -2
	o = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44398
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn11959(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if 65525 < uint32((p+-58)&65535) {
		goto g
	}
	if 65529 < uint32((p&-33+-71)&65535) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44399
	ab = *(*int32)(unsafe.Add(a, _consts[157]))
	q = Fn11971(m, l0, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44401
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == 0 {
		goto b
	}
	Fn22925(m, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44396
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto b
	}
	X = Fn1586(m, l, 9)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44394
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	V = Fn1586(m, k, 13)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44392
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	T = Fn1586(m, j, 10)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44390
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	R = Fn1586(m, i, 12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44388
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	P = Fn1586(m, h, 8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
m:
	switch c + -110 {
	case 0:
		goto s
	default:
		goto e
	case 4:
		goto r
	case 6:
		goto q
	case 7:
		goto o
	}
n:
	switch c + -98 {
	case 0:
		goto u
	default:
		goto e
	case 4:
		goto t
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44403
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = Fn22911(m, 82575928)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44404
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Fn1720(m, s, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44405
	ah = Fn2050(m, s, 16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44407
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if r == z {
		goto b
	}
	aj = Fn1586(m, r, ah&65535)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44402
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae <= o {
		goto k
	}
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(p)
	y = o + 1
	if y != 4 {
		n = n + 2
		o = y
		goto p
	}
	goto v
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44415
	Fn11959(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, V, b, W, X, Y, Z, s, aa, c, ab, ac, A, ad, B, ae int32
	var C, af, D, ag, d, ah, o, E, ai, F, aj, G, ak, H, t, al int32
	var am, g, an, I, J, h, i, ao, K, L, j, k, ap, N, O, l int32
	var e, aq, u, p, n, ar, P, q, v, as, at, Q, au, av, r, R int32
	var aw, S, w, x, ax, ay, y, az, T, U, aA, f, aB, aC int32
	z = 0
	V = m.G0
	b = V - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25618
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	if l1 == z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25619
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	X = *(*int32)(unsafe.Add(a, _consts[93]))
	Y = Fn1952(m, l1, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = l1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25622
	ab = Fn1709(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	switch ab + -1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 5:
		goto m
	case 7:
		goto n
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25644
	Q = *(*int32)(unsafe.Add(a, _consts[158]))
	if Q&1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = Q | 1
	Fn12290(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25645
	av = 0
	r = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == av {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25647
	R = Fn1709(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if R < 1 {
		U = r
		goto p
	}
	S = 0
	w = r
	x = S
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25649
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	ax = Fn1702(m, c, x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	y = Fn12291(m, w, ax, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if y == 0 {
		f = S
		goto c
	}
	T = x + 1
	if R != T {
		w = y
		x = T
		goto q
	}
	U = y
p:
	aA = *(*int32)(unsafe.Add(a, uint32(U)+12))
	f = aA
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	m.G0 = b + 32
	return f
d:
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25620
	s = Fn1703(m, l1, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25621
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto d
	}
	c = s
	goto j
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25642
	n = Fn1702(m, c, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	P = n + -48
	if uint32(P) < 10 {
		q = P
		goto e
	}
	if 5 < uint32(n+-97) {
		goto r
	}
	q = n + -87
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25643
	v = q<<4 | q
	as = Fn12223(m, v<<8|v<<16|v)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = as
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25634
	g = Fn1702(m, c, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	I = g + -48
	if uint32(I) < 10 {
		h = I
		goto f
	}
	if 5 < uint32(g+-97) {
		goto s
	}
	h = g + -87
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25636
	i = Fn1702(m, c, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	K = i + -48
	if uint32(K) < 10 {
		j = K
		goto g
	}
	if 5 < uint32(i+-97) {
		goto t
	}
	j = i + -87
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25638
	k = Fn1702(m, c, 2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = k + -48
	if uint32(N) < 10 {
		l = N
		goto h
	}
	if 5 < uint32(k+-97) {
		goto u
	}
	l = k + -87
h:
	if h < 0 {
		goto b
	}
	if j < 0 {
		goto b
	}
	if l < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25639
	e = Fn22911(m, 83047504)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25640
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = 4
	p = 255
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = (l<<(uint(u)%32) | l) & p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = (j<<(uint(u)%32) | j) & p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = (h<<(uint(u)%32) | h) & p
	f = e
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25629
	E = Fn12369(m, c, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25630
	F = Fn12369(m, c, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25631
	G = Fn12369(m, c, 4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = -1
	if H < F|E|G {
		goto v
	}
	t = H
w:
	if t < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25632
	al = Fn12223(m, t|-16777216)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = al
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25623
	A = Fn12369(m, c, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25624
	B = Fn12369(m, c, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25625
	C = Fn12369(m, c, 4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25626
	D = Fn12369(m, c, 6)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if A < 0 {
		goto b
	}
	if B < 0 {
		goto b
	}
	if C < 0 {
		goto b
	}
	if D < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25627
	d = Fn22911(m, 83047504)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25628
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = 255
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D & o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C & o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B & o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A & o
	f = d
	goto c
v:
	t = F<<8 | E<<16 | G
	goto w
s:
	if uint32(g+-65) < 6 {
		goto x
	}
	J = -1
y:
	h = J
	goto f
x:
	J = g + -55
	goto y
t:
	if uint32(i+-65) < 6 {
		goto z
	}
	L = -1
A:
	j = L
	goto g
z:
	L = i + -55
	goto A
u:
	if uint32(k+-65) < 6 {
		goto B
	}
	O = -1
C:
	l = O
	goto h
B:
	O = k + -55
	goto C
r:
	if 5 < uint32(n+-65) {
		goto b
	}
	q = n + -55
	goto e
}
func Fn14991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, z, f, A, e, B, g, h, C, i, D, n, d, E int32
	var o, c, F, G, H, p, I, q, J, K, L, N, O, P, Q, R int32
	var S, T, j, U, V, W, X, r, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, k, ai, aj, ak, al, am, s, t, an, ao, ap, l, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, u, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, v, aP, aQ int32
	var w int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, O, R, W, Z, ac, aj, al, an, as, au, aA, aE, aK
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 272829207543812
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if l1 == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63524
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = Fn21023(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63526
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	e = Fn21024(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63527
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63528
	h = Fn20799(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63530
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	i = Fn19197(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63531
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63533
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if g == 0 {
		goto b
	}
	d = Fn15613(m, g, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63534
	c = Fn22911(m, 82569200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63535
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63536
	H = *(*int32)(unsafe.Add(a, _consts[119]))
	p = Fn15668(m, d, H, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63537
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = Fn5512(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63538
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	K = *(*int32)(unsafe.Add(a, _consts[160]))
	L = Fn1723(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63539
	O = Fn1723(m, c, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63540
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[124]))
	R = Fn1723(m, c, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63541
	T = *(*int32)(unsafe.Add(a, _consts[120]))
	j = Fn15668(m, d, T, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63542
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	V = *(*int32)(unsafe.Add(a, _consts[161]))
	W = Fn1723(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63543
	r = Fn5512(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63544
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	Z = Fn1723(m, c, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63545
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[133]))
	ac = Fn1723(m, c, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63546
	ae = Fn20800(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae < 3 {
		k = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63547
	ag = Fn20800(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = ag + -2
e:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 63548
	ai = *(*int32)(unsafe.Add(a, _consts[162]))
	aj = Fn1723(m, c, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63549
	al = Fn1626(m, c, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63550
	if k == 1 {
		goto f
	}
	s = 42332
g:
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	an = Fn1723(m, c, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 63551
	ap = *(*int32)(unsafe.Add(a, _consts[69]))
	l = Fn15667(m, d, ap, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if l == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63552
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ar = *(*int32)(unsafe.Add(a, _consts[70]))
	as = Fn1723(m, c, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63553
	au = Fn1723(m, c, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63554
	aw = *(*int32)(unsafe.Add(a, _consts[54]))
	ax = Fn15667(m, d, aw, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63555
	az = *(*int32)(unsafe.Add(a, _consts[68]))
	aA = Fn1723(m, c, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63556
	aC = *(*int32)(unsafe.Add(a, _consts[54]))
	u = Fn15667(m, d, aC, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63557
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	aE = Fn1723(m, c, u)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63558
	aG = *(*int32)(unsafe.Add(a, _consts[128]))
	aH = Fn15667(m, d, aG, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63559
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[163]))
	aK = Fn1723(m, c, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 63560
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aM = Fn1573(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	v = aM
k:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aP
	m.G0 = b + 32
	return v
b:
	Fn22909(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	aO = *(*int32)(unsafe.Add(a, _consts[164]))
	v = aO
	goto k
f:
	s = 42328
	goto g
}
func Fn15766(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, b, A, B, C, D, j, k, e, E, F, l, d, G, H int32
	var I, g, J, t, K, L, N, O, P, c, u, Q, R, n, o, S int32
	var T, U, v, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, p, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var h, i, ax, ay, az, aA, aB, aC, f, q, aD, aE, aF, aG, w, x int32
	var aH, aI, aJ, aK, aL, aM, aN, aO int32
	var r int64
	var s, aP float64
	_, _, _ = y, aH, aJ
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 417350562086918
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	B = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	if B&1 != 0 {
		goto f
	}
	Fn8666(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97173
	D = 0
	j = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == D {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97174
	e = Fn22911(m, 82646704)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97175
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97177
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	d = Fn3477(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97178
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97179
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(H < I) == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97180
	g = Fn3478(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97181
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = 0
	if g == t {
		c = t
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[23]))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if uint32(N+-1) < 2 {
		c = g
		goto d
	}
	O = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97182
	u = *(*int32)(unsafe.Add(a, _consts[167]))
	if u&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = u | 1
	Fn15768(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97184
	R = 0
	n = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if n == R {
		goto b
	}
	o = Fn5061(m, n, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97186
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	if o == 0 {
		goto b
	}
	T = Fn5022(m, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97187
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	if c == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97188
	V = *(*int32)(unsafe.Add(a, _consts[169]))
	W = Fn1952(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97189
	Y = *(*int32)(unsafe.Add(a, _consts[170]))
	Z = Fn1952(m, c, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97191
	ab = *(*int32)(unsafe.Add(a, _consts[170]))
	ac = Fn1709(m, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97192
	ae = Fn1709(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = Fn21109(m, c, ac, ae, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if base.F64_eq(s, s) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97194
	ah = *(*int32)(unsafe.Add(a, _consts[170]))
	ai = Fn1709(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97195
	ak = Fn1709(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aP = Fn21106(m, c, ai, ak, float64(0), 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if base.F64_ne(aP, float64(1)) != 0 {
		goto c
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97196
	p = Fn22911(m, 82758640)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97197
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = s
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = base.I32_div_s(l0-aq, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ap+ar))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97179
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aL < aM {
		goto h
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aN
	m.G0 = b + 48
	return e
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97198
	as = *(*int32)(unsafe.Add(a, _consts[171]))
	at = Fn1952(m, c, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97199
	av = Fn21016(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = av
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97200
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn3478(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97201
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i != 0 {
		goto n
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97203
	if h == 0 {
		goto b
	}
	q = Fn21019(m, h, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 97205
	if f == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[172]))
	aF = Fn1714(m, f, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		h = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97207
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	x = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if k == w {
		goto b
	}
	aH = Fn8677(m, k, l0, q, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97209
	if e == 0 {
		goto b
	}
	aJ = Fn3413(m, e, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
n:
	ay = *(*int32)(unsafe.Add(a, _consts[23]))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+16))
	if uint32(aA+-1) < 2 {
		f = i
		goto e
	}
	aB = Fn25607(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = aB
	goto e
}
func Fn16100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, aJ, b, aK, f, aL, N, B, aM, aN, aO, aP, d, aQ, aR, aS int32
	var aT, aU, aV, C, aW, aX, aY, D, aZ, a0, a1, a2, S, a3, c, O int32
	var a4, T, a5, a6, P, e, a7, a8, a9, ba, bb, bc, bd, be, U, E int32
	var bf, bg, bh, bi, bj, bk, V, W, bl, bm, X, bn, bo int32
	var F int64
	var Q, r, g, o, s, Y, Z, aa, bp, h, bq, i, G, ab, ac, ad float64
	var H, ae, af, t, ag, ah, I, j, p, u, ai, aj, ak, br, k, bs float64
	var l, J, al, am, an, K, ao, ap, v, aq, ar, L, n, q, bt, as float64
	var bu, bv, at, bw, w, au, av, x, aw, ax, ay, az, aA, y, aB, z float64
	var R, aC, aD, aE, aF, aG, aH, A, bx float64
	aI = 0
	aJ = m.G0
	b = aJ - 48
	m.G0 = b
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 778381218021384
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if l0 == aI {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181232
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181233
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = Fn13536(m, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181235
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if N == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	if B == 0 {
		goto b
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[23]))
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	aP = *(*int32)(unsafe.Add(a, uint32(aN+aO<<3)+224))
	d = m.T0[aP].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181238
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181239
	aR = *(*int32)(unsafe.Add(a, _consts[23]))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(aR+aS<<3)+108))
	aU = m.T0[aT].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		V = aM
		goto x
	}
	C = 0
	Q = float64(0)
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181240
	aW = *(*int32)(unsafe.Add(a, _consts[23]))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(aW+aX<<3)+104))
	D = m.T0[aY].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if D == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[23]))
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a0+a1<<3)+16))
	if uint32(a2+-6265) < 2 {
		c = D
		goto z
	}
	S = Fn25607(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	c = S
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181243
	O = Fn13573(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181244
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	T = Fn13574(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181246
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	if O == 0 {
		goto b
	}
	r = Fn13602(m, O, T)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	g = float64(0)
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	s = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_ne(o, o) != 0 {
		Z = o
		goto n
	}
	if base.F64_ne(o, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(s, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), s), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	aa = s
A:
	bp = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	h = base.F64_sub(aa, bp)
	bq = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	G = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_ne(i, i) != 0 {
		ac = i
		goto o
	}
	if base.F64_ne(base.F64_div(float64(1), i), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(G, float64(0)) != 0 {
		goto e
	}
	ad = G
B:
	H = base.F64_sub(bq, ad)
	if base.F64_ne(h, h) != 0 {
		af = h
		goto p
	}
	if base.F64_ne(base.F64_div(float64(1), h), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto f
	}
	if base.F64_ne(H, float64(0)) != 0 {
		goto f
	}
	t = H
C:
	if base.F64_ne(g, g) != 0 {
		ah = g
		goto q
	}
	if base.F64_ne(base.F64_div(float64(1), g), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto g
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto g
	}
	if base.F64_ne(t, float64(0)) != 0 {
		goto g
	}
	I = t
D:
	j = float64(0)
	p = *(*float64)(unsafe.Add(a, uint32(c)+16))
	u = *(*float64)(unsafe.Add(a, uint32(c)+64))
	if base.F64_ne(p, p) != 0 {
		aj = p
		goto r
	}
	if base.F64_ne(p, float64(0)) != 0 {
		goto h
	}
	if base.F64_ne(u, float64(0)) != 0 {
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), u), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto h
	}
	ak = u
E:
	br = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	k = base.F64_sub(ak, br)
	bs = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	l = *(*float64)(unsafe.Add(a, uint32(c)+16))
	J = *(*float64)(unsafe.Add(a, uint32(c)+64))
	if base.F64_ne(l, l) != 0 {
		am = l
		goto s
	}
	if base.F64_ne(base.F64_div(float64(1), l), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto i
	}
	if base.F64_ne(J, float64(0)) != 0 {
		goto i
	}
	an = J
F:
	K = base.F64_sub(bs, an)
	if base.F64_ne(k, k) != 0 {
		ap = k
		goto t
	}
	if base.F64_ne(base.F64_div(float64(1), k), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto j
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto j
	}
	if base.F64_ne(K, float64(0)) != 0 {
		goto j
	}
	v = K
G:
	if base.F64_ne(j, j) != 0 {
		ar = j
		goto u
	}
	if base.F64_ne(base.F64_div(float64(1), j), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto k
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto k
	}
	if base.F64_ne(v, float64(0)) != 0 {
		goto k
	}
	L = v
H:
	if base.F64_eq(r, float64(0)) != 0 {
		az = float64(0)
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181247
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	if f == 0 {
		goto b
	}
	n = float64(0)
	q = float64(1)
	bt = *(*float64)(unsafe.Add(a, uint32(f)+8))
	as = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bu = *(*float64)(unsafe.Add(a, uint32(c)+56))
	bv = *(*float64)(unsafe.Add(a, uint32(f)+16))
	at = *(*float64)(unsafe.Add(a, uint32(c)+16))
	bw = *(*float64)(unsafe.Add(a, uint32(c)+64))
	w = base.F64_div(base.F64_add(base.F64_mul(base.F64_sub(bt, as), base.F64_sub(bu, as)), base.F64_mul(base.F64_sub(bv, at), base.F64_sub(bw, at))), base.F64_mul(r, r))
	if base.F64_ne(q, q) != 0 {
		av = q
		goto v
	}
	if base.F64_ne(q, float64(0)) != 0 {
		goto l
	}
	if base.F64_ne(w, float64(0)) != 0 {
		goto l
	}
	if base.F64_ne(base.F64_div(float64(1), w), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto l
	}
	x = w
J:
	if base.F64_ne(n, n) != 0 {
		ax = n
		goto w
	}
	if base.F64_ne(base.F64_div(float64(1), n), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto m
	}
	if base.F64_ne(n, float64(0)) != 0 {
		goto m
	}
	if base.F64_ne(x, float64(0)) != 0 {
		goto m
	}
	ay = x
K:
	az = ay
I:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181248
	e = Fn22911(m, 83225520)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	aA = math.Float64frombits(uint64(0x7ff0000000000000))
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	y = base.F64_abs(I)
	if base.F64_eq(y, aA) != 0 {
		A = aA
		goto c
	}
	aB = math.Float64frombits(uint64(0x7ff0000000000000))
	z = base.F64_abs(L)
	if base.F64_eq(z, aB) != 0 {
		A = aB
		goto c
	}
	if base.F64_gt(y, z) != 0 {
		goto L
	}
	R = z
M:
	if base.F64_gt(R, float64(3.273390607896142e+150)) != 0 {
		goto N
	}
	if base.F64_lt(R, float64(3.054936363499605e-151)) == 0 {
		goto O
	}
	aC = float64(4.149515568880993e+180)
	aD = base.F64_mul(y, aC)
	aE = base.F64_mul(z, aC)
	A = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(aD, aD), base.F64_mul(aE, aE))), float64(2.409919865102884e-181))
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = a8
	bx = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	bc = base.I32_div_s(e-bb, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ba+bc))) = uint8(a9)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_abs(base.F64_sub(base.F64_add(Q, base.F64_mul(r, az)), bx))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	if C != 0 {
		goto P
	}
	E = e
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181239
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	bg = *(*int32)(unsafe.Add(a, _consts[23]))
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(bg+bh<<3)+108))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		C = E
		Q = base.F64_add(Q, r)
		goto y
	}
	V = E
x:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181252
	W = Fn16102(m, l0, V)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if W == 0 {
		X = l1
		goto R
	}
	bm = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = bm
R:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = bn
	m.G0 = b + 48
	return X
b:
	Fn22909(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
n:
	aa = Z
	goto A
d:
	if base.F64_le(o, s) != 0 {
		goto S
	}
	Y = s
T:
	Z = Y
	goto n
S:
	Y = o
	goto T
o:
	ad = ac
	goto B
e:
	if base.F64_ge(i, G) != 0 {
		goto U
	}
	ab = G
V:
	ac = ab
	goto o
U:
	ab = i
	goto V
p:
	t = af
	goto C
f:
	if base.F64_ge(h, H) != 0 {
		goto W
	}
	ae = H
X:
	af = ae
	goto p
W:
	ae = h
	goto X
q:
	I = ah
	goto D
g:
	if base.F64_ge(g, t) != 0 {
		goto Y
	}
	ag = t
Z:
	ah = ag
	goto q
Y:
	ag = g
	goto Z
r:
	ak = aj
	goto E
h:
	if base.F64_le(p, u) != 0 {
		goto aa
	}
	ai = u
ab:
	aj = ai
	goto r
aa:
	ai = p
	goto ab
s:
	an = am
	goto F
i:
	if base.F64_ge(l, J) != 0 {
		goto ac
	}
	al = J
ad:
	am = al
	goto s
ac:
	al = l
	goto ad
t:
	v = ap
	goto G
j:
	if base.F64_ge(k, K) != 0 {
		goto ae
	}
	ao = K
af:
	ap = ao
	goto t
ae:
	ao = k
	goto af
u:
	L = ar
	goto H
k:
	if base.F64_ge(j, v) != 0 {
		goto ag
	}
	aq = v
ah:
	ar = aq
	goto u
ag:
	aq = j
	goto ah
v:
	x = av
	goto J
l:
	if base.F64_le(q, w) != 0 {
		goto ai
	}
	au = w
aj:
	av = au
	goto v
ai:
	au = q
	goto aj
w:
	ay = ax
	goto K
m:
	if base.F64_ge(n, x) != 0 {
		goto ak
	}
	aw = x
al:
	ax = aw
	goto w
ak:
	aw = n
	goto al
N:
	aF = float64(2.409919865102884e-181)
	aG = base.F64_mul(y, aF)
	aH = base.F64_mul(z, aF)
	A = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(aG, aG), base.F64_mul(aH, aH))), float64(4.149515568880993e+180))
	goto c
L:
	R = y
	goto M
O:
	A = base.F64_sqrt(base.F64_add(base.F64_mul(I, I), base.F64_mul(L, L)))
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181251
	bd = Fn16101(m, l0, e, C)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto am
	}
	U = C
an:
	E = U
	goto Q
am:
	U = e
	goto an
}
func Fn16139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, H, b, I, t, J, K, s, u, c, h, i, e, j, L, k int32
	var N, v, l, O, n, P, o, p, Q, R, S, T, f, g, w, x int32
	var U, V, y, W, X, Y, Z, q, aa, z, ab, ac, ad, A, B, ae int32
	var C, af, ag, ah, d, ai, aj int32
	var D int64
	var E, ak, al, am, an, ao, ap, r, F, aq, ar, as, at, au float64
	G = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 779253096382469
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	t = *(*int32)(unsafe.Add(a, _consts[174]))
	if t&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = t | 1
	Fn16080(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181435
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181436
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	E = Fn16197(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if base.F64_le(E, float64(0)) != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181437
	if l1 == 0 {
		goto b
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	al = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	if base.F64_lt(E, base.F64_add(ak, al)) != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181438
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181439
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181440
	am = *(*float64)(unsafe.Add(a, uint32(c)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	an = *(*float64)(unsafe.Add(a, uint32(h)+16))
	r = base.F64_sub(am, an)
	e = h
f:
	if base.F64_gt(base.F64_abs(r), float64(1.5)) != 0 {
		d = 0
		goto c
	}
	if base.F64_ne(r, float64(0)) != 0 {
		goto g
	}
	f = c
	g = e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181457
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	U = Fn16146(m, g, f, l2, x, w, float64(0.5))
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181458
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	y = Fn13525(m, g, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181459
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	au = Fn16147(m, y, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if base.F64_ne(au, float64(0)) != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181460
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Y = Fn25510(m, 83102656)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = Fn22907(m, Y, 2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = base.I32_div_s(q-ac, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(z)
	A = (q + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181461
	B = Fn3469(m, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181462
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = Fn16148(m, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181463
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	ag = Fn16149(m, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = ag
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 48
	return d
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181441
	if c == 0 {
		goto b
	}
	ao = *(*float64)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181442
	if i == 0 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(i)+8))
	r = base.F64_sub(ao, ap)
	e = i
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	F = base.F64_mul(r, float64(0.5))
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181444
	j = Fn13603(m, e, float64(0), F)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181447
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	k = Fn22911(m, 83102656)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181448
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	aq = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181449
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if j == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181450
	ar = *(*float64)(unsafe.Add(a, uint32(j)+16))
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = ar
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = aq
	o = k
	p = j
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181455
	Q = Fn16198(m, l0, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181456
	S = Fn16198(m, l1, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = 0
		goto c
	}
	f = o
	g = p
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181446
	l = Fn13603(m, e, F, float64(0))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181451
	n = Fn22911(m, 83102656)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181452
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if l == 0 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181454
	at = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = at
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = as
	o = n
	p = l
	goto j
}
func Fn16631(m *base.Module) int32 {
	a := m.M
	var u, v, b, w, n, x, y, z, o, A, B, C, c, D, E, F int32
	var G, H, I, J, d, f, K, L, N, O, p, P, Q, R, S, T int32
	var U, V, W, X, g, Y, Z, aa, ab, q, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, h, al, am, an, ao, r, ap, aq, ar, i, as, j, at int32
	var au, av, e, aw, ax, ay, az, aA, aB, aC, s, k, aD, aE, aF, aG int32
	var t, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY int32
	var l int64
	_ = u
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 255417410125830
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	n = *(*int32)(unsafe.Add(a, _consts[175]))
	if n&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = n | 1
	Fn16630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59470
	y = Fn25522(m, 83248856)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = Fn1569(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59471
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	B = Fn25510(m, 83183456)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn22907(m, B, 8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59472
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	E = Fn15630(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59473
	f = Fn22911(m, 83202184)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59474
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	L = *(*int32)(unsafe.Add(a, _consts[61]))
	N = *(*int32)(unsafe.Add(a, _consts[176]))
	Fn15624(m, f, 1, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59475
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	S = Fn15629(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	X = base.I32_div_s(c-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59476
	g = Fn22911(m, 83202184)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59477
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Z = *(*int32)(unsafe.Add(a, _consts[177]))
	aa = *(*int32)(unsafe.Add(a, _consts[178]))
	Fn15624(m, g, 1, Z, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = base.I32_div_s(c-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59478
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	af = Fn15626(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = base.I32_div_s(c-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59479
	h = Fn22911(m, 83202184)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59480
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	am = *(*int32)(unsafe.Add(a, _consts[179]))
	an = *(*int32)(unsafe.Add(a, _consts[180]))
	Fn15624(m, h, 1, am, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = 0
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = base.I32_div_s(c-aq, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ap+ar))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59481
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	i = Fn22911(m, 83202440)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59482
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	j = Fn22911(m, 83201928)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59483
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	au = Fn25510(m, 83183456)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = Fn22907(m, au, 2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59484
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	ax = Fn15629(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = base.I32_div_s(e-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(az)
	s = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59485
	k = Fn22911(m, 83202184)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59486
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	aE = *(*int32)(unsafe.Add(a, _consts[181]))
	aF = *(*int32)(unsafe.Add(a, _consts[182]))
	Fn15624(m, k, 1, aE, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	t = 0
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = base.I32_div_s(e-aI, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aH+aJ))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59487
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	Fn15239(m, j, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59488
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn15628(m, i, j)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	aP = base.I32_div_s(c-aO, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aN+aP))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59489
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	aQ = Fn15631(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	aV = base.I32_div_s(c-aU, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aT+aV))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59490
	aW = Fn15228(m, o, c)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = aY
		m.G0 = b + 48
		return aW
	}
a:
	return 0
}
func Fn16888(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, t, n, u, v, w, o, x, y, z, c, A, B, C int32
	var D, E, F, G, d, f, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, g, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, h, aj, i, ak, al, am, e, an, j, ao, ap, aq, ar, as int32
	var at, au, av, p, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var k, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, q int32
	var aW, aX, aY int32
	var l int64
	_ = r
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 265003777130502
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	n = *(*int32)(unsafe.Add(a, _consts[183]))
	if n&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = n | 1
	Fn16889(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61702
	v = Fn25522(m, 83259192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = Fn1569(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61703
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	y = Fn25510(m, 83183456)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn22907(m, y, 8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61704
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	B = Fn15630(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61705
	f = Fn22911(m, 83202184)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61706
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	I = *(*int32)(unsafe.Add(a, _consts[184]))
	J = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn15624(m, f, 1, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 61707
	Q = Fn15626(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61708
	g = Fn22911(m, 83202184)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61709
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	X = *(*int32)(unsafe.Add(a, _consts[186]))
	Fn15622(m, g, X)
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 61710
	ad = Fn15626(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61711
	h = Fn22911(m, 83202440)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = Fn22911(m, 83201928)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61713
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	al = Fn25510(m, 83183456)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = Fn22907(m, al, 2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61714
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	j = Fn22911(m, 83202184)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61715
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	ap = *(*int32)(unsafe.Add(a, _consts[54]))
	aq = *(*int32)(unsafe.Add(a, _consts[182]))
	Fn15624(m, j, 1, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = base.I32_div_s(e-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(as)
	p = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 61716
	aw = Fn15629(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = base.I32_div_s(e-aA, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61717
	Fn15239(m, i, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61718
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn15628(m, h, i)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = base.I32_div_s(c-aG, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aF+aH))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61719
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	k = Fn22911(m, 83202184)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61720
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	aJ = *(*int32)(unsafe.Add(a, _consts[187]))
	aK = *(*int32)(unsafe.Add(a, _consts[188]))
	Fn15624(m, k, 1, aJ, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	aP = base.I32_div_s(c-aO, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aN+aP))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 61721
	aQ = Fn15631(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	aV = base.I32_div_s(c-aU, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aT+aV))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61722
	q = Fn15228(m, o, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 61723
	Fn9042(m, l0, q)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = aY
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn17206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, b, D, d, E, F, f, G, H, I, J, K, L, e, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, i, Z, aa, ab, ac int32
	var ad, q, l, n, j, ae, af, ag, ah, c, ai, r, aj, ak, al, am int32
	var an, ao, ap, aq, k, ar, as, at, au, s, av, t, o, aw, ax, u int32
	var v, w, x, g, ay, p, az, y, aA, aB, aC, aD, z, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN int32
	var A int64
	var h float64
	_ = B
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 645443390275588
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	d = Fn17204(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150280
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150281
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F <= 0 {
		goto c
	}
	f = (d + 15) & -4
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150282
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H <= 1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150283
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150285
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	J = Fn7886(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn7822(m, l1, J, G, I, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150286
	e = Fn17203(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150287
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150288
	O = Fn1708(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150289
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q <= 1 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150290
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S <= 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150291
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U <= 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150293
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	W = Fn1709(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = base.I32_div_s(R-(T+W)+1, int32(2))
	i = Fn7812(m, l1, V+Y, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150294
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	aa = Fn1709(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150295
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150296
	Fn7841(m, i, aa, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150297
	Fn7816(m, i, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150298
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150300
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto b
	}
	j = Fn16992(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150302
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[23]))
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+224))
	c = m.T0[ah].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150303
	if c == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150304
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+108))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150305
	ao = *(*int32)(unsafe.Add(a, _consts[23]))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+104))
	k = m.T0[aq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150308
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[23]))
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(as+at<<3)+16))
	if 4294967293 < uint32(au+-6227) {
		t = k
		goto g
	}
	s = Fn25607(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	t = s
g:
	o = Fn16991(m, t)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150310
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		goto b
	}
	h = Fn15477(m, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(h), float64(2.147483648e+09)) == 0 {
		goto h
	}
	w = base.I32_trunc_sat_f64_s(h)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150311
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	g = Fn7812(m, l1, w, x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150312
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150313
	p = Fn22907(m, 82491784, 2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150314
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	y = (p + 13) & -2
	aA = Fn7886(m, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150315
	aC = Fn7813(m, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto j
	}
	z = 43
k:
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150316
	Fn7878(m, g, p)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150304
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	aG = *(*int32)(unsafe.Add(a, _consts[23]))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH<<3)+108))
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto f
	}
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aL
	m.G0 = b + 32
	return
a:
	return
c:
	Fn22930(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.F64_gt(h, float64(0)) != 0 {
		goto l
	}
	u = -2147483648
m:
	if base.F64_ne(h, h) != 0 {
		goto n
	}
	v = u
o:
	w = v
	goto i
l:
	u = 2147483647
	goto m
n:
	v = 0
	goto o
j:
	z = 9578
	goto k
}
func Fn17276(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, aj, b, ak, j, al, k, am, l, an, ao, H, I, J, K, ap int32
	var L, N, O, n, o, h, aq, ar, as, at, c, au, av, aw, ax, ay int32
	var az, p, q, aA, aB, aC, i, aD, aE, aF, aG, P, aH, r, s, aI int32
	var Q, R, t, u, v, aJ, aK, S, T, U, V, w, aL, aM, aN, aO int32
	var aP, W, x, y, aQ, X, aR, Y, z, aS, A, B, Z, aa, ab, aT int32
	var ac, C, aU, aV, ad, D, aW, E, F, ae, af, ag, aX, ah, G, aY int32
	var aZ int32
	var d, e, f, g float64
	_ = ai
	ai = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 150872
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	j = Fn17274(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150873
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	k = Fn17275(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150874
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	l = Fn22907(m, 82492552, 2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150876
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	d = Fn15477(m, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto e
	}
	J = base.I32_trunc_sat_f64_s(d)
f:
	K = (l + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 150878
	e = Fn15477(m, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto g
	}
	O = base.I32_trunc_sat_f64_s(e)
h:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = O
	G = l
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, _consts[0])) = aY
	m.G0 = b + 64
	return G
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150879
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150881
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	if o == 0 {
		goto b
	}
	h = Fn16992(m, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150883
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	if h == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+224))
	c = m.T0[at].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 150884
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150885
	av = *(*int32)(unsafe.Add(a, _consts[23]))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(av+aw<<3)+108))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto i
	}
	W = -2147483646
	x = 2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if x == 2147483647 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150896
	y = Fn22907(m, 82492552, 2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + -2
	X = 16
	aR = m.G0
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = aR - X
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b + X
	if Y < 1 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = (y + 15) & -4
	B = aS
	Z = Y
m:
	aa = 4
	ab = B + aa
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ab
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	ac = Z + -1
	if ac != 0 {
		A = A + aa
		B = ab
		Z = ac
		goto m
	}
l:
	G = y
	goto d
e:
	if base.F64_gt(d, float64(0)) != 0 {
		goto n
	}
	H = -2147483648
o:
	if base.F64_ne(d, d) != 0 {
		goto p
	}
	I = H
q:
	J = I
	goto f
n:
	H = 2147483647
	goto o
p:
	I = 0
	goto q
g:
	if base.F64_gt(e, float64(0)) != 0 {
		goto r
	}
	L = -2147483648
s:
	if base.F64_ne(e, e) != 0 {
		goto t
	}
	N = L
u:
	O = N
	goto h
r:
	L = 2147483647
	goto s
t:
	N = 0
	goto u
i:
	p = 2147483647
	q = -2147483648
v:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150886
	aA = *(*int32)(unsafe.Add(a, _consts[23]))
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB<<3)+104))
	i = m.T0[aC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150888
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	if i == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(aE+aF<<3)+16))
	if 4294967293 < uint32(aG+-6227) {
		r = i
		goto w
	}
	P = Fn25607(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	r = P
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150890
	s = *(*int32)(unsafe.Add(a, uint32(r)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	if s == 0 {
		goto b
	}
	f = Fn15477(m, s)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(f), float64(2.147483648e+09)) == 0 {
		goto x
	}
	t = base.I32_trunc_sat_f64_s(f)
y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150891
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if p < t {
		goto z
	}
	u = t
A:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150892
	v = Fn16990(m, r)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150894
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	if v == 0 {
		goto b
	}
	g = Fn15477(m, v)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(g), float64(2.147483648e+09)) == 0 {
		goto B
	}
	U = base.I32_trunc_sat_f64_s(g)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 150895
	V = U + -1
	if V < q {
		goto D
	}
	w = V
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 150885
	aL = *(*int32)(unsafe.Add(a, _consts[23]))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(aL+aM<<3)+108))
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		p = u
		q = w
		goto v
	}
	W = w + 2
	x = u
	goto j
x:
	if base.F64_gt(f, float64(0)) != 0 {
		goto F
	}
	Q = -2147483648
G:
	if base.F64_ne(f, f) != 0 {
		goto H
	}
	R = Q
I:
	t = R
	goto y
F:
	Q = 2147483647
	goto G
H:
	R = 0
	goto I
z:
	u = p
	goto A
B:
	if base.F64_gt(g, float64(0)) != 0 {
		goto J
	}
	S = -2147483648
K:
	if base.F64_ne(g, g) != 0 {
		goto L
	}
	T = S
M:
	U = T
	goto C
J:
	S = 2147483647
	goto K
L:
	T = 0
	goto M
D:
	w = q
	goto E
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 150897
	C = Fn22907(m, 82492552, 2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	aV = m.G0
	ad = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = aV - 16
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	if ad < 1 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = (C + 15) & -4
	F = aW
	ae = ad
O:
	af = 4
	ag = F + af
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	ah = ae + -1
	if ah != 0 {
		E = E + af
		F = ag
		ae = ah
		goto O
	}
N:
	G = C
	goto d
}
func Fn17435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, I, b, J, K, L, N, c, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, q, ae, r, e, af, ag, ah, i int32
	var g, ai, aj, ak, al, s, am, t, u, an, ao, ap, aq, ar, v, as int32
	var at, w, au, x, j, f, av, aw, ax, h, ay, az, aA, aB, aC, aD int32
	var k, y, aE, l, aF, aG, aH, z, aI, A, B, aJ, aK, n, aL, aM int32
	var aN, C, aO, D, E, aP, aQ, o, aR, aS, aT, F, aU, G, H, aV int32
	var aW, d, aX, aY int32
	p = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 136224
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136225
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	K = *(*int32)(unsafe.Add(a, _consts[23]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+116))
	c = m.T0[N].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if uint32(R+-4947) < 2 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[23]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if uint32(U+-4945) < 2 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, _consts[23]))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if X&-2 == 4954 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+16))
	if base.B2i32(aa&-2 == 4956) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+16))
	if ad&-2 == 4956 {
		r = c
		goto i
	}
	q = Fn25607(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	r = q
i:
	e = Fn16573(m, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136229
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136230
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(ag < ah) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136231
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	g = Fn3478(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136233
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+16))
	if al&-2 == 4954 {
		t = g
		goto j
	}
	s = Fn25607(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	t = s
j:
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if i == 0 {
		goto b
	}
	an = Fn17007(m, i, u)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
c:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aX
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136254
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	aR = *(*int32)(unsafe.Add(a, _consts[23]))
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(aR+aS<<3)+16))
	if uint32(aT+-4947) < 2 {
		G = c
		goto k
	}
	F = Fn25607(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	G = F
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136256
	H = *(*int32)(unsafe.Add(a, uint32(G)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	if o == 0 {
		goto b
	}
	aV = Fn17007(m, o, H)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = aV
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136250
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	aL = *(*int32)(unsafe.Add(a, _consts[23]))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(aL+aM<<3)+16))
	if uint32(aN+-4945) < 2 {
		D = c
		goto l
	}
	C = Fn25607(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	D = C
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136252
	E = *(*int32)(unsafe.Add(a, uint32(D)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	if n == 0 {
		goto b
	}
	aP = Fn17007(m, n, E)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136246
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	aF = *(*int32)(unsafe.Add(a, _consts[23]))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(aF+aG<<3)+16))
	if aH&-2 == 4954 {
		A = c
		goto m
	}
	z = Fn25607(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	A = z
m:
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136248
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	if l == 0 {
		goto b
	}
	aJ = Fn17007(m, l, B)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = aJ
	goto c
d:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = aq + ar<<3
	as = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if uint32(as+-6443) < 4294967292 {
		d = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136237
	at = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if 4294967291 < uint32(at+-6443) {
		x = l1
		goto n
	}
	w = Fn25607(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	x = w
n:
	j = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136239
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn3477(m, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136240
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136241
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aw < ax {
		goto p
	}
	d = 0
	goto c
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136242
	h = Fn3478(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136244
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h != 0 {
		goto q
	}
	k = 0
e:
	y = Fn17435(m, l0, k)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if y == 0 {
		goto o
	}
	d = y
	goto c
q:
	az = *(*int32)(unsafe.Add(a, _consts[23]))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+16))
	if 4294967247 < uint32(aB+-6457) {
		k = h
		goto e
	}
	aC = Fn25607(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	k = aC
	goto e
}
func Fn17455(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, b, u, E, v, k, f, F, G, H, c, I, J, K, L int32
	var N, O, P, Q, R, g, S, w, T, U, V, W, X, l, n, e int32
	var Y, x, d, Z, aa, ab, o, ac, ad, ae, af, ag, ah, ai, aj, p int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, q, aw, r, ax int32
	var s, h, ay, az, aA, aB, aC, i, y, aD, aE, aF, aG, aH, j, t int32
	var z, aI, A, aJ, aK, B, aL int32
	var aM, aN, aO, aP, aQ float64
	_ = C
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 0 {
		B = u
		goto d
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151270
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == v {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151272
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[23]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+224))
	c = m.T0[H].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 151273
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151274
	J = *(*int32)(unsafe.Add(a, _consts[23]))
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151275
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+104))
	g = m.T0[R].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151276
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	w = 0
	if g == w {
		l = w
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[23]))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+16))
	if uint32(V+-4939) < 2 {
		l = g
		goto c
	}
	W = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = W
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151278
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto b
	}
	e = Fn17456(m, n, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151279
	if e == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151280
	d = Fn16975(m, e, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151282
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	aM = Fn15477(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151284
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	aN = Fn15477(m, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if base.F64_lt(aM, aN) == 0 {
		goto h
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = base.I32_div_s(l0-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151286
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	aO = Fn15477(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151288
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		goto b
	}
	aP = Fn15477(m, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if base.F64_gt(aO, aP) == 0 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151289
	al = Fn17030(m, e, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = base.I32_div_s(l0-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 151274
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+108))
	au = m.T0[at].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	q = Fn17453(m, l0, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151292
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if q == 0 {
		goto b
	}
	r = Fn16958(m, q, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151293
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if s == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151295
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[23]))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+116))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aB != 1 {
		j = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151297
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	y = Fn15495(m, i, float64(0))
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = base.I32_div_s(l0-aG, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aF+aH))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	j = y
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151298
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if r == 0 {
		goto b
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 151300
	if t == 0 {
		goto b
	}
	z = Fn15501(m, t, aQ)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151302
	if j == A {
		goto b
	}
	Fn15496(m, j, z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	B = aK
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn17501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var r, F, b, G, H, I, s, J, K, L, N, i, t, O, j, P int32
	var k, Q, u, R, v, e, S, w, T, U, V, W, x, X, y, Y int32
	var Z, z, aa, A, c, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, l int32
	var al, B, am, f, d, an, ao, g, ap, aq, ar, as, at, au, n, h int32
	var av, aw, C, ax, ay, D, az, aA, o, aB, aC, aD, aE, aF, aG int32
	var p, q, E int64
	var aH, aI float64
	r = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	s = 2048
	J = base.I32_div_s(l0-I, s)
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = base.I32_div_s(l0-L, s)
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156130
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	t = Fn17488(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156132
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if i == 0 {
		goto b
	}
	j = Fn17976(m, i, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 156133
	k = Fn17494(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156134
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156135
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	u = Fn18266(m, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156136
	v = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	e = Fn17681(m, l2, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156138
	w = Fn17488(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156140
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if e == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[23]))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+100))
	x = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 156141
	if l6 == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156142
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l6
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if Y&1 != 0 {
		goto g
	}
	Fn12513(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	z = *(*int32)(unsafe.Add(a, _consts[191]))
	if l6 == z {
		f = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156143
	aa = 0
	A = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	if l1 == aa {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156144
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn17681(m, l1, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+16))
	if ae&-2 == 6894 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156146
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+140))
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 156147
	l = Fn22911(m, 83060024)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156148
	B = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	Fn12479(m, l, 0, l6, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156149
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f != 0 {
		d = f
		goto d
	}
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
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 156146
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156150
	an = Fn12493(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156151
	g = Fn12494(m, d, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156153
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+100))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto e
	}
	n = b + 20
	q = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156154
	h = Fn22911(m, 83112392)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156155
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	E = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = E
	o = h
f:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = base.I32_div_s(l0-aD, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aC+aE))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aF
	m.G0 = b + 48
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l6
	d = l6
	goto d
e:
	if l7 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156156
	aw = 0
	C = *(*int32)(unsafe.Add(a, _consts[193]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if l4 == aw {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156157
	aH = *(*float64)(unsafe.Add(a, uint32(l4)+32))
	aI = *(*float64)(unsafe.Add(a, uint32(l4)+16))
	ax = Fn12501(m, d, j, k, l5, l3, C, u, x, aH, aI)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = ax
	goto f
j:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156158
	az = Fn9501(m, d, l5, k, j, l3, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = az
	goto f
}
func Fn17621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, J, b, K, h, i, x, L, N, O, P, c, Q, j, k, y int32
	var R, z, A, S, T, U, d, V, l, n, o, W, X, Y, Z, aa int32
	var p, ab, ac, ad, e, ae, f, af, ag, ah, B, ai, aj, ak, al, C int32
	var am, q, r, D, an, s, ao, t, E, F, ap, aq, ar, as, at, u int32
	var g, v, G, au, av, aw, ax, H, ay, I, az, aA, aB, aC, aD, aE int32
	var aF float64
	w = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 821730322939908
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == w {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191326
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto a
	}
	x = Fn17961(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 191327
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191328
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+192))
	c = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l1, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191329
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191330
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	y = Fn12395(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191331
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if c == 0 {
		goto a
	}
	z = y
	A = 191332
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	S = *(*int32)(unsafe.Add(a, _consts[23]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+192))
	d = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191335
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191336
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	o = Fn12395(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191338
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		goto a
	}
	X = Fn12321(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191340
	p = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if d == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+192))
	e = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191344
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	af = *(*int32)(unsafe.Add(a, _consts[23]))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+184))
	B = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191346
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	if f == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+152))
	C = m.T0[al].(func(*base.Module, int32, int32) int32)(m, f, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191347
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		goto a
	}
	D = Fn18206(m, r, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191350
	s = Fn13826(m, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191351
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if t == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191353
	aF = *(*float64)(unsafe.Add(a, uint32(t)+24))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	if s == E {
		goto a
	}
	F = Fn13685(m, s, aF)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191355
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if e == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+120))
	m.T0[as].(func(*base.Module, int32, int32))(m, e, F)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191356
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191358
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if v == 0 {
		goto a
	}
	G = Fn17961(m, v)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191359
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	av = *(*int32)(unsafe.Add(a, _consts[23]))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(av+aw<<3)+192))
	H = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191361
	if g == I {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[23]))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+148))
	m.T0[aB].(func(*base.Module, int32, int32))(m, g, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aD
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191333
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if c == 0 {
		goto a
	}
	z = k
	A = 191334
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191341
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	Z = Fn12321(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 191343
	p = Z
	goto f
}
func Fn18613(m *base.Module) {
	a := m.M
	var s, t, b, u, e, v, w, r, x, y, z, f, A, B, C, D int32
	var E, F, g, G, H, I, J, K, L, h, N, O, P, Q, R, S int32
	var i, T, U, V, W, X, Y, j, Z, aa, ab, ac, ad, ae, k, af int32
	var ag, ah, ai, aj, ak, l, al, am, an, ao, ap, aq, n, ar, as, at int32
	var au, av, aw, o, ax, ay, az, aA, aB, aC, p, aD, aE, aF, aG, aH int32
	var aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, q, aR, aS, aT, aU, aV int32
	var aW, c, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132832
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	e = Fn22911(m, 83320432)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132833
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = *(*int32)(unsafe.Add(a, _consts[194]))
	r = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = base.I32_div_s(e-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, _consts[195])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132834
	f = Fn22911(m, 83320432)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132835
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	B = *(*int32)(unsafe.Add(a, _consts[196]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = base.I32_div_s(f-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[197])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132836
	g = Fn22911(m, 83320432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132837
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	H = *(*int32)(unsafe.Add(a, _consts[198]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = base.I32_div_s(g-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[199])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132838
	h = Fn22911(m, 83320432)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132839
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	O = *(*int32)(unsafe.Add(a, _consts[200]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	S = base.I32_div_s(h-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[201])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132840
	i = Fn22911(m, 83320432)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132841
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	U = *(*int32)(unsafe.Add(a, _consts[202]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = base.I32_div_s(i-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[203])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132842
	j = Fn22911(m, 83320432)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132843
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	aa = *(*int32)(unsafe.Add(a, _consts[204]))
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = base.I32_div_s(j-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, _consts[205])) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132844
	k = Fn22911(m, 83320432)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	ag = *(*int32)(unsafe.Add(a, _consts[206]))
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = base.I32_div_s(k-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ag
	*(*int32)(unsafe.Add(a, _consts[207])) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132846
	l = Fn22911(m, 83320432)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	am = *(*int32)(unsafe.Add(a, _consts[208]))
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = base.I32_div_s(l-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = am
	*(*int32)(unsafe.Add(a, _consts[209])) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132848
	n = Fn22911(m, 83320432)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132849
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	as = *(*int32)(unsafe.Add(a, _consts[210]))
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = base.I32_div_s(n-av, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = as
	*(*int32)(unsafe.Add(a, _consts[211])) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132850
	o = Fn22911(m, 83320432)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132851
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ay = *(*int32)(unsafe.Add(a, _consts[212]))
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = base.I32_div_s(o-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 9
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ay
	*(*int32)(unsafe.Add(a, _consts[213])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132852
	p = Fn22911(m, 83320432)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132853
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aE = *(*int32)(unsafe.Add(a, _consts[214]))
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = base.I32_div_s(p-aH, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aG+aI))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aE
	*(*int32)(unsafe.Add(a, _consts[215])) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132854
	d = Fn22911(m, 83320432)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132855
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	aK = *(*int32)(unsafe.Add(a, _consts[216]))
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = base.I32_div_s(d-aN, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aM+aO))) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 11
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	*(*int32)(unsafe.Add(a, _consts[217])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132856
	aP = Fn25510(m, 83320432)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = Fn22907(m, aP, 12)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		aS = 0
		aT = *(*int32)(unsafe.Add(a, _consts[195]))
		aU = *(*int32)(unsafe.Add(a, _consts[3]))
		aV = *(*int32)(unsafe.Add(a, _consts[4]))
		aW = base.I32_div_s(q-aV, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(aU+aW))) = uint8(aS)
		c = (q + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(c))) = aT
		aX = *(*int32)(unsafe.Add(a, _consts[197]))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
		aY = *(*int32)(unsafe.Add(a, _consts[199]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
		aZ = *(*int32)(unsafe.Add(a, _consts[201]))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
		a0 = *(*int32)(unsafe.Add(a, _consts[203]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = a0
		a1 = *(*int32)(unsafe.Add(a, _consts[205]))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = a1
		a2 = *(*int32)(unsafe.Add(a, _consts[207]))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
		a3 = *(*int32)(unsafe.Add(a, _consts[209]))
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = a3
		a4 = *(*int32)(unsafe.Add(a, _consts[211]))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = a4
		a5 = *(*int32)(unsafe.Add(a, _consts[213]))
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = a5
		a6 = *(*int32)(unsafe.Add(a, _consts[215]))
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = a6
		*(*int32)(unsafe.Add(a, _consts[218])) = q
		a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = a7
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18627(m *base.Module) {
	a := m.M
	var s, t, b, u, e, v, w, r, x, y, z, f, A, B, C, D int32
	var E, F, g, G, H, I, J, K, L, h, N, O, P, Q, R, S int32
	var i, T, U, V, W, X, Y, j, Z, aa, ab, ac, ad, ae, k, af int32
	var ag, ah, ai, aj, ak, l, al, am, an, ao, ap, aq, n, ar, as, at int32
	var au, av, aw, o, ax, ay, az, aA, aB, aC, p, aD, aE, aF, aG, aH int32
	var aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, q, aR, aS, aT, aU, aV int32
	var aW, c, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174235
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	e = Fn22911(m, 83321592)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174236
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = *(*int32)(unsafe.Add(a, _consts[196]))
	r = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = base.I32_div_s(e-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, _consts[219])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174237
	f = Fn22911(m, 83321592)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174238
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	B = *(*int32)(unsafe.Add(a, _consts[220]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = base.I32_div_s(f-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[221])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174239
	g = Fn22911(m, 83321592)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174240
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	H = *(*int32)(unsafe.Add(a, _consts[222]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = base.I32_div_s(g-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[223])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174241
	h = Fn22911(m, 83321592)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174242
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	O = *(*int32)(unsafe.Add(a, _consts[224]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	S = base.I32_div_s(h-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[225])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174243
	i = Fn22911(m, 83321592)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174244
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	U = *(*int32)(unsafe.Add(a, _consts[226]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = base.I32_div_s(i-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[227])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174245
	j = Fn22911(m, 83321592)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174246
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	aa = *(*int32)(unsafe.Add(a, _consts[228]))
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = base.I32_div_s(j-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, _consts[229])) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174247
	k = Fn22911(m, 83321592)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174248
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	ag = *(*int32)(unsafe.Add(a, _consts[230]))
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = base.I32_div_s(k-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ag
	*(*int32)(unsafe.Add(a, _consts[231])) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174249
	l = Fn22911(m, 83321592)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	am = *(*int32)(unsafe.Add(a, _consts[232]))
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = base.I32_div_s(l-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = am
	*(*int32)(unsafe.Add(a, _consts[233])) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174251
	n = Fn22911(m, 83321592)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174252
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	as = *(*int32)(unsafe.Add(a, _consts[234]))
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = base.I32_div_s(n-av, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = as
	*(*int32)(unsafe.Add(a, _consts[235])) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174253
	o = Fn22911(m, 83321592)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ay = *(*int32)(unsafe.Add(a, _consts[194]))
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = base.I32_div_s(o-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 9
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ay
	*(*int32)(unsafe.Add(a, _consts[236])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174255
	p = Fn22911(m, 83321592)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174256
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aE = *(*int32)(unsafe.Add(a, _consts[237]))
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = base.I32_div_s(p-aH, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aG+aI))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aE
	*(*int32)(unsafe.Add(a, _consts[238])) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174257
	d = Fn22911(m, 83321592)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174258
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	aK = *(*int32)(unsafe.Add(a, _consts[239]))
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = base.I32_div_s(d-aN, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aM+aO))) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 11
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	*(*int32)(unsafe.Add(a, _consts[240])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174259
	aP = Fn25510(m, 83321592)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = Fn22907(m, aP, 12)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		aS = 0
		aT = *(*int32)(unsafe.Add(a, _consts[219]))
		aU = *(*int32)(unsafe.Add(a, _consts[3]))
		aV = *(*int32)(unsafe.Add(a, _consts[4]))
		aW = base.I32_div_s(q-aV, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(aU+aW))) = uint8(aS)
		c = (q + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(c))) = aT
		aX = *(*int32)(unsafe.Add(a, _consts[221]))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
		aY = *(*int32)(unsafe.Add(a, _consts[223]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
		aZ = *(*int32)(unsafe.Add(a, _consts[225]))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
		a0 = *(*int32)(unsafe.Add(a, _consts[227]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = a0
		a1 = *(*int32)(unsafe.Add(a, _consts[229]))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = a1
		a2 = *(*int32)(unsafe.Add(a, _consts[231]))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
		a3 = *(*int32)(unsafe.Add(a, _consts[233]))
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = a3
		a4 = *(*int32)(unsafe.Add(a, _consts[235]))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = a4
		a5 = *(*int32)(unsafe.Add(a, _consts[236]))
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = a5
		a6 = *(*int32)(unsafe.Add(a, _consts[238]))
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = a6
		*(*int32)(unsafe.Add(a, _consts[241])) = q
		a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = a7
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn18947(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, P, b, Q, d, R, k, S, t, u, l, v, w, T, n, U int32
	var x, y, o, z, p, V, q, W, A, r, B, X, Y, Z, aa, e int32
	var ab, C, D, ac, ad, ae, af, f, ag, E, ah, ai, aj, c, ak, F int32
	var al, am, an, ao, g, ap, aq, ar, G, as, at, au, av, h, aw, H int32
	var i, j, ax, ay, az, aA, I, aB, J, aC, aD, aE, aF, aG, aH int32
	var s int64
	var K, aI, aJ, aK, L, N float64
	_ = O
	O = 0
	P = m.G0
	b = P - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 742595550511110
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	K = float64(22)
	d = Fn13622(m, K, K)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172900
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	S = 0
	t = *(*int32)(unsafe.Add(a, _consts[242]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if k == S {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172902
	v = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if l == 0 {
		goto b
	}
	w = Fn12318(m, l, u, t, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172903
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	U = 0
	x = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if n == U {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172905
	z = *(*int32)(unsafe.Add(a, uint32(n)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if o == 0 {
		goto b
	}
	p = Fn12318(m, o, y, x, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172907
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	aI = Fn17892(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172909
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto b
	}
	B = Fn18270(m, r, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 172910
	if d == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172911
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172912
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+192))
	e = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l1, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172914
	if p == C {
		goto b
	}
	D = Fn12321(m, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172916
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	if e == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[23]))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+192))
	f = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172918
	if f == E {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[23]))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+192))
	c = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172919
	if c == F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172920
	al = *(*int32)(unsafe.Add(a, _consts[23]))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+120))
	m.T0[an].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172921
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ap = *(*int32)(unsafe.Add(a, _consts[23]))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+184))
	G = m.T0[ar].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172923
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	if g == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(at+au<<3)+152))
	h = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172924
	if h == H {
		goto b
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(h)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172925
	j = Fn22911(m, 83039216)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172926
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	L = float64(22)
	N = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_mul(base.F64_sub(L, aK), N)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_mul(base.F64_sub(L, aJ), N)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172927
	ay = *(*int32)(unsafe.Add(a, _consts[23]))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+192))
	I = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172929
	if i == J {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[23]))
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)+148))
	m.T0[aE].(func(*base.Module, int32, int32))(m, i, I)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = aG
		m.G0 = b + 48
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20650(m *base.Module) int32 {
	a := m.M
	var p, q, b, r, i, s, t, u, j, v, w, x, c, y, z, A int32
	var B, C, D, E, d, F, G, H, I, J, K, e, L, N, O, k int32
	var P, Q, R, S, T, U, V, W, X, f, Y, Z, aa, ab, l, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, g, al, am, an, n, ao, ap, aq int32
	var ar, as, at, au, av, aw, h, ax, ay, az, aA, o, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78262
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	i = *(*int32)(unsafe.Add(a, _consts[244]))
	if i&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[244])) = i | 1
	Fn20649(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78263
	t = Fn25522(m, 83423536)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = Fn1569(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78264
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	w = Fn25510(m, 83183456)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = Fn22907(m, w, 13)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78265
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	z = Fn15630(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78266
	F = Fn15626(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78267
	e = Fn22911(m, 83202184)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	N = *(*int32)(unsafe.Add(a, _consts[245]))
	Fn15622(m, e, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78269
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	S = Fn15629(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	X = base.I32_div_s(c-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78270
	f = Fn22911(m, 83202184)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78271
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Z = *(*int32)(unsafe.Add(a, _consts[64]))
	aa = *(*int32)(unsafe.Add(a, _consts[246]))
	Fn15624(m, f, 1, Z, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = base.I32_div_s(c-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78272
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	af = Fn15629(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = base.I32_div_s(c-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78273
	g = Fn22911(m, 83202184)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78274
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	am = *(*int32)(unsafe.Add(a, _consts[247]))
	Fn15622(m, g, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = base.I32_div_s(c-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ar = Fn15629(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = base.I32_div_s(c-av, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78276
	h = Fn22911(m, 83202184)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78277
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ay = *(*int32)(unsafe.Add(a, _consts[119]))
	az = *(*int32)(unsafe.Add(a, _consts[248]))
	Fn15624(m, h, 1, ay, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = 0
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = base.I32_div_s(c-aC, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aB+aD))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78278
	aE = Fn15626(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = base.I32_div_s(c-aI, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aH+aJ))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78279
	aK = *(*int32)(unsafe.Add(a, _consts[69]))
	aL = Fn18056(m, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	aQ = base.I32_div_s(c-aP, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aO+aQ))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78280
	aR = Fn15626(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	aW = base.I32_div_s(c-aV, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aU+aW))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78281
	aX = Fn15631(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	a2 = base.I32_div_s(c-a1, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a0+a2))) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78282
	a3 = Fn15228(m, j, c)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = a5
		m.G0 = b + 32
		return a3
	}
a:
	return 0
}
func Fn20751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, H, b, I, J, K, L, N, O, c, s, P, t, Q, R, i int32
	var S, f, T, U, u, V, W, v, X, w, Y, x, Z, aa, y, ab int32
	var z, ac, ad, A, ae, af, j, ag, k, ah, ai, aj, l, B, n, d int32
	var ak, C, D, al, am, an, ao, E, ap, F, aq, ar, as, o, at, au int32
	var p, av, aw, e, ax, G, ay, g, az, aA, aB, aC, q, aD, aE, aF int32
	var aG, aH int32
	var r int64
	_, _ = at, av
	h = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	base.MemoryFill(m, b+20, h, int32(44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77356
	if l1 == h {
		c = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if L&-2 == 1466 {
		c = l1
		goto c
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77357
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77358
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	s = 0
	P = *(*int32)(unsafe.Add(a, _consts[249]))
	t = Fn15667(m, l3, P, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77359
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	R = *(*int32)(unsafe.Add(a, _consts[119]))
	i = Fn15667(m, l3, R, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77360
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	f = Fn22911(m, 82593744)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	U = *(*int32)(unsafe.Add(a, _consts[250]))
	u = Fn15667(m, l3, U, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77362
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	Fn2313(m, f, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77363
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	X = *(*int32)(unsafe.Add(a, _consts[251]))
	w = Fn15667(m, l3, X, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77364
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	x = Fn20749(m, b, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77365
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	aa = *(*int32)(unsafe.Add(a, _consts[252]))
	y = Fn15667(m, l3, aa, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77366
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	z = Fn20749(m, b, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77367
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	ad = *(*int32)(unsafe.Add(a, _consts[253]))
	A = Fn15667(m, l3, ad, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if A != 0 {
		j = A
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[254]))
	j = af
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77368
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	ag = *(*int32)(unsafe.Add(a, _consts[69]))
	k = Fn15667(m, l3, ag, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if k == 0 {
		l = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77369
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	ai = Fn18063(m, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = ai
e:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77370
	if c == B {
		goto b
	}
	n = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77371
	d = Fn22911(m, 83414680)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77372
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	am = int32(*(*uint8)(unsafe.Add(a, _consts[255])))
	if am&1 != 0 {
		goto f
	}
	Fn18259(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77373
	ao = 0
	E = *(*int32)(unsafe.Add(a, _consts[256]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	Fn20499(m, d, j, C, D, base.B2i32(al|t != 0), l, ao, E, 30)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = 0
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	as = base.I32_div_s(d-ar, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aq+as))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = z
	r = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = r
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77375
	o = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == F {
		goto b
	}
	at = Fn4068(m, o, i, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77377
	p = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	av = Fn3462(m, p, i, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77378
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = Fn22911(m, 83418160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77379
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	G = *(*int32)(unsafe.Add(a, _consts[257]))
	if G&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[257])) = G | 1
	Fn20574(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
g:
	g = 0
	az = *(*int32)(unsafe.Add(a, _consts[258]))
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = base.I32_div_s(e-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 77382
	q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == g {
		goto b
	}
	Fn20623(m, q, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77383
	aE = Fn8460(m)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aG
		m.G0 = b + 64
		return aE
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, b, J, g, K, L, n, o, h, p, N, i, O, P, Q int32
	var R, w, S, d, j, T, q, U, V, W, X, Y, Z, aa, x, r int32
	var ab, y, ac, e, ad, ae, af, ag, f, ah, k, ai, s, l, aj, ak int32
	var al, am, z, an, A, B, ao, c, ap, aq, ar, as, at, au, av, t int32
	var aw, ax, C, ay, az, u, aA, aB, aC int32
	var D int64
	var v, E, F, G, aD, aE float64
	_ = ay
	H = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 774859344838661
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	g = Fn22911(m, 82646704)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180412
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn3419(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180413
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if n == 0 {
		goto b
	}
	o = n
	h = 1
d:
	p = h + -1
	N = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if N <= p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180414
	i = Fn3618(m, o, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180416
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if uint32(R+-6721) < 2 {
		d = i
		goto f
	}
	w = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	d = w
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180417
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180418
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if T <= 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32((j+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180420
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if q == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[259]))
	V = Fn1714(m, q, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180421
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	X = Fn20480(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180422
	Z = Fn20481(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180424
	if r == 0 {
		goto b
	}
	v = Fn20590(m, r, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180425
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	y = Fn20476(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180426
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	e = Fn20867(m, l0, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180427
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180428
	ae = *(*int32)(unsafe.Add(a, _consts[23]))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+152))
	f = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180429
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if p == ai+-1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180430
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	l = Fn3618(m, k, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180432
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[23]))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+16))
	if uint32(am+-6721) < 2 {
		A = l
		goto i
	}
	z = Fn25607(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	A = z
i:
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180434
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	if s == 0 {
		goto b
	}
	E = Fn20590(m, s, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180435
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	c = Fn22911(m, 83430896)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180436
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if f == 0 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180437
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = base.I32_div_s(c-at, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(as+au))) = uint8(aq)
	G = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_sub(base.F64_mul(base.F64_add(v, E), G), base.F64_mul(F, G))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	aD = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aD
	*(*int32)(unsafe.Add(a, _consts[0])) = ar
	aE = *(*float64)(unsafe.Add(a, uint32(f)+16))
	av = base.F64_le(F, base.F64_sub(E, v))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180439
	C = c
j:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	if g == 0 {
		goto b
	}
	ay = Fn3413(m, g, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180413
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if u != 0 {
		o = u
		h = h + 1
		goto d
	}
b:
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
g:
	Fn22930(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	m.G0 = b + 48
	return g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180440
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	t = Fn22911(m, 83430896)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180441
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	Fn20953(m, t, e, base.F64_add(v, float64(12)), f, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180443
	C = t
	goto j
}
func Fn21291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, N, b, O, l, P, Q, R, S, T, U, V, z, A, B, W int32
	var X, n, d, Y, g, o, Z, aa, p, h, i, ab, ac, ad, ae, C int32
	var af, c, ag, ah, ai, D, aj, ak, al, E, am, F, an, G, q, ao int32
	var r, s, ap, aq, ar, as, t, at, au, u, e, av, aw, ax, H, v int32
	var j, k, ay, az, aA, aB, I, aC, f, aD, aE, aF, aG, J, aH, w int32
	var aI, x, y, aJ, aK, aL, aM, K, aN, aO, aP int32
	L = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == L {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137106
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn7834(m, l, l1, P+l2, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137107
	R = Fn21308(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137109
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = Fn21311(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = U + -1
	A = 0
	if A < z {
		goto e
	}
	B = A
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137110
	W = Fn21309(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137112
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto b
	}
	d = Fn3477(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137113
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	g = T + l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	o = B + l3
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(Z < aa) == 0 {
		t = o
		goto g
	}
	p = o
	h = W + l3
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137115
	i = Fn3478(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137117
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+16))
	if 4294967293 < uint32(ae+-6247) {
		c = i
		goto i
	}
	C = Fn25607(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	c = C
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137118
	ag = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ah = Fn21312(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137119
	D = g + -2 - ag
	Fn21291(m, c, l1, D, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ak == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137120
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != 0 {
		goto k
	}
	F = 0
l:
	G = al + F + -1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137121
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137122
	q = ah + h
	Fn7793(m, l1, G+D, g, q)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137123
	if q < p {
		goto n
	}
	r = q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137124
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ar < as {
		p = r
		h = aq + (ap + h)
		goto h
	}
	t = r
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137125
	at = Fn21309(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137127
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if u == 0 {
		goto b
	}
	e = Fn3477(m, u)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137128
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(aw < ax) == 0 {
		goto p
	}
	H = g + 3
	v = t
	j = at + l3
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137130
	k = Fn3478(m, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137132
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[23]))
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+16))
	if 4294967293 < uint32(aB+-6247) {
		f = k
		goto r
	}
	I = Fn25607(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	f = I
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137133
	aD = Fn21312(m, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137134
	Fn21291(m, f, l1, H, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aG != 0 {
		goto s
	}
	J = 24
t:
	aH = *(*int32)(unsafe.Add(a, uint32(f+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137135
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137136
	w = aD + j
	Fn7793(m, l1, g, aH+H, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137137
	if w < v {
		goto u
	}
	x = w
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137138
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	if y == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aL < aM {
		v = x
		j = aK + (aJ + j)
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137140
	K = x
w:
	Fn7794(m, l1, g, o, K)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	m.G0 = b + 32
	return
a:
	return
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
e:
	B = z
	goto f
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = an
	goto m
k:
	am = *(*int32)(unsafe.Add(a, uint32(E)+24))
	F = am
	goto l
n:
	r = p
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137140
	if l1 == 0 {
		goto b
	}
	K = t
	goto w
s:
	J = 28
	goto t
u:
	x = v
	goto v
}
func Fn21492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, b, D, u, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, c, R, l, v, S, e, T, U, f, V, W, X, g, Y, Z int32
	var aa, n, ab, ac, h, ad, ae, o, i, af, ag, ah, ai, w, aj, p int32
	var ak, al, am, an, j, ao, q, ap, aq, ar, as, at, r, au, av, x int32
	var s, k, aw, y, ax, ay, az, aA, aB, d, aC, aD, t, aE, aF, z int32
	var aG, aH, aI int32
	var A int64
	_, _, _, _, _ = B, W, Z, ab, au
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 224158638145540
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	u = *(*int32)(unsafe.Add(a, _consts[260]))
	if u&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[260])) = u | 1
	Fn21484(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52192
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52193
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	F = *(*int32)(unsafe.Add(a, _consts[261]))
	G = Fn1714(m, l1, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52194
	I = *(*int32)(unsafe.Add(a, _consts[254]))
	J = Fn1714(m, l1, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto g
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[262]))
	c = L
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52197
	R = 0
	l = *(*int32)(unsafe.Add(a, _consts[263]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l == R {
		goto b
	}
	v = Fn3917(m, l, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 52198
	e = Fn22911(m, 82569200)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52199
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn1584(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52200
	f = Fn1572(m, e, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52201
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52202
	W = Fn1586(m, f, 10)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52203
	g = Fn1572(m, f, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52204
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52205
	Z = Fn1586(m, g, 10)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52206
	if v != 0 {
		goto h
	}
	n = l2
i:
	ab = Fn2225(m, g, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52207
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn1573(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52209
	ae = 0
	o = *(*int32)(unsafe.Add(a, _consts[264]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if o == ae {
		goto b
	}
	i = Fn4397(m, o, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52210
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+16))
	if 4294967291 < uint32(ai+-3835) {
		d = i
		goto c
	}
	w = Fn25607(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if w != 0 {
		d = w
		goto c
	}
j:
	if v != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 52211
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52212
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	p = Fn1740(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52214
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[265]))
	am = Fn2169(m, p, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 52219
	j = Fn22911(m, 83470760)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52220
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	q = 0
	Fn21834(m, j, l0, c, n, q, q, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52221
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aq = *(*int32)(unsafe.Add(a, _consts[262]))
	ar = Fn1714(m, c, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+40)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52223
	at = 0
	r = *(*int32)(unsafe.Add(a, _consts[264]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if r == at {
		goto b
	}
	au = Fn4399(m, r, h, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52225
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	s = *(*int32)(unsafe.Add(a, _consts[264]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if s == x {
		goto b
	}
	k = Fn4397(m, s, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52226
	if k == y {
		d = 0
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[23]))
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+16))
	if 4294967291 < uint32(az+-3835) {
		d = k
		goto c
	}
	aA = Fn25607(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
c:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aC
	m.G0 = b + 32
	return d
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52215
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	t = Fn22911(m, 83450944)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52216
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	aF = *(*int32)(unsafe.Add(a, _consts[266]))
	z = Fn21480(m, aF, l0, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52217
	Fn1605(m, t, z)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 52218
	Fn22925(m, t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52195
	N = *(*int32)(unsafe.Add(a, _consts[267]))
	O = Fn1714(m, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		c = l1
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[268]))
	c = Q
	goto d
h:
	n = 0
	goto i
}
func Fn22096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, P, b, Q, c, h, R, S, o, e, T, B, U, V, p, W int32
	var C, X, D, q, Y, r, E, F, G, H, I, s, Z, i, aa, ab int32
	var ac, j, ad, k, ae, af, ag, ah, t, ai, u, f, aj, d, ak, J int32
	var al, v, am, an, w, ao, ap, aq, ar, as, at, au, av, aw int32
	var K int64
	var x, l, L, g, y, n, ax, ay, az float32
	var N, aA, O, aB, z, aC float64
	A = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 903175787773957
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if l1 == A {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if h != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210288
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210289
	R = Fn1709(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 1 <= R {
		goto f
	}
	N = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210293
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	p = Fn22907(m, 82492296, 3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = 16
	*(*int64)(unsafe.Add(a, uint32(b+C))) = 4596373779801702400
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4605380979056443392
	*(*float64)(unsafe.Add(a, uint32(b))) = N
	X = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = X - C
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	if D < 1 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = (p + 15) & -4
	E = Y
	F = D
i:
	G = (E + 7) & -8
	H = G + 8
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = H
	aA = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float32)(unsafe.Add(a, uint32(r))) = base.F32_demote_f64(aA)
	I = F + -1
	if I != 0 {
		r = r + 4
		E = H
		F = I
		goto i
	}
h:
	f = p
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210302
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	n = Fn22243(m, 0, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 210303
	d = Fn22911(m, 83482584)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210304
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if al <= 0 {
		goto d
	}
	v = (f + 15) & -4
	ax = *(*float32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210305
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am <= 1 {
		goto d
	}
	ay = *(*float32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210306
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if an <= 2 {
		goto d
	}
	az = *(*float32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210307
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 898726201655296
	Fn21872(m, d, w, w)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	at = base.I32_div_s(d-as, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ar+at))) = uint8(aq)
	*(*float32)(unsafe.Add(a, uint32(d)+60)) = n
	*(*float32)(unsafe.Add(a, uint32(d)+28)) = base.F32_mul(n, az)
	*(*float32)(unsafe.Add(a, uint32(d)+24)) = base.F32_mul(n, ay)
	*(*float32)(unsafe.Add(a, uint32(d)+20)) = base.F32_mul(n, ax)
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = au
	m.G0 = b + 80
	return d
d:
	Fn22930(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210295
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	s = Fn13437(m, 100)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210297
	if i == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[23]))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+100))
	j = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, i, s, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210299
	if k == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[23]))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+104))
	O = m.T0[ag].(func(*base.Module, int32, int32, int32) float64)(m, k, s, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210300
	t = Fn22907(m, 82492296, 3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210301
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	if j == 0 {
		goto b
	}
	u = (t + 15) & -4
	aB = *(*float64)(unsafe.Add(a, uint32(j)+8))
	z = float64(100)
	*(*float32)(unsafe.Add(a, uint32(u))) = base.F32_demote_f64(base.F64_div(aB, z))
	aC = *(*float64)(unsafe.Add(a, uint32(j)+16))
	*(*float32)(unsafe.Add(a, uint32(u)+8)) = base.F32_demote_f64(base.F64_div(O, z))
	*(*float32)(unsafe.Add(a, uint32(u)+4)) = base.F32_demote_f64(base.F64_div(base.F64_sub(aC, O), z))
	f = t
	goto j
f:
	x = float32(0)
	o = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210290
	e = Fn1702(m, c, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210291
	if e&64512 == 56320 {
		y = x
		goto l
	}
	l = float32(1)
	if uint32(e+-65280) < 240 {
		g = l
		goto c
	}
	if uint32(e+-63744) < 512 {
		g = l
		goto c
	}
	if e&-256 == 4352 {
		g = l
		goto c
	}
	if uint32(e+-11904) < 43392 {
		g = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210292
	if e&64512 == 55296 {
		goto m
	}
	L = float32(0.5)
n:
	g = L
c:
	y = base.F32_add(x, g)
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 210289
	B = o + 1
	U = Fn1709(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B < U {
		x = y
		o = B
		goto k
	}
	N = base.F64_promote_f32(y)
	goto g
a:
	return 0
m:
	L = float32(1)
	goto n
}
func Fn22964(m *base.Module, l0 float64, l1 int32) {
	a := m.M
	var a7, a8, b, a9, I, g, ba, d, J, K, L, Y, r, bb, u, bc int32
	var v, N, w, Z, x, j, bd, aa, be, bf, c, bg, O, y, P, ab int32
	var ac, h, bh, bi, bj, z, A, ad, B, bk, ae, k, bl, af, ag, Q int32
	var ah, bm, bn, bo, R, bp, bq, br int32
	var C, bs, D, ai, l, aj, n, ak, E, al, am, an, ao, ap, aq, ar int64
	var as, s, S, at, au, av, o, aw, F, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, e, T, aG, aH, aI, p, aJ, G, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, q, aV, H, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, t, U, bt, bu, f, V, bv, bw, bx, a5, by, bz, bA, i, W int64
	var a6, X int64
	_ = bc
	a7 = 0
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38282
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	if base.F64_ne(l0, l0) != 0 {
		goto h
	}
	C = base.I64_reinterpret_f64(l0)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38283
	if l1 == 0 {
		goto c
	}
	bs = int64(uint64(C) >> 63)
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bs)
	I = base.I32_wrap_i64(int64(uint64(C)>>52)) & 2047
	D = C & 4503599627370495
	if D != 0 {
		goto d
	}
	if I != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	ah = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ah
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = bm
	m.G0 = b + 32
	return
h:
	C = 9221120237041090560
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38312
	R = Fn22911(m, 82573472)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38313
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	Fn1610(m, R)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38314
	Fn22925(m, R)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22930(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if I != 0 {
		goto l
	}
	ai = base.I64_clz(D)
	g = 12 - base.I32_wrap_i64(ai)
	l = D << (uint(52-(ai^63)) % 64)
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38284
	ba = 0
	d = *(*int32)(unsafe.Add(a, _consts[269]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == ba {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J < 0 {
		goto k
	}
	if J != 0 {
		goto n
	}
	w = -1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38286
	Z = w >> 31
	x = w ^ Z - Z
	j = x + 1
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bd <= j {
		goto a
	}
	aa = (d + 13) & -2
	be = int32(*(*int16)(unsafe.Add(a, uint32(aa+j<<1))))
	bf = 0
	c = *(*int32)(unsafe.Add(a, _consts[270]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38287
	if c == bf {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38288
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg <= j {
		goto a
	}
	O = (c + 19) & -8
	aj = *(*int64)(unsafe.Add(a, uint32(O+j<<3)))
	y = g - be + 12
	n = 32
	ak = int64(uint64(aj) >> (uint(n) % 64))
	E = 4294967295
	al = l & E
	am = ak * al
	an = int64(uint64(l) >> (uint(n) % 64))
	ao = aj & E
	ap = ao * an
	aq = ao * al
	ar = int64(uint64(aq)>>(uint(n)%64)) + am&E + ap&E
	as = int64(uint64(am)>>(uint(n)%64)) + ak*an + int64(uint64(ap)>>(uint(n)%64)) + int64(uint64(ar)>>(uint(n)%64))
	if y == 0 {
		s = as
		goto o
	}
	s = as<<(uint(base.I64_extend_i32_u(y))%64) | int64(uint64(ar<<32|aq&4294967295)>>(uint(base.I64_extend_i32_u(0-y))%64))
o:
	S = *(*int64)(unsafe.Add(a, _consts[271]))
	if S < s {
		A = x
		e = s
		ad = y
		B = j
		goto p
	}
	if uint64(S) < uint64(s) {
		ac = x
		h = j
		goto q
	}
	P = x
	at = s
r:
	ab = P + -1
	au = at*10 + 9
	if uint64(au) <= uint64(S) {
		P = ab
		at = au
		goto r
	}
	ac = ab
	h = P + 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38292
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if h < 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh <= h {
		goto a
	}
	bi = int32(*(*int16)(unsafe.Add(a, uint32(aa+h<<1))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38294
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj <= h {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(O+h<<3)))
	z = g - bi + 12
	o = 32
	aw = int64(uint64(av) >> (uint(o) % 64))
	F = 4294967295
	ax = l & F
	ay = aw * ax
	az = int64(uint64(l) >> (uint(o) % 64))
	aA = av & F
	aB = aA * az
	aC = aA * ax
	aD = int64(uint64(aC)>>(uint(o)%64)) + ay&F + aB&F
	aE = int64(uint64(ay)>>(uint(o)%64)) + aw*az + int64(uint64(aB)>>(uint(o)%64)) + int64(uint64(aD)>>(uint(o)%64))
	if z == 0 {
		aF = aE
		goto s
	}
	aF = aE<<(uint(base.I64_extend_i32_u(z))%64) | int64(uint64(aD<<32|aC&4294967295)>>(uint(base.I64_extend_i32_u(0-z))%64))
s:
	A = ac
	e = aF
	ad = z
	B = h
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38297
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk <= B {
		goto a
	}
	T = 1
	aG = l << (uint(T) % 64)
	aH = aG | T
	ae = O + B<<3
	aI = *(*int64)(unsafe.Add(a, uint32(ae)))
	k = ad + -1
	p = 32
	aJ = int64(uint64(aI) >> (uint(p) % 64))
	G = 4294967295
	aK = aH & G
	aL = aJ * aK
	aM = int64(uint64(aH) >> (uint(p) % 64))
	aN = aI & G
	aO = aN * aM
	aP = aN * aK
	aQ = int64(uint64(aP)>>(uint(p)%64)) + aL&G + aO&G
	aR = int64(uint64(aL)>>(uint(p)%64)) + aJ*aM + int64(uint64(aO)>>(uint(p)%64)) + int64(uint64(aQ)>>(uint(p)%64))
	if k == 0 {
		aS = aR
		goto t
	}
	aS = aR<<(uint(base.I64_extend_i32_u(k))%64) | int64(uint64(aQ<<32|aP&4294967295)>>(uint(base.I64_extend_i32_u(0-k))%64))
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38300
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bl <= B {
		goto a
	}
	aT = aG + -1
	aU = *(*int64)(unsafe.Add(a, uint32(ae)))
	q = 32
	aV = int64(uint64(aU) >> (uint(q) % 64))
	H = 4294967295
	aW = aT & H
	aX = aV * aW
	aY = int64(uint64(aT) >> (uint(q) % 64))
	aZ = aU & H
	a0 = aZ * aY
	a1 = aZ * aW
	a2 = int64(uint64(a1)>>(uint(q)%64)) + aX&H + a0&H
	a3 = int64(uint64(aX)>>(uint(q)%64)) + aV*aY + int64(uint64(a0)>>(uint(q)%64)) + int64(uint64(a2)>>(uint(q)%64))
	if k == 0 {
		a4 = a3
		goto u
	}
	a4 = a3<<(uint(base.I64_extend_i32_u(k))%64) | int64(uint64(a2<<32|a1&4294967295)>>(uint(base.I64_extend_i32_u(0-k))%64))
u:
	t = T
v:
	U = t * 10
	bt = base.I64_div_u_s(e, U)
	bu = base.I64_div_u_s(a4, U)
	if uint64(bu) < uint64(bt) {
		t = U
		goto v
	}
	f = 1
w:
	V = f * 10
	bv = base.I64_div_u_s(e, V)
	bw = base.I64_div_u_s(aS, V)
	if uint64(bv) < uint64(bw) {
		f = V
		goto w
	}
	if uint64(f) < uint64(t) {
		goto x
	}
	if uint64(t) < uint64(f) {
		goto y
	}
	bx = base.I64_div_s(f, int64(2))
	a5 = bx + e
	by = base.I64_rem_u_s(a5, f)
	i = a5 - by
f:
	if uint64(i) < 1000000000000000000 {
		goto z
	}
	af = A
	W = i
A:
	a6 = base.I64_div_u_s(W, int64(10))
	ag = af + 1
	if 10000000000000000000 <= uint64(W) {
		af = ag
		W = a6
		goto A
	}
	Q = ag
	X = a6
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = X
	ah = Q + -330
	goto j
l:
	g = I
	l = D | 4503599627370496
	goto m
n:
	K = J + -1
	L = 0
B:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38285
	Y = K + L
	r = base.I32_div_s(Y, int32(2))
	if Y < -1 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bb <= r {
		goto a
	}
	u = int32(*(*int16)(unsafe.Add(a, uint32((d+13)&-2+r<<1))))
	if g == u {
		w = r
		goto e
	}
	bc = base.B2i32(g < u)
	if g < u {
		goto C
	}
	v = r + 1
D:
	if g < u {
		goto E
	}
	N = K
F:
	if v <= N {
		K = N
		L = v
		goto B
	}
	w = v ^ -1
	goto e
C:
	v = L
	goto D
E:
	N = r + -1
	goto F
x:
	bA = base.I64_rem_u_s(e, t)
	i = e - bA
	goto f
y:
	bz = base.I64_rem_u_s(e, f)
	i = f + e - bz
	goto f
z:
	if 99999999999999999 < uint64(i) {
		Q = A
		X = i
		goto g
	}
	Q = A + -1
	X = i * 10
	goto g
b:
	return
}
func Fn23390(m *base.Module) {
	a := m.M
	var s, t, b, u, e, v, w, r, x, y, z, f, A, B, C, D int32
	var E, F, g, G, H, I, J, K, L, h, N, O, P, Q, R, S int32
	var i, T, U, V, W, X, Y, j, Z, aa, ab, ac, ad, ae, k, af int32
	var ag, ah, ai, aj, ak, l, al, am, an, ao, ap, aq, n, ar, as, at int32
	var au, av, aw, o, ax, ay, az, aA, aB, aC, p, aD, aE, aF, aG, aH int32
	var aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, q, aR, aS, aT, aU, aV int32
	var aW, c, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38326
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	e = Fn22911(m, 83638880)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38327
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = *(*int32)(unsafe.Add(a, _consts[272]))
	r = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = base.I32_div_s(e-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, _consts[273])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38328
	f = Fn22911(m, 83638880)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38329
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	B = *(*int32)(unsafe.Add(a, _consts[274]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = base.I32_div_s(f-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[275])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38330
	g = Fn22911(m, 83638880)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38331
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	H = *(*int32)(unsafe.Add(a, _consts[276]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = base.I32_div_s(g-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[277])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38332
	h = Fn22911(m, 83638880)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38333
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	O = *(*int32)(unsafe.Add(a, _consts[278]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	S = base.I32_div_s(h-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[279])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38334
	i = Fn22911(m, 83638880)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38335
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	U = *(*int32)(unsafe.Add(a, _consts[280]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = base.I32_div_s(i-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[281])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38336
	j = Fn22911(m, 83638880)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38337
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	aa = *(*int32)(unsafe.Add(a, _consts[282]))
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = base.I32_div_s(j-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, _consts[283])) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38338
	k = Fn22911(m, 83638880)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38339
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	ag = *(*int32)(unsafe.Add(a, _consts[284]))
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = base.I32_div_s(k-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ag
	*(*int32)(unsafe.Add(a, _consts[285])) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38340
	l = Fn22911(m, 83638880)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38341
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	am = *(*int32)(unsafe.Add(a, _consts[286]))
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = base.I32_div_s(l-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = am
	*(*int32)(unsafe.Add(a, _consts[287])) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38342
	n = Fn22911(m, 83638880)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38343
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	as = *(*int32)(unsafe.Add(a, _consts[288]))
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = base.I32_div_s(n-av, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = as
	*(*int32)(unsafe.Add(a, _consts[289])) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38344
	o = Fn22911(m, 83638880)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38345
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ay = *(*int32)(unsafe.Add(a, _consts[290]))
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = base.I32_div_s(o-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 9
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ay
	*(*int32)(unsafe.Add(a, _consts[291])) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38346
	p = Fn22911(m, 83638880)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38347
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aE = *(*int32)(unsafe.Add(a, _consts[292]))
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = base.I32_div_s(p-aH, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aG+aI))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aE
	*(*int32)(unsafe.Add(a, _consts[293])) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38348
	d = Fn22911(m, 83638880)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	aK = *(*int32)(unsafe.Add(a, _consts[294]))
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = base.I32_div_s(d-aN, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aM+aO))) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 11
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	*(*int32)(unsafe.Add(a, _consts[295])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38350
	aP = Fn25510(m, 83638880)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = Fn22907(m, aP, 12)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		aS = 0
		aT = *(*int32)(unsafe.Add(a, _consts[273]))
		aU = *(*int32)(unsafe.Add(a, _consts[3]))
		aV = *(*int32)(unsafe.Add(a, _consts[4]))
		aW = base.I32_div_s(q-aV, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(aU+aW))) = uint8(aS)
		c = (q + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(c))) = aT
		aX = *(*int32)(unsafe.Add(a, _consts[275]))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
		aY = *(*int32)(unsafe.Add(a, _consts[277]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
		aZ = *(*int32)(unsafe.Add(a, _consts[279]))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
		a0 = *(*int32)(unsafe.Add(a, _consts[281]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = a0
		a1 = *(*int32)(unsafe.Add(a, _consts[283]))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = a1
		a2 = *(*int32)(unsafe.Add(a, _consts[285]))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
		a3 = *(*int32)(unsafe.Add(a, _consts[287]))
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = a3
		a4 = *(*int32)(unsafe.Add(a, _consts[289]))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = a4
		a5 = *(*int32)(unsafe.Add(a, _consts[291]))
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = a5
		a6 = *(*int32)(unsafe.Add(a, _consts[293]))
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = a6
		*(*int32)(unsafe.Add(a, _consts[296])) = q
		a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = a7
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn24093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, G, b, H, v, I, J, i, c, K, L, N, d, O, P, Q int32
	var R, j, S, T, U, e, V, W, X, k, Y, Z, aa, f, ab, ac int32
	var ad, l, ae, af, ag, n, o, w, ah, x, y, z, A, g, ai, aj int32
	var p, ak, al, q, am, r, an, B, ao, s, ap, t, aq, C, ar, h int32
	var as, at, au, av, aw, ax, D, ay, u, az, aA, aB, aC int32
	var E int64
	_, _, _, _, _, _ = P, T, Z, af, at, aw
	F = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161525130067973
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	v = *(*int32)(unsafe.Add(a, _consts[297]))
	if v&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[297])) = v | 1
	Fn23996(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37609
	if l0 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = J + -1
	if i < l1 {
		goto e
	}
	if i <= l2 {
		goto f
	}
e:
	if l1 == l2 {
		goto g
	}
	if l2 == 2147483647 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37610
	c = Fn22911(m, 82569200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37612
	N = *(*int32)(unsafe.Add(a, _consts[298]))
	d = Fn1572(m, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37613
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37614
	P = Fn1626(m, d, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37615
	R = *(*int32)(unsafe.Add(a, _consts[299]))
	j = Fn1572(m, d, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37617
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	T = Fn1626(m, j, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = c
	o = 37618
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	w = Fn1573(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37631
	x = *(*int32)(unsafe.Add(a, _consts[300]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	if l2 == 1 {
		goto i
	}
	y = 2108
j:
	if l1 == 1 {
		goto k
	}
	z = 2108
l:
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	g = Fn22911(m, 82569200)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37632
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1584(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37633
	p = Fn1572(m, g, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37635
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if p == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[301]))
	q = Fn1572(m, p, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37637
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	if q == 0 {
		goto b
	}
	r = Fn1572(m, q, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37639
	if r == B {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[302]))
	s = Fn1572(m, r, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37641
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if s == 0 {
		goto b
	}
	t = Fn1572(m, s, A)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37643
	if t == C {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[303]))
	h = Fn1572(m, t, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37645
	at = Fn1626(m, h, i)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37646
	av = *(*int32)(unsafe.Add(a, _consts[304]))
	aw = Fn1572(m, h, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 37647
	D = Fn1573(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37648
	u = Fn24163(m, x, D)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37650
	if u != 0 {
		goto m
	}
b:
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
	return
m:
	Fn22925(m, u)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	m.G0 = b + 48
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37625
	f = Fn22911(m, 82569200)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37626
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1584(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37627
	ad = *(*int32)(unsafe.Add(a, _consts[305]))
	l = Fn1572(m, f, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37629
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l == 0 {
		goto b
	}
	af = Fn1626(m, l, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = f
	o = 37630
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37619
	e = Fn22911(m, 82569200)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37621
	X = *(*int32)(unsafe.Add(a, _consts[306]))
	k = Fn1572(m, e, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 37623
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto b
	}
	Z = Fn1626(m, k, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = e
	o = 37624
	goto c
i:
	y = 8
	goto j
k:
	z = y
	goto l
}
func Fn24517(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, b, x, n, y, z, A, B, C, D, E, f, F, o, G int32
	var H, I, J, K, L, N, p, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, q, ab, g, ac, ad, h, ae, r, af, ag, ah, ai int32
	var aj, ak, i, d, al, am, an, s, ao, t, e, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, c, aF, aG, aH, u int32
	var aI, aJ, aK, aL, aM, j, aN, aO, aP, k, aQ, aR, aS int32
	var l, aT int64
	_, _, _, _, _ = L, P, V, au, aD
	v = 0
	l = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 99909529239559
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	n = Fn24490(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23263
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	z = *(*int32)(unsafe.Add(a, _consts[307]))
	A = Fn24494(m, l0, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23264
	C = *(*int32)(unsafe.Add(a, _consts[308]))
	D = Fn24494(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23265
	f = Fn22911(m, 82569200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23266
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	o = Fn24500(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn1721(m, f, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	I = *(*int32)(unsafe.Add(a, _consts[307]))
	J = Fn24496(m, l0, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23269
	L = Fn1586(m, f, 46)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23270
	p = Fn24500(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23271
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	P = Fn1723(m, f, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	R = *(*int32)(unsafe.Add(a, _consts[307]))
	S = Fn24496(m, l0, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23272
	U = *(*int32)(unsafe.Add(a, _consts[309]))
	V = Fn24499(m, l0, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23273
	X = *(*int32)(unsafe.Add(a, _consts[310]))
	Y = Fn24494(m, l0, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23274
	aa = *(*int32)(unsafe.Add(a, _consts[311]))
	q = Fn24496(m, l0, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23275
	g = Fn22911(m, 82646704)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn3419(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23277
	h = Fn24488(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23278
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	r = Fn24500(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	ag = *(*int32)(unsafe.Add(a, _consts[312]))
	ah = Fn24497(m, l0, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		i = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23280
	aj = Fn24500(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = aj
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23281
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	d = Fn22911(m, 83530120)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23282
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23283
	am = *(*int32)(unsafe.Add(a, uint32(h)+20))
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	ao = m.G0
	t = 16
	e = ao - t
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 144645908594688
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	Fn24325(m, d, an, am)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	as = base.I32_div_s(d-ar, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aq+as))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[0])) = at
	m.G0 = e + t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23285
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	if g == 0 {
		goto b
	}
	au = Fn3413(m, g, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23286
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aw = *(*int32)(unsafe.Add(a, _consts[313]))
	ax = Fn24496(m, l0, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto e
	}
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23287
	az = *(*int32)(unsafe.Add(a, _consts[314]))
	aA = Fn24494(m, l0, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto d
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23288
	aC = *(*int32)(unsafe.Add(a, _consts[314]))
	aD = Fn24498(m, l0, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23289
	c = Fn22911(m, 83636552)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23291
	aT = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aG = Fn1573(m, f)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = aT
		u = 0
		aI = *(*int32)(unsafe.Add(a, _consts[3]))
		aJ = *(*int32)(unsafe.Add(a, _consts[4]))
		aK = base.I32_div_s(c-aJ, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(aI+aK))) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
		aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aL
		m.G0 = b + 48
		return c
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 23296
	aP = *(*int32)(unsafe.Add(a, _consts[315]))
	k = Fn24492(m, l0, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23298
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	Fn22925(m, k)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 23293
	aM = *(*int32)(unsafe.Add(a, _consts[316]))
	j = Fn24492(m, l0, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23295
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	Fn22925(m, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if q == 0 {
		goto k
	}
	goto j
	goto e
}
func Fn25464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, j, b, n, c, k, w, i, aZ, a0, a1, a2, a3, a4, e, h int32
	var o, x, y, p, q, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, l, O, f, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, d, r, g, aa, ab, ac, ad, ae, af, ag, ah, ai, s, t, aj int32
	var ak, u, v, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	aY = m.G0
	j = aY - 256
	m.G0 = j
	b = l2
	n = 0
b:
	c = j + n
	k = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if (k|w)&65535 != 0 {
		h = w
		goto a
	}
	i = 0
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+48))))
	if aZ != 0 {
		h = i
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+64))))
	if a0 != 0 {
		h = i
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b+80))))
	if a1 != 0 {
		h = i
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b+96))))
	if a2 != 0 {
		h = i
		goto a
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+112))))
	if a3 != 0 {
		h = i
		goto a
	}
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	e = a4 << 2
	*(*int32)(unsafe.Add(a, uint32(c+224))) = e
	*(*int32)(unsafe.Add(a, uint32(c+192))) = e
	*(*int32)(unsafe.Add(a, uint32(c+160))) = e
	*(*int32)(unsafe.Add(a, uint32(c+128))) = e
	*(*int32)(unsafe.Add(a, uint32(c+96))) = e
	*(*int32)(unsafe.Add(a, uint32(c+64))) = e
	*(*int32)(unsafe.Add(a, uint32(c+32))) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = e
c:
	Z = n + 4
	if Z != 32 {
		b = b + 2
		n = Z
		goto b
	}
	d = l0
	r = 0
d:
	g = j + r
	aa = *(*int32)(unsafe.Add(a, uint32(g+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ac = (aa + ab) * 2217
	ad = ac + ab*3135
	ae = *(*int32)(unsafe.Add(a, uint32(g+16)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = 12
	ah = (ae + af) << (uint(ag) % 32)
	ai = ad + ah + 16842752
	s = *(*int32)(unsafe.Add(a, uint32(g+4)))
	t = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aj = s + t
	ak = aj * -1597
	u = *(*int32)(unsafe.Add(a, uint32(g+ag)))
	v = *(*int32)(unsafe.Add(a, uint32(g+28)))
	al = u + v
	am = (aj + al) * 4816
	an = am + (s+v)*-3685
	ao = ak + s*6149 + an
	ap = ai - ao
	aq = ap >> 17
	if 255 < uint32(aq) {
		goto e
	}
	ar = aq
f:
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(ar)
	as = ao + ai
	at = as >> 17
	if 255 < uint32(at) {
		goto g
	}
	au = at
h:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(au)
	av = ac + aa*-7567
	aw = (af - ae) << 12
	ax = av + aw + 16842752
	ay = al * -8034
	az = am + (u+t)*-10497
	aA = ay + u*12586 + az
	aB = ax - aA
	aC = aB >> 17
	if 255 < uint32(aC) {
		goto i
	}
	aD = aC
j:
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(aD)
	aE = aA + ax
	aF = aE >> 17
	if 255 < uint32(aF) {
		goto k
	}
	aG = aF
l:
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(aG)
	aH = aw - av + 16842752
	aI = ak + t*8410 + az
	aJ = aH - aI
	aK = aJ >> 17
	if 255 < uint32(aK) {
		goto m
	}
	aL = aK
n:
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(aL)
	aM = aI + aH
	aN = aM >> 17
	if 255 < uint32(aN) {
		goto o
	}
	aO = aN
p:
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(aO)
	aP = ah - ad + 16842752
	aQ = ay + v*1223 + an
	aR = aP - aQ
	aS = aR >> 17
	if 255 < uint32(aS) {
		goto q
	}
	aT = aS
r:
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(aT)
	aU = aQ + aP
	aV = aU >> 17
	if 255 < uint32(aV) {
		goto s
	}
	aW = aV
t:
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(aW)
	aX = r + 32
	if aX != 256 {
		d = d + l1
		r = aX
		goto d
	}
	m.G0 = j + 256
	return
a:
	o = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
	x = o + k
	y = x * -1597
	p = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
	q = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	z = p + q
	A = (z + x) * 4816
	B = A + (q+k)*-3685
	C = y + k*6149 + B
	D = 96
	E = int32(*(*int16)(unsafe.Add(a, uint32(b+D))))
	F = base.I32_extend16_s(h)
	G = (E + F) * 2217
	H = G + F*3135
	I = 64
	J = int32(*(*int16)(unsafe.Add(a, uint32(b+I))))
	K = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	L = 12
	N = (J + K) << (uint(L) % 32)
	l = 512
	O = H + N + l
	f = 10
	*(*int32)(unsafe.Add(a, uint32(c))) = (C + O) >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+224))) = (O - C) >> (uint(f) % 32)
	P = G + E*-7567
	Q = (K - J) << (uint(L) % 32)
	R = P + Q + l
	S = z * -8034
	T = A + (p+o)*-10497
	U = S + p*12586 + T
	*(*int32)(unsafe.Add(a, uint32(c+192))) = (R - U) >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+32))) = (U + R) >> (uint(f) % 32)
	V = Q - P + l
	W = y + o*8410 + T
	*(*int32)(unsafe.Add(a, uint32(c+160))) = (V - W) >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+I))) = (W + V) >> (uint(f) % 32)
	X = N - H + l
	Y = S + q*1223 + B
	*(*int32)(unsafe.Add(a, uint32(c+128))) = (X - Y) >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+D))) = (Y + X) >> (uint(f) % 32)
	goto c
e:
	ar = ap>>31 ^ -1
	goto f
g:
	au = as>>31 ^ -1
	goto h
i:
	aD = aB>>31 ^ -1
	goto j
k:
	aG = aE>>31 ^ -1
	goto l
m:
	aL = aJ>>31 ^ -1
	goto n
o:
	aO = aM>>31 ^ -1
	goto p
q:
	aT = aR>>31 ^ -1
	goto r
s:
	aW = aU>>31 ^ -1
	goto t
}
func Fn25669(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var ad, ae, e, f, af, E, ag, ah, ai, aj, ak, F, al, G, am, x int64
	var an, ao, H, ap, aT, aU, aq, I, ar, aV, aW, aX, aY, as, J, aZ int64
	var K, at, au, h, i, av, L, N, aw, O, P, a0, a1, a2, a3, q int64
	var g, Q, y, R, S, T, z, U, n, o, ax, ay, V, W, a4, a5 int64
	var X, Y, r, j, az, Z, aa, a6, a7, aA, aB, aC, aD, ab, aE, aF int64
	var c, d int64
	var a8, b, aG, aH, aI, aJ, aK, a9, s, aL, aM, aN, A, ba, t, aO int32
	var k, B, bb, u, aP, ac, l, aQ, v, aR, aS, p, C, D, w int32
	_ = a9
	ad = 0
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	ae = 9223372036854775807
	e = l4 & ae
	aG = base.B2i32(l1 == ad)
	f = l2 & ae
	af = -9223090561878065152
	if f == ad {
		goto j
	}
	aH = base.B2i32(uint64(f+af) < uint64(af))
k:
	if aH != 0 {
		goto l
	}
	E = -9223090561878065152
	ag = e + E
	if ag == E {
		goto m
	}
	aI = base.B2i32(uint64(ag) < uint64(E))
n:
	if aI == 0 {
		goto c
	}
l:
	ah = 9223090561878065152
	if f == ah {
		goto o
	}
	aJ = base.B2i32(uint64(f) < uint64(ah))
p:
	if aJ != 0 {
		goto q
	}
	c = l1
	d = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 96
	return
c:
	if e == f {
		goto r
	}
	s = base.B2i32(uint64(f) < uint64(e))
s:
	if s != 0 {
		goto t
	}
	F = l3
u:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	if s != 0 {
		goto v
	}
	al = l1
w:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	if s != 0 {
		goto x
	}
	G = l4
y:
	am = G & 281474976710655
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	if s != 0 {
		goto z
	}
	x = l2
A:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x & 281474976710655
	an = 48
	aL = 32767
	aM = base.I32_wrap_i64(int64(uint64(G)>>(uint(an)%64))) & aL
	aN = base.I32_wrap_i64(int64(uint64(x)>>(uint(an)%64))) & aL
	if aN != 0 {
		k = aN
		goto B
	}
	A = b + 64
	ba = m.G0
	t = ba - 16
	m.G0 = t
	ao = *(*int64)(unsafe.Add(a, uint32(A)))
	H = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if H != 0 {
		goto C
	}
	ap = base.I64_clz(ao) + 64
D:
	aO = base.I32_wrap_i64(ap) + -15
	Fn25681(m, t, ao, H, aO&127)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(A))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aU
	m.G0 = t + 16
	k = 1 - aO&255
B:
	if aM != 0 {
		as = am
		J = F
		ac = aM
		goto E
	}
	B = b + 80
	bb = m.G0
	u = bb - 16
	m.G0 = u
	aq = *(*int64)(unsafe.Add(a, uint32(B)))
	I = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if I != 0 {
		goto F
	}
	ar = base.I64_clz(aq) + 64
G:
	aP = base.I32_wrap_i64(ar) + -15
	Fn25681(m, u, aq, I, aP&127)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(B))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aW
	m.G0 = u + 16
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	as = aX
	J = aY
	ac = 1 - aP&255
E:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	K = 3
	at = *(*int64)(unsafe.Add(a, uint32(b)+64))
	au = 61
	h = as<<(uint(K)%64) | int64(uint64(J)>>(uint(au)%64)) | 2251799813685248
	i = J << (uint(K) % 64)
	if k == ac {
		q = h
		g = i
		goto d
	}
	l = k - ac
	if uint32(l) <= 127 {
		goto H
	}
	q = 0
	g = 1
d:
	Q = aZ<<(uint(K)%64) | int64(uint64(at)>>(uint(au)%64)) | 2251799813685248
	y = at << 3
	R = x & int64(-9223372036854775807-1)
	if -1 < l4^l2 {
		goto I
	}
	S = 0
	if base.B2i32(y^g|(Q^q) == S) == 0 {
		goto J
	}
	c = S
	d = S
	goto a
j:
	aH = aG
	goto k
m:
	aI = base.B2i32(l3 == 0)
	goto n
q:
	ai = 9223090561878065152
	if e == ai {
		goto K
	}
	aK = base.B2i32(uint64(e) < uint64(ai))
L:
	if aK != 0 {
		goto M
	}
	c = l3
	d = l4 | 140737488355328
	goto a
o:
	aJ = aG
	goto p
M:
	if l1|(f^9223090561878065152) != 0 {
		goto N
	}
	a9 = base.B2i32(l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0)
	if l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0 {
		goto O
	}
	aj = l2
P:
	if l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0 {
		goto Q
	}
	ak = l1
R:
	c = ak
	d = aj
	goto a
K:
	aK = base.B2i32(l3 == 0)
	goto L
N:
	if l3|(e^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|f != 0 {
		goto S
	}
	if base.B2i32(l3|e == 0) == 0 {
		c = l3
		d = l4
		goto a
	}
	c = l3 & l1
	d = l4 & l2
	goto a
O:
	aj = 9223231299366420480
	goto P
Q:
	ak = 0
	goto R
S:
	if base.B2i32(l3|e == 0) == 0 {
		goto c
	}
	c = l1
	d = l2
	goto a
r:
	s = base.B2i32(uint64(l1) < uint64(l3))
	goto s
t:
	F = l1
	goto u
v:
	al = l3
	goto w
x:
	G = l2
	goto y
z:
	x = l4
	goto A
C:
	ap = base.I64_clz(H)
	goto D
F:
	ar = base.I64_clz(I)
	goto G
H:
	aQ = b + 48
	v = (0 - l) & 127
	if v <= 63 {
		goto T
	}
	L = 0
	N = i << (uint(base.I64_extend_i32_u(v)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = L
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = N
	aR = b + 32
	if l <= 63 {
		goto U
	}
	O = int64(uint64(h) >> (uint(base.I64_extend_i32_u(l)) % 64))
	P = 0
f:
	*(*int64)(unsafe.Add(a, uint32(aR))) = O
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = P
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	q = a3
	g = a0 | base.I64_extend_i32_u(base.B2i32(a1|a2 != 0))
	goto d
T:
	if v == 0 {
		L = i
		N = h
		goto e
	}
	av = base.I64_extend_i32_u(v)
	L = i << (uint(av) % 64)
	N = int64(uint64(i)>>(uint(base.I64_extend_i32_u(0-v))%64)) | h<<(uint(av)%64)
	goto e
U:
	if l == 0 {
		O = i
		P = h
		goto f
	}
	aw = base.I64_extend_i32_u(l)
	O = h<<(uint(base.I64_extend_i32_u(0-l))%64) | int64(uint64(i)>>(uint(aw)%64))
	P = int64(uint64(h) >> (uint(aw) % 64))
	goto f
g:
	if 0 < D {
		goto V
	}
	w = 4 - D
	if w <= 63 {
		goto W
	}
	Z = int64(uint64(j) >> (uint(base.I64_extend_i32_u(w)) % 64))
	aa = 0
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)))
	c = a7
	d = a6 | R
	goto a
b:
	if C <= 32766 {
		r = X
		j = Y
		D = C
		goto g
	}
	c = 0
	d = R | 9223090561878065152
	goto a
J:
	n = y - g
	o = Q - q - base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(g)))
	if 2251799813685247 < uint64(o) {
		X = n
		Y = o
		C = k
		goto b
	}
	aS = b + 16
	if o != 0 {
		goto X
	}
	ax = base.I64_clz(n) + 64
Y:
	p = base.I32_wrap_i64(ax) + -12
	if p <= 63 {
		goto Z
	}
	V = 0
	W = n << (uint(base.I64_extend_i32_u(p)) % 64)
i:
	*(*int64)(unsafe.Add(a, uint32(aS))) = V
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = W
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	r = a5
	j = a4
	D = k - p
	goto g
I:
	T = g + y
	z = q + Q + base.I64_extend_i32_u(base.B2i32(uint64(T) < uint64(g)))
	if z&4503599627370496 == 0 {
		X = T
		Y = z
		C = k
		goto b
	}
	U = 1
	X = int64(uint64(T)>>(uint(U)%64)) | z<<63 | g&U
	Y = int64(uint64(z) >> (uint(U) % 64))
	C = k + 1
	goto b
X:
	ax = base.I64_clz(o)
	goto Y
Z:
	if p == 0 {
		V = n
		W = o
		goto i
	}
	ay = base.I64_extend_i32_u(p)
	V = n << (uint(ay) % 64)
	W = int64(uint64(n)>>(uint(base.I64_extend_i32_u(0-p))%64)) | o<<(uint(ay)%64)
	goto i
V:
	aA = 3
	aB = int64(uint64(r)>>(uint(aA)%64)) | j<<61
	aC = r & 7
	aD = 4
	ab = aB + base.I64_extend_i32_u(base.B2i32(uint64(aD) < uint64(aC)))
	aE = base.I64_extend_i32_u(base.B2i32(aC == aD)) & ab & 1
	aF = aE + ab
	c = aF
	d = base.I64_extend_i32_u(D)<<48 | int64(uint64(j)>>(uint(aA)%64))&281474976710655 | R + base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(aB))) + base.I64_extend_i32_u(base.B2i32(uint64(aF) < uint64(aE)))
	goto a
W:
	if w == 0 {
		Z = r
		aa = j
		goto h
	}
	az = base.I64_extend_i32_u(w)
	Z = j<<(uint(base.I64_extend_i32_u(0-w))%64) | int64(uint64(r)>>(uint(az)%64))
	aa = int64(uint64(j) >> (uint(az) % 64))
	goto h
}
