package p79

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p78"
	"math"
	"unsafe"
)

func Fn972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, am, b, an, s, ao, ap, aq, e, ar, O, as, t, c, u, at int32
	var au, d, av, v, aw, w, P, g, h, ax, ay, az, aA, Q, aB, R int32
	var aC, x, aD, i, aE, aF, aG, aH, S, aI, T, y, j, aJ, aK, aL int32
	var aM, aN, aO, k, z, aP, f, U, l, aQ, aR, aS, aT, V, aU, W int32
	var aV, A, aW, n, aX, aY, aZ, a0, X, a1, Y, B, C, a2, o, a3 int32
	var a4, a5, a6, Z, a7, aa, D, p, a8, a9, ba, bb, bc, bd, E, be int32
	var F, bf, G, bg, q, bh, bi, bj, bk, ab, bl, H, bm, ac, bn, bo int32
	var ad, bp, bq, ae, I, br, bs, bt, bu, bv, af, bw, r, J, bx, by int32
	var bz, ag, ah, bA, bB, K, bC, ai, L, bD, bE, bF, bG, aj, bH, bI int32
	var bJ, bK int32
	var N, ak int64
	_, _, _, _ = al, by, bA, bH
	al = 0
	am = m.G0
	b = am - 48
	m.G0 = b
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 511947216781318
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	s = Fn22911(m, 83713752)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119198
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn24747(m, s, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119199
	e = Fn672(m, l0, l1, s, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119200
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	O = Fn626(m, l0, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	t = b + 24
	c = O
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119201
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	u = Fn627(m, l0, e, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119202
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	Fn953(m, l1, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119203
	d = Fn24810(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	v = Fn24864(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119206
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if v == 0 {
		goto b
	}
	w = 1
	P = v
	g = 0
i:
	h = Fn24721(m, P, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119208
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+16))
	if aA&-2 == 5442 {
		R = h
		goto j
	}
	Q = Fn25607(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	R = Q
j:
	aC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aC <= g {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119209
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	x = Fn24864(m, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	if x == 0 {
		goto b
	}
	i = Fn24721(m, x, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119213
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = *(*int32)(unsafe.Add(a, uint32(aF+aG<<3)+16))
	if aH&-2 == 5442 {
		T = i
		goto l
	}
	S = Fn25607(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	T = S
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119215
	y = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y == 0 {
		goto b
	}
	j = Fn24729(m, y, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j != 0 {
		goto m
	}
	k = 0
e:
	if k != c {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119217
	z = Fn24864(m, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119219
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if z == 0 {
		goto b
	}
	f = w
	U = z
o:
	l = Fn24721(m, U, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119221
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = *(*int32)(unsafe.Add(a, uint32(aR+aS<<3)+16))
	if aT&-2 == 5442 {
		W = l
		goto p
	}
	V = Fn25607(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	W = V
p:
	aV = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aV <= f {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119222
	A = Fn24864(m, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119224
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if A == 0 {
		goto b
	}
	n = Fn24721(m, A, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119226
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+aZ<<3)+16))
	if a0&-2 == 5442 {
		Y = n
		goto r
	}
	X = Fn25607(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Y = X
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119227
	B = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = Fn24864(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119229
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	if C == 0 {
		goto b
	}
	o = Fn24721(m, C, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119231
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	if o == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4+a5<<3)+16))
	if a6&-2 == 5442 {
		aa = o
		goto s
	}
	Z = Fn25607(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	aa = Z
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119233
	D = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if D == 0 {
		goto b
	}
	p = Fn24729(m, D, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119235
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if B == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119236
	if p != 0 {
		goto t
	}
	E = 0
f:
	Fn24730(m, B, f+-1, E)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119217
	F = Fn24864(m, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119219
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	if F != 0 {
		f = f + 1
		U = F
		goto o
	}
b:
	Fn22909(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = bJ
	m.G0 = b + 48
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119257
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119258
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	bH = Fn24992(m, l0, aj, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(t))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119242
	L = Fn22911(m, 82587408)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119243
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	bE = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn1605(m, L, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119244
	Fn22925(m, L)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto u
m:
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = *(*int32)(unsafe.Add(a, uint32(aK+aL<<3)+16))
	if uint32(aM+-5333) < 2 {
		k = j
		goto e
	}
	aN = Fn25607(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = aN
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	K = Fn24864(m, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119206
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	ai = 1
	if K != 0 {
		w = w + ai
		P = K
		g = g + ai
		goto i
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119237
	G = Fn24864(m, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119239
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	if G == 0 {
		goto b
	}
	q = Fn24721(m, G, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119241
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if q == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = *(*int32)(unsafe.Add(a, uint32(bi+bj<<3)+16))
	if bk&-2 == 5442 {
		H = q
		goto v
	}
	ab = Fn25607(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	H = ab
v:
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bm + -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119245
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	ac = Fn24891(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119246
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	Fn24974(m, ac)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119247
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ad = Fn24916(m, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	Fn24974(m, ad)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119249
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119250
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	if I == ae {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119251
	br = *(*int32)(unsafe.Add(a, uint32(I)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bs = Fn552(m, l0, l1, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119252
	bu = Fn543(m, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if l1 != bu {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119253
	af = Fn531(m, l0, l1, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if af == 0 {
		goto g
	}
	r = af
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119254
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	J = Fn532(m, l0, l1, r, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119255
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	by = Fn564(m, l0, l1, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if J != 0 {
		r = J
		goto x
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 119256
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	bA = Fn489(m, l0, l1, c, ah, ag, ag)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
w:
	if u != 0 {
		c = u
		goto h
	}
	goto d
t:
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = *(*int32)(unsafe.Add(a, uint32(a9+ba<<3)+16))
	if uint32(bb+-5333) < 2 {
		E = p
		goto f
	}
	bc = Fn25607(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	E = bc
	goto f
}
func Fn2029(m *base.Module, l0 int32) float32 {
	a := m.M
	var aG, aH, b, aI, aJ, u, ac, aK, ad, f, aL, aM, G, d, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, c, ae, af, aX, aY, aZ, H, ag int32
	var e, k, a0, ah, v, a1, a2, ai, g, aj, w, l, x, ak, al, a3 int32
	var a4, am, I, an, ao, ap, a5, a6, a7, aq, a8, a9, ba, J, bb, bc int32
	var bd, K, be, bf, bg, ar, L, bh, bi, bj, N, bk, bl, bm, bn, as int32
	var h, at, n, o, bo, bp, y, au, bq, z, p, i, A, B, av, br int32
	var O, q, r, aw, bs, P, Q, R, S, T, bt, bu, bv, j, U, V int32
	var bw, bx, C, ax, by, bz, bA, ay, D, E, bB, bC, F, az, aA, W int32
	var aB, bD, aC, X, aD, s, t, bE, Y, bF, bG, bH, Z, bI, bJ, bK int32
	var aa, bL, bM, bN, bO, aE int32
	var aF, bP, ab float32
	_ = bC
	aG = 0
	aH = m.G0
	b = aH - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18007
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	if l0 == aG {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18008
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 270582939649
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if u == aJ {
		goto e
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	aK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aK == ac {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18009
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	ad = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f = ac
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18010
	aL = Fn1702(m, l0, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if uint32(aL) < 33 {
		goto r
	}
	G = ad
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18011
	d = G + -1
	aN = Fn1702(m, l0, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if uint32(aN) < 33 {
		G = d
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18012
	aP = Fn1702(m, l0, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 102 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18013
	aR = Fn1702(m, l0, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 70 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18014
	aT = Fn1702(m, l0, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 100 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18015
	aV = Fn1702(m, l0, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 68 {
		goto b
	}
	c = G + 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18016
	ae = 1
	af = Fn1702(m, l0, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if af == 45 {
		H = ae
		ag = ae
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18017
	aY = Fn1702(m, l0, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = base.B2i32(aY == 43)
	ag = 0
u:
	e = H + f
	if e-c == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18018
	k = Fn1702(m, l0, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ah = base.B2i32(k == 46)
	if k == 46 {
		as = e
		goto f
	}
	if 9 < uint32(k+-48) {
		goto w
	}
	if c <= e {
		g = e
		goto g
	}
	v = e
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18019
	a1 = Fn1702(m, l0, v)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 48 {
		g = v
		goto g
	}
	ai = v + 1
	if c != ai {
		v = ai
		goto x
	}
	s = -1
	t = 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18046
	bP = Fn22982(m, t, s, ag)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ab = bP
h:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = bO
	m.G0 = b + 48
	return ab
y:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18034
	aa = Fn22911(m, 82585872)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18035
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	Fn1985(m, aa)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18036
	Fn22925(m, aa)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18043
	Z = Fn22911(m, 82585872)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18044
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn1985(m, Z)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18045
	Fn22925(m, Z)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18040
	Y = Fn22911(m, 82585872)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18041
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	Fn1985(m, Y)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18042
	Fn22925(m, Y)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if c <= h {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18027
	bo = Fn1702(m, l0, h)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 46 {
		goto k
	}
	y = h + 1
	if c <= y {
		P = y
		Q = n
		R = o
		S = ah
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18028
	au = Fn1702(m, l0, y)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if uint32(au+-58) < 4294967286 {
		P = y
		Q = n
		R = o
		S = ah
		goto l
	}
	z = au
	p = h + 2
	i = at
	A = n
	B = o
A:
	av = 48
	if base.B2i32(av < z)-base.B2i32(z < av)|B != 0 {
		goto B
	}
	O = i
	q = A + -1
	r = 0
m:
	if c == p {
		s = q
		t = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18028
	aw = Fn1702(m, l0, p)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if 4294967286 <= uint32(aw+-58) {
		z = aw
		p = p + 1
		i = O
		A = q
		B = r
		goto A
	}
	aE = 0
	P = p + aE
	Q = q
	R = r
	S = aE
l:
	if S == 0 {
		j = P
		U = Q
		V = R
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18030
	T = Fn22911(m, 82585872)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18031
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	Fn2030(m, T)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18032
	Fn22925(m, T)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = as
	at = 100000000
	n = -1
	o = 0
	goto j
e:
	Fn22909(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18053
	N = Fn22911(m, 82585872)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18054
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	Fn1610(m, N)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18055
	Fn22925(m, N)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18050
	L = Fn22911(m, 82585872)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18051
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	Fn1610(m, L)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18052
	Fn22925(m, L)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ar = f + 1
	if ad != ar {
		f = ar
		goto q
	}
	goto C
a:
	return float32(0)
b:
	c = d
	goto t
v:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18047
	K = Fn22911(m, 82585872)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18048
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	Fn1610(m, K)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18049
	Fn22925(m, K)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	h = ak
	at = l
	n = w + -1
	o = x
	goto j
w:
	ao = H + f
	if ao+7 != d {
		goto o
	}
	if k != 73 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18022
	ap = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = Fn1984(m, l0, ap, e, a5, ap, 8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto d
	}
	if af == 45 {
		goto E
	}
	aF = math.Float32frombits(uint32(0x7f800000))
F:
	ab = aF
	goto h
g:
	if c <= g {
		as = g
		goto f
	}
	aj = 0
	w = aj
	l = 100000000
	x = aj
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18020
	ak = g + w
	al = Fn1702(m, l0, ak)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if uint32(al+-58) < 4294967286 {
		goto D
	}
	if l != 0 {
		goto H
	}
	am = 0
	I = x
I:
	an = w + 1
	if c-g != an {
		w = an
		l = am
		x = I
		goto G
	}
	s = c + (g ^ -1)
	t = I
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18021
	a4 = base.I32_div_u_s(l, int32(10))
	am = a4
	I = (al+-48)*l + x
	goto I
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18024
	J = Fn22911(m, 82585872)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18025
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	Fn1610(m, J)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18026
	Fn22925(m, J)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if ao+2 != d {
		goto d
	}
	if k != 78 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18023
	aq = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = Fn1984(m, l0, aq, e, a8, aq, 3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		ab = math.Float32frombits(uint32(0x7fc00000))
		goto h
	}
	goto d
E:
	aF = math.Float32frombits(uint32(0xff800000))
	goto F
n:
	if c <= j {
		s = U
		t = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18033
	bw = Fn1702(m, l0, j)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw&65503 != 69 {
		goto y
	}
	C = j + 1
	if C == c {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18037
	ax = Fn1702(m, l0, C)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if ax != 45 {
		goto J
	}
	D = j + 2
K:
	if c <= D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18039
	E = Fn1702(m, l0, D)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = base.B2i32(uint32(E+-58) < 4294967286)
	if uint32(E+-58) < 4294967286 {
		aC = 0
		goto L
	}
	F = D + 1
	az = E
	aA = 0
M:
	W = aA*10 + az + -48
	if c == F {
		X = W
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18039
	aB = Fn1702(m, l0, F)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if 4294967286 <= uint32(aB+-58) {
		F = F + 1
		az = aB
		aA = W
		goto M
	}
	aC = W
L:
	if uint32(E+-58) < 4294967286 {
		goto i
	}
	X = aC
N:
	if ax == 45 {
		goto O
	}
	aD = X
P:
	s = aD + U
	t = V
	goto c
k:
	j = h
	U = n
	V = o
	goto n
B:
	if i < 1 {
		O = i
		q = A
		r = B
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18029
	br = base.I32_div_u_s(i, int32(10))
	O = br
	q = A
	r = (z+-48)*i + B
	goto m
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18038
	bz = Fn1702(m, l0, C)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 43 {
		goto Q
	}
	ay = C
R:
	D = ay
	goto K
Q:
	ay = j + 2
	goto R
O:
	aD = 0 - X
	goto P
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, Q, b, o, p, q, r, A, k, s, B, C, D, E, F, R int32
	var S, t, T, U, V, G, e, h, c, l, f, g, d, W, X, Y int32
	var u, Z, H, aa, v, ab, I, ac, w, ad, ae, af, J, ag, ah, K int32
	var x, ai, aj, ak, al, i, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, n, aC, aD, aE, aF, aG, L, N, y, O int32
	var aH, z, aI, aJ, aK, aL, aM, aN, aO, P, aP, aQ, aR, aS, aT int32
	var aU int64
	_, _ = R, aE
	j = 0
	Q = m.G0
	b = Q - 224
	m.G0 = b
	o = b + 184
	p = b + 196
	q = b + 192
	r = b + 188
	A = -1
	k = j
	s = j
	B = j
	C = j
	D = j
	E = j
	F = j
g:
	if A == 1 {
		e = k
		h = s
		c = B
		l = C
		f = D
		g = E
		d = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 28
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = s
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
	t = Fn2475(m, l1, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 29
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
	if l4 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	aS = base.I32_div_s(l0-aR, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aQ+aS))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	aT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = aT
	m.G0 = b + 224
	return
e:
	goto i
a:
	aG = int32(m.ExcTag)
	aU = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aG == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return
d:
	if l != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = 30
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+104))
	u = m.T0[Y].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 32
	if u != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22909(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 4
	G = b + 4
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(G))) = b
		e = b + 176
		h = t
		c = o
		l = 0
		f = p
		g = q
		d = r
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	i = Fn2533(m, w, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 40
	if i != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22909(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
l:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(af)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if l == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn95(m, J, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	v = Fn2525(m, u, H)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = 34
	if v != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22909(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	w = Fn2526(m, v, I)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 36
	if w != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22909(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	ah = 0
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	x = Fn22911(m, 82582192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 38
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn2042(m, x, aj, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 39
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22925(m, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = 41
	aq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aq == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ar != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = 42
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(at+au<<3)+112))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if as != aw {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 43
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	ay = Fn2495(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = ay
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 45
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	n = Fn22907(m, 82491784, aA-aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 46
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	aE = Fn2492(m, i, n, 0, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = n
	goto e
j:
	L = int32(aU)
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	y = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if O == 0 {
		goto f
	}
	if b == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if aH == b {
		goto r
	}
	z = 0
s:
	if z != 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(b)+220))
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+216))
		aK = *(*int32)(unsafe.Add(a, uint32(b)+212))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+208))
		aM = *(*int32)(unsafe.Add(a, uint32(b)+204))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+200))
		A = z
		k = aN
		s = aM
		B = aL
		C = N
		D = aK
		E = aJ
		F = aI
		goto g
	}
	Fn95(m, y, N)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	z = O
	goto s
}
func Fn2888(m *base.Module) {
	a := m.M
	var ap, aq, b, ar, g, as, at, e, au, av, h, i, aw, f, ax, j int32
	var k, ay, aa, az, l, n, aA, aB, o, p, aC, aD, q, r, aE, aF int32
	var s, t, aG, aH, u, v, aI, aJ, w, x, aK, y, aL, aM, c, aN int32
	var aO, z, A, ab, aP, d, aQ, B, C, ac, aR, ad, aS, D, E, ae int32
	var aT, aU, F, G, af, aV, aW, H, I, ag, aX, aY, J, K, ah, aZ int32
	var a0, L, N, ai, a1, a2, O, P, aj, a3, a4, Q, R, ak, a5, a6 int32
	var S, T, al, a7, a8, U, V, am, a9, ba, W, X, an, bb, bc, Y int32
	var Z, ao, bd, be, bf, bg int32
	ap = 0
	aq = m.G0
	b = aq - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90683
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	g = Fn2935(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90684
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90685
	e = Fn22907(m, 82492552, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90686
	av = 0
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == av {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90687
	if i < 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aw <= i {
		goto a
	}
	f = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(f+i<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90688
	ax = 0
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == ax {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90689
	if k < 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ay <= k {
		goto a
	}
	aa = 2
	*(*int32)(unsafe.Add(a, uint32(f+k<<(uint(aa)%32)))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90690
	az = 0
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == az {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90691
	if n < 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aA <= n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+n<<2))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90692
	aB = 0
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == aB {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90693
	if p < 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aC <= p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+p<<2))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90694
	aD = 0
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == aD {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90695
	if r < 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aE <= r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+r<<2))) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90696
	aF = 0
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == aF {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90697
	if t < 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aG <= t {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+t<<2))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90698
	aH = 0
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == aH {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90699
	if v < 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aI <= v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+v<<2))) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90700
	aJ = 0
	w = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if w == aJ {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90701
	if x < 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aK <= x {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+x<<2))) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn2936(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90703
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	if y == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90704
	c = Fn22907(m, 82492552, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90705
	aO = 0
	z = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if z == aO {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90706
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	if A < ab {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP <= A {
		goto a
	}
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d+A<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90707
	aQ = 0
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	if B == aQ {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90708
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	if C < ac {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR <= C {
		goto a
	}
	ad = 2
	*(*int32)(unsafe.Add(a, uint32(d+C<<(uint(ad)%32)))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90709
	aS = 0
	D = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if D == aS {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90710
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	if E < ae {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT <= E {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+E<<2))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90711
	aU = 0
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	if F == aU {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90712
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	if G < af {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV <= G {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+G<<2))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90713
	aW = 0
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	if H == aW {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90714
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	if I < ag {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aX <= I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+I<<2))) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90715
	aY = 0
	J = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	if J == aY {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90716
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	if K < ah {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ <= K {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+K<<2))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90717
	a0 = 0
	L = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	if L == a0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90718
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	if N < ai {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 <= N {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+N<<2))) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90719
	a2 = 0
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	if O == a2 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90720
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	if P < aj {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 <= P {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+P<<2))) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90721
	a4 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q == a4 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90722
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	if R < ak {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 <= R {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+R<<2))) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90723
	a6 = 0
	S = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	if S == a6 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90724
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	if T < al {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a7 <= T {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+T<<2))) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90725
	a8 = 0
	U = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	if U == a8 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90726
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if V < am {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 <= V {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+V<<2))) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90727
	ba = 0
	W = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	if W == ba {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90728
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	if X < an {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bb <= X {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+X<<2))) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90729
	bc = 0
	Y = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	if Y == bc {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90730
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	if Z < ao {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd <= Z {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+Z<<2))) = 13
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = be
	m.G0 = b + 32
	return
c:
	return
a:
	Fn22930(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, as, b, at, E, au, av, F, o, aw, h, ax, G, ay, az, aA int32
	var aB, aC, i, H, I, aD, aE, aF, aG, J, K, p, c, aH, L, aI int32
	var aJ, N, e, aK, j, aL, aM, aN, O, q, aO, aP, aQ, aR, r, aS int32
	var aT, aU, aV, aW, P, aX, aY, aZ, Q, a0, a1, R, d, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, S, s, ba, bb, bc, bd, t, be, bf, T, f int32
	var k, l, U, bg, bh, V, W, X, u, bi, bj, Y, Z, aa, ab, v int32
	var bk, w, bl, x, bm, y, z, ac, bn, bo, bp, bq, br, ad, bs, bt int32
	var ae, bu, af, n, ag, ah, ai, A, aj, ak, B, al, g, C, am, an int64
	var D, ao, ap, aq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ar, aL, aQ, aT, aV, aY, a3, a5, a7, bc, be, bg, bi, bo, bq
	ar = 0
	ae = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 229639016415236
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	E = *(*int32)(unsafe.Add(a, _consts[35]))
	if E&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = E | 1
	Fn2850(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53468
	av = 0
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if l1 == av {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53469
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	o = Fn3175(m, l1, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53471
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ax = 0
	G = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	if h == ax {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+136))
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, h, G)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto h
	}
	af = 0
i:
	J = 0
	if o == J {
		ad = J
		goto j
	}
	n = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53475
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == K {
		goto b
	}
	c = Fn2878(m, p, af)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if -62167219201 < n {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53476
	ag = -62167219200
	ah = ag - n
	ai = 315569520000
	A = base.I64_div_u_s(ah, ai)
	aj = ah - A*ai
	L = *(*int32)(unsafe.Add(a, _consts[38]))
	if L&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = L | 1
	Fn3022(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53477
	aJ = 0
	N = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	e = Fn2939(m, ag-aj, aJ, N)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53478
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53479
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aL = Fn1572(m, l2, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53480
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53481
	aN = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 227586022047745
	if q == aN {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	if aO != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53482
	aP = *(*int32)(unsafe.Add(a, _consts[40]))
	aQ = Fn1723(m, l2, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
m:
	if 18446743695972812416 < uint64(n) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53483
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if r == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aS == -10000 {
		goto n
	}
	ak = 0
	B = ak - A
	if aj == ak {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53485
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	al = B >> 63
	aT = Fn2221(m, l2, j+1, B^al-al)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == -2 {
		goto p
	}
	if 0 < t {
		goto q
	}
	if t != -1 {
		goto d
	}
	if c < 1 {
		goto d
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53501
	be = Fn1586(m, l2, 46)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(T == -1)&base.B2i32(0 < c) != 0 {
		goto r
	}
	if T < 1 {
		goto d
	}
r:
	f = 100000000
	k = c
	l = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53502
	U = base.I32_div_s(k, f)
	bg = Fn1586(m, l2, (U+48)&65535)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = l + 1
	W = base.I32_div_s(f, int32(10))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = k - U*f
	if base.B2i32(X == -1)&base.B2i32(0 < u) != 0 {
		f = W
		k = u
		l = V
		goto e
	}
	if l < X {
		f = W
		k = u
		l = V
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53516
	bq = Fn1586(m, l2, 90)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ad = 1
j:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = bs
	m.G0 = b + 64
	return ad
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53473
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if i == H {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD+aE<<3)+132))
	bu = m.T0[aF].(func(*base.Module, int32, int32) int64)(m, i, I)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	af = bu
	goto i
k:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53489
	g = n + -253402300800
	C = 315569520000
	am = base.I64_div_s(g, C)
	an = am - base.I64_extend_i32_u(base.B2i32(C^g < 0)&base.B2i32(am*C != g))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53490
	D = 315569520000
	ao = 0
	ap = base.I64_rem_s(g, D)
	if ap != ao {
		goto s
	}
	aq = ao
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53491
	Q = *(*int32)(unsafe.Add(a, _consts[38]))
	if Q&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = Q | 1
	Fn3022(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53492
	a1 = 0
	R = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	d = Fn2939(m, (D^g)>>63&aq+ap+-62167219200, a1, R)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if 9223372036854775806 < uint64(an) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53493
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53494
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	a3 = Fn1586(m, l2, 43)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53495
	a5 = Fn1751(m, l2, an+1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53497
	a7 = Fn1572(m, l2, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53499
	if d == 0 {
		goto b
	}
	a9 = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 227586022047745
	if s == a9 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(s)+10)))
	if ba != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53500
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bb = *(*int32)(unsafe.Add(a, _consts[40]))
	bc = Fn1723(m, l2, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53487
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	P = Fn2085(m, A^-1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53488
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	aY = Fn1853(m, l2, j, j+2, P)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53486
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aV = Fn2221(m, l2, j, B)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
s:
	aq = D
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53496
	if l2 == 0 {
		goto b
	}
	goto w
p:
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53503
	bi = Fn1586(m, l2, 46)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Y = 1000000
	Z = base.I32_div_s(c, Y)
	if c-Z*Y == 0 {
		goto x
	}
	aa = 1000
	ab = base.I32_div_s(c, aa)
	if c-ab*aa != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53504
	v = Fn1868(m, ab+1000000)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == 0 {
		goto b
	}
	y = v
	z = 53507
f:
	ac = Fn1703(m, y, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	bo = Fn1723(m, l2, ac)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53512
	x = Fn1868(m, Z+1000)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53514
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if x == 0 {
		goto b
	}
	y = x
	z = 53515
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53508
	w = Fn1868(m, c+1000000000)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if w == 0 {
		goto b
	}
	y = w
	z = 53511
	goto f
}
func Fn5557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, n, b, o, p, q, f, r, g, c, s, t, u, j, d, v int32
	var w, x, y, k, z, l, h, A, B, C, D, E, F, G, e, H int32
	var I int32
	i = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96678
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96679
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = Fn5540(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96680
	f = Fn5558(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96682
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96683
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96684
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(t < u) == 0 {
		goto e
	}
	j = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96685
	d = Fn3478(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96688
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-6633) < 2 {
		l = d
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
	l = k
g:
	h = Fn9511(m, l, j, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96684
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < C {
		j = h
		goto f
	}
	if h != 0 {
		e = h
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96689
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	D = Fn5559(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return e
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96690
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	F = Fn5557(m, l0, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
	goto c
}
func Fn5559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, i, s, t, u, v, f, w, x, y, z, c, A int32
	var j, B, C, D, E, F, G, H, I, g, J, K, L, N, k, O int32
	var h, P, Q, l, d, R, n, S, T, U, V, o, W, X, Y, Z int32
	var aa, e, ab, ac int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96691
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96692
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	s = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if s&1 != 0 {
		goto e
	}
	Fn5900(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[42]))
	if i != v {
		e = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96695
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+224))
	c = m.T0[z].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96696
	if c == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96697
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+108))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		e = w
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96698
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+104))
	g = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96700
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if N&-2 == 4984 {
		h = g
		goto g
	}
	k = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	h = k
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96701
	P = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if P != l1 {
		goto h
	}
	l = 1
i:
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96702
	d = Fn5922(m, h, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d == l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96703
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96704
	n = 1
	S = Fn5576(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		e = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96705
	U = Fn5577(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		e = n
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96697
	W = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e = o
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
h:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+28))
	l = base.B2i32(Q == l1)
	goto i
}
func Fn5575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, n, b, o, p, q, d, r, s, t, g, c, u, v, w, j int32
	var e, x, y, z, A, k, B, l, h, C, D, E, F, G, f, H int32
	var I int32
	i = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96665
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96666
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = Fn5540(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96667
	d = Fn5558(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if d == l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96668
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	s = Fn5575(m, l0, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return f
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96670
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96672
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(v < w) == 0 {
		goto e
	}
	j = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96673
	e = Fn3478(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96676
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-6633) < 2 {
		l = e
		goto g
	}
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
g:
	h = Fn9511(m, l, j, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96672
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D < E {
		j = h
		goto f
	}
	if h != 0 {
		f = h
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96677
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	F = Fn5559(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
	goto c
}
func Fn5576(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, e, o, p, d, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104894
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn5540(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104895
	c = Fn5544(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == l0 {
		d = 0
		goto b
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104896
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn5576(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = 1
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104898
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	o = Fn5557(m, e, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return d
d:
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
}
func Fn5577(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, e, o, p, d, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104889
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn5540(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104890
	c = Fn5544(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == l0 {
		d = 0
		goto b
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104891
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn5577(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = 1
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104893
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	o = Fn5575(m, e, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return d
d:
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
}
func Fn6165(m *base.Module) int32 {
	a := m.M
	var N, O, b, P, A, Q, R, S, B, T, U, V, c, W, X, Y int32
	var Z, aa, ab, ac, d, i, ad, ae, af, e, ag, j, ah, ai, aj, f int32
	var ak, k, al, am, an, C, ao, ap, aq, l, ar, as, at, au, av, aw int32
	var n, ax, ay, az, D, aA, aB, aC, aD, E, aE, aF, aG, o, p, aH int32
	var aI, aJ, g, aK, q, aL, aM, aN, F, aO, aP, aQ, r, aR, aS, aT int32
	var aU, aV, aW, s, aX, aY, aZ, G, a0, a1, a2, a3, H, a4, a5, a6 int32
	var t, a7, a8, a9, h, ba, u, bb, bc, bd, I, be, bf, bg, v, bh int32
	var bi, bj, bk, bl, bm, w, bn, bo, bp, J, bq, br, bs, bt, K, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, x, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, y, bR, bS, bT, L, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var z int64
	N = 0
	O = m.G0
	b = O - 48
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 318909911662599
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	A = *(*int32)(unsafe.Add(a, _consts[43]))
	if A&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = A | 1
	Fn6164(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74253
	R = Fn25522(m, 82780824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = Fn1569(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	U = Fn25510(m, 83183456)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = Fn22907(m, U, 6)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74255
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	X = Fn15630(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74256
	i = Fn22911(m, 83202992)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	ae = Fn25510(m, 83183456)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = Fn22907(m, ae, 3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74258
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	j = Fn22911(m, 83201928)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74259
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ai = Fn25510(m, 83183456)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = Fn22907(m, ai, 3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74260
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	k = Fn22911(m, 83202184)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74261
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	am = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn15622(m, k, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 0
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = base.I32_div_s(f-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(C)
	l = (f + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	ar = Fn15626(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = base.I32_div_s(f-av, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74263
	n = Fn22911(m, 83202184)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74264
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	ay = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn15622(m, n, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	D = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	aC = base.I32_div_s(f-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74265
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	Fn15239(m, j, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	E = 0
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = base.I32_div_s(e-aF, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aE+aG))) = uint8(E)
	o = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74266
	p = Fn22911(m, 83201928)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74267
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	aI = Fn25510(m, 83183456)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = Fn22907(m, aI, 3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74268
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	q = Fn22911(m, 83202184)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74269
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	aM = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn15622(m, q, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	aQ = base.I32_div_s(g-aP, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aO+aQ))) = uint8(F)
	r = (g + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74270
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	aR = Fn15626(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	aW = base.I32_div_s(g-aV, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aU+aW))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74271
	s = Fn22911(m, 83202184)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74272
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	aY = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn15622(m, s, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	G = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = base.I32_div_s(g-a1, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a0+a2))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74273
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	Fn15239(m, p, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	H = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	a6 = base.I32_div_s(e-a5, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a4+a6))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74274
	t = Fn22911(m, 83201928)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74275
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	a8 = Fn25510(m, 83183456)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	h = Fn22907(m, a8, 3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74276
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	u = Fn22911(m, 83202184)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74277
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	bc = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn15622(m, u, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	I = 0
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	bg = base.I32_div_s(h-bf, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(be+bg))) = uint8(I)
	v = (h + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74278
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	bh = Fn15626(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	bl = *(*int32)(unsafe.Add(a, _consts[8]))
	bm = base.I32_div_s(h-bl, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bk+bm))) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74279
	w = Fn22911(m, 83202184)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74280
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	bo = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn15622(m, w, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	J = 0
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	bs = base.I32_div_s(h-br, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bq+bs))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74281
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	Fn15239(m, t, h)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	K = 0
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	bw = base.I32_div_s(e-bv, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bu+bw))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74282
	bx = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn15649(m, i, bx, e)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	bC = base.I32_div_s(c-bB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bA+bC))) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74283
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	bD = Fn15626(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[7]))
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	bI = base.I32_div_s(c-bH, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bG+bI))) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74284
	x = Fn22911(m, 83202184)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74285
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	bK = *(*int32)(unsafe.Add(a, _consts[48]))
	bL = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn15624(m, x, 1, bK, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[7]))
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	bQ = base.I32_div_s(c-bP, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bO+bQ))) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74286
	y = Fn22911(m, 83202184)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74287
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	bS = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn15622(m, y, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	L = 0
	bU = *(*int32)(unsafe.Add(a, _consts[7]))
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	bW = base.I32_div_s(c-bV, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bU+bW))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74288
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	bX = Fn15631(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[7]))
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	b2 = base.I32_div_s(c-b1, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(b0+b2))) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74289
	b3 = Fn15228(m, B, c)
	a = m.M
	b4 = m.ExcPending
	if b4 == 0 {
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = b5
		m.G0 = b + 48
		return b3
	}
a:
	return 0
}
func Fn6927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, aI, b, aJ, x, c, aK, y, d, aL, q, aM, aN, aO, e, aP int32
	var z, A, aQ, aR, aS, aT, B, C, aU, aV, aW, aX, aa, ab, ac, aY int32
	var aZ, ad, ae, a0, af, D, E, a1, ag, a2, F, G, a3, a4, a5, a6 int32
	var H, I, a7, a8, a9, ba, J, K, bb, L, N, bc, O, bd, P, be int32
	var bf, Q, bg, bh, bi, R, S, bj, ah, T, bk, o, U, bl, V, i int32
	var bm, bn, bo, r, bp, ai, bq, br, bs, bt, bu, W, X, bv, bw, bx int32
	var aj, s, by, bz, bA int32
	var ak, al int64
	var j, t, am, an, ao, bB, bC, ap, bD, Y, bE, bF, aq, bG, k, u float64
	var ar, as, at, bH, n, p, au, av, aw, bI, bJ, ax, bK, l, v, ay float64
	var az, aA, bL, bM, aB, bN, bO, bP, bQ, aC, bR, aD, aE, f, w, aF float64
	var aG, Z, g, h float64
	aH = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 813763158605829
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if x == aH {
		goto a
	}
	c = Fn6919(m, x, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189471
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if y == 0 {
		goto a
	}
	d = Fn6919(m, y, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189472
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189474
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if q == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(aM+aN<<3)+152))
	e = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, q, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189475
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if c == 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189476
	if d == 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(j, j) != 0 {
		an = j
		goto i
	}
	if base.F64_ne(base.F64_div(float64(1), j), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(t, float64(0)) != 0 {
		goto d
	}
	ao = t
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189478
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if z == 0 {
		goto a
	}
	A = Fn6913(m, z)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189480
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	if A == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[51]))
	aS = Fn1952(m, A, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189482
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	if B == 0 {
		goto a
	}
	C = Fn6913(m, B)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189484
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	if C == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[52]))
	aW = Fn1952(m, C, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto j
	}
	aa = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189485
	bB = *(*float64)(unsafe.Add(a, uint32(d)+16))
	bC = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	if e == ab {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aY = *(*int32)(unsafe.Add(a, _consts[53]))
	if ac == aY {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[54]))
	if ac == aZ {
		goto s
	}
	ap = float64(0.5)
	bD = *(*float64)(unsafe.Add(a, uint32(e)+16))
	Y = base.F64_sub(base.F64_mul(base.F64_add(bC, bB), ap), base.F64_mul(bD, ap))
	ad = aa ^ 1
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a0 = *(*int32)(unsafe.Add(a, _consts[55]))
	if ad|base.B2i32(ae != a0) != 0 {
		goto t
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189487
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if D == af {
		goto a
	}
	E = Fn6919(m, D, 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	bE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189488
	if E == ag {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(E)+8))
	aq = float64(0.5)
	bG = *(*float64)(unsafe.Add(a, uint32(e)+8))
	g = Y
	h = base.F64_sub(base.F64_mul(base.F64_add(bE, bF), aq), base.F64_mul(bG, aq))
c:
	aj = b + 28
	al = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(aj))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189524
	s = Fn22911(m, 83102656)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189525
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = g
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = h
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = bz
	m.G0 = b + 64
	return s
a:
	Fn22909(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
i:
	ao = an
	goto p
d:
	if base.F64_ge(j, t) != 0 {
		goto u
	}
	am = t
v:
	an = am
	goto i
u:
	am = j
	goto v
j:
	aa = 1
	goto q
r:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189512
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	if T == ah {
		goto a
	}
	aD = Fn6929(m, T)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189513
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189514
	U = Fn6919(m, o, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189515
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	if U == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189517
	aE = *(*float64)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	if V == 0 {
		goto a
	}
	i = Fn3477(m, V)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189518
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189519
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(bn < bo) == 0 {
		g = aE
		h = aD
		goto c
	}
	f = aE
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189520
	r = Fn3478(m, i)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189522
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	ai = 0
	if r == ai {
		W = ai
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = *(*int32)(unsafe.Add(a, uint32(bq+br<<3)+16))
	if uint32(bs+-4653) < 2 {
		W = r
		goto k
	}
	bt = Fn25607(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	W = bt
k:
	X = Fn6925(m, o, W)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189523
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	if X == 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(X)+16))
	if base.F64_ne(f, f) != 0 {
		aG = f
		goto l
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(w, float64(0)) != 0 {
		goto e
	}
	Z = w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189519
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bw < bx {
		f = Z
		goto w
	}
	g = Z
	h = aD
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189504
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	if O == 0 {
		goto a
	}
	bO = Fn6929(m, O)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189506
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	if P == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 831578682949632
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	Q = Fn6919(m, P, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189507
	if Q == bh {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189509
	bP = *(*float64)(unsafe.Add(a, uint32(Q)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	if R == 0 {
		goto a
	}
	S = Fn6909(m, R)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	if S == 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(S)+16))
	aC = float64(0.5)
	bR = *(*float64)(unsafe.Add(a, uint32(e)+16))
	g = base.F64_sub(base.F64_mul(base.F64_add(base.F64_add(bP, bQ), float64(-10)), aC), base.F64_mul(bR, aC))
	h = bO
	goto c
t:
	a2 = *(*int32)(unsafe.Add(a, _consts[56]))
	if ad|base.B2i32(ae != a2) != 0 {
		goto y
	}
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(k, k) != 0 {
		as = k
		goto m
	}
	if base.F64_ne(base.F64_div(float64(1), k), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto f
	}
	if base.F64_ne(u, float64(0)) != 0 {
		goto f
	}
	at = u
z:
	bH = *(*float64)(unsafe.Add(a, uint32(e)+8))
	g = Y
	h = base.F64_add(base.F64_sub(at, bH), float64(-4))
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189490
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	if F == 0 {
		goto a
	}
	G = Fn6913(m, F)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189492
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	if G == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[57]))
	a5 = Fn1714(m, G, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189494
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	if H == 0 {
		goto a
	}
	I = Fn6913(m, H)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189496
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if I == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[58]))
	a9 = Fn1714(m, I, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 0 {
		goto B
	}
	g = Y
	h = base.F64_add(ao, float64(4))
	goto c
m:
	at = as
	goto z
f:
	if base.F64_ge(k, u) != 0 {
		goto C
	}
	ar = u
D:
	as = ar
	goto m
C:
	ar = k
	goto D
A:
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(l, l) != 0 {
		az = l
		goto n
	}
	if base.F64_ne(base.F64_div(float64(1), l), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto g
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto g
	}
	if base.F64_ne(v, float64(0)) != 0 {
		goto g
	}
	aA = v
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189501
	bL = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	if L == 0 {
		goto a
	}
	N = Fn6919(m, L, 2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189502
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if N == 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(N)+16))
	aB = float64(0.5)
	bN = *(*float64)(unsafe.Add(a, uint32(e)+16))
	g = base.F64_sub(base.F64_mul(base.F64_add(bL, bM), aB), base.F64_mul(bN, aB))
	h = aA
	goto c
B:
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(n, n) != 0 {
		av = n
		goto o
	}
	if base.F64_ne(n, float64(0)) != 0 {
		goto h
	}
	if base.F64_ne(p, float64(0)) != 0 {
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), p), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto h
	}
	aw = p
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189498
	bI = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	if J == 0 {
		goto a
	}
	K = Fn6919(m, J, 2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189499
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	if K == 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(K)+16))
	ax = float64(0.5)
	bK = *(*float64)(unsafe.Add(a, uint32(e)+16))
	g = base.F64_sub(base.F64_mul(base.F64_add(bI, bJ), ax), base.F64_mul(bK, ax))
	h = aw
	goto c
o:
	aw = av
	goto F
h:
	if base.F64_le(n, p) != 0 {
		goto G
	}
	au = p
H:
	av = au
	goto o
G:
	au = n
	goto H
n:
	aA = az
	goto E
g:
	if base.F64_ge(l, v) != 0 {
		goto I
	}
	ay = v
J:
	az = ay
	goto n
I:
	ay = l
	goto J
l:
	Z = aG
	goto x
e:
	if base.F64_ge(f, w) != 0 {
		goto K
	}
	aF = w
L:
	aG = aF
	goto l
K:
	aF = f
	goto L
}
func Fn7712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, U, V, W, X, e, Y, f, Z, aa, ab, g, ac, d int32
	var ad, C, ae, af, ag, h, ah, x, ai, D, aj, ak, al, am, i, an int32
	var y, E, ao, ap, aq, ar, c, as, F, at, au, av, aw, ax, j, k int32
	var ay, az, aA, aB, G, aC, aD, aE, aF, aG, l, n, aH, aI, aJ, aK int32
	var H, aL, aM, aN, aO, aP, I, o, p, aQ, aR, aS, aT, J, aU, aV int32
	var aW, aX, aY, K, q, aZ, a0, a1, r, a2, s, t, a3, a4, a5, a6 int32
	var L, a7, N, a8, a9, ba, bb, O, u, bc, bd, be, z, bf, v, w int32
	var bg, P, bh, bi, bj, Q, bk, A, bl, bm, bn, bo, bp, bq int32
	var B int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, R, bC, bD, bE, bF float64
	var bG, bH float64
	S = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 877620732362758
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l1 == S {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204338
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+184))
	e = m.T0[X].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204340
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+152))
	g = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204341
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	d = Fn7713(m, l0, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204342
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+192))
	h = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, l1, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204343
	x = Fn7317(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204345
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	if x == 0 {
		goto b
	}
	D = Fn18269(m, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204347
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	if h == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+192))
	i = m.T0[am].(func(*base.Module, int32, int32) int32)(m, h, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204349
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if y == 0 {
		goto b
	}
	E = Fn12321(m, y)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204351
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	if i == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+192))
	c = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, i, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204352
	if d == 0 {
		goto b
	}
	br = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204353
	bs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bt = *(*float64)(unsafe.Add(a, uint32(d)+16))
	F = Fn6878(m, br, bs, bt)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204354
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204355
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<3)+120))
	m.T0[aw].(func(*base.Module, int32, int32))(m, c, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204356
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = Fn22911(m, 83039216)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204357
	bv = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = bv
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_add(base.F64_mul(bu, float64(0.5)), float64(4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204358
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+192))
	G = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204360
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	if j == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD+aE<<3)+148))
	m.T0[aF].(func(*base.Module, int32, int32))(m, j, G)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204361
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn22911(m, 83039216)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204362
	bx = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = bx
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = base.F64_add(base.F64_mul(bw, float64(0.5)), float64(4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204363
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(aI+aJ<<3)+192))
	H = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204365
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	if l == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int32)(unsafe.Add(a, uint32(aM+aN<<3)+148))
	m.T0[aO].(func(*base.Module, int32, int32))(m, l, H)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204366
	if g == I {
		goto b
	}
	bz = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bA = *(*float64)(unsafe.Add(a, uint32(g)+16))
	bB = *(*float64)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204367
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	p = Fn22911(m, 83039216)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204368
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	R = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_mul(base.F64_sub(bB, bA), R)
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = base.F64_mul(base.F64_sub(by, bz), R)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204369
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(aR+aS<<3)+192))
	J = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204371
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	if o == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV+aW<<3)+148))
	m.T0[aX].(func(*base.Module, int32, int32))(m, o, J)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204373
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == K {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ+a0<<3)+152))
	r = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, q, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204374
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	t = Fn22911(m, 83039216)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204375
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if r == 0 {
		goto b
	}
	bC = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204376
	bD = *(*float64)(unsafe.Add(a, uint32(r)+16))
	bE = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = base.F64_sub(base.F64_mul(bE, float64(0.5)), bD)
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = base.F64_neg(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204377
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4+a5<<3)+192))
	L = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204379
	if s == N {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = *(*int32)(unsafe.Add(a, uint32(a8+a9<<3)+148))
	m.T0[ba].(func(*base.Module, int32, int32))(m, s, L)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204381
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == O {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	be = *(*int32)(unsafe.Add(a, uint32(bc+bd<<3)+152))
	z = m.T0[be].(func(*base.Module, int32, int32) int32)(m, u, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204382
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = Fn22911(m, 83039216)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204383
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204384
	bG = *(*float64)(unsafe.Add(a, uint32(z)+16))
	bH = *(*float64)(unsafe.Add(a, uint32(d)+16))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_sub(base.F64_mul(bH, float64(0.5)), bG)
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204385
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(bh+bi<<3)+192))
	Q = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204387
	if v == A {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	bn = *(*int32)(unsafe.Add(a, uint32(bl+bm<<3)+148))
	m.T0[bn].(func(*base.Module, int32, int32))(m, v, Q)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = bp
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn7722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, U, V, W, X, e, Y, f, Z, aa, ab, g, ac, d int32
	var ad, C, ae, af, ag, h, ah, x, ai, D, aj, ak, al, am, i, an int32
	var y, E, ao, ap, aq, ar, c, as, F, at, au, av, aw, ax, j, k int32
	var ay, az, aA, aB, G, aC, aD, aE, aF, aG, l, n, aH, aI, aJ, aK int32
	var H, aL, aM, aN, aO, aP, I, o, p, aQ, aR, aS, aT, J, aU, aV int32
	var aW, aX, aY, K, q, aZ, a0, a1, r, a2, s, t, a3, a4, a5, a6 int32
	var L, a7, N, a8, a9, ba, bb, O, u, bc, bd, be, z, bf, v, w int32
	var bg, P, bh, bi, bj, Q, bk, A, bl, bm, bn, bo, bp, bq int32
	var B int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, R, bC, bD, bE, bF float64
	var bG, bH float64
	S = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 878488315756550
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l1 == S {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204540
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+184))
	e = m.T0[X].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204542
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+152))
	g = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204543
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	d = Fn7723(m, l0, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204544
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+192))
	h = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, l1, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204545
	x = Fn7317(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204547
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	if x == 0 {
		goto b
	}
	D = Fn18269(m, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204549
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	if h == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+192))
	i = m.T0[am].(func(*base.Module, int32, int32) int32)(m, h, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204551
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if y == 0 {
		goto b
	}
	E = Fn12321(m, y)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204553
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	if i == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+192))
	c = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, i, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204554
	if d == 0 {
		goto b
	}
	br = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204555
	bs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bt = *(*float64)(unsafe.Add(a, uint32(d)+16))
	F = Fn6878(m, br, bs, bt)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204556
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204557
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<3)+120))
	m.T0[aw].(func(*base.Module, int32, int32))(m, c, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204558
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = Fn22911(m, 83039216)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204559
	bv = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = bv
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_add(base.F64_mul(bu, float64(0.5)), float64(4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204560
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+192))
	G = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204562
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	if j == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD+aE<<3)+148))
	m.T0[aF].(func(*base.Module, int32, int32))(m, j, G)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204563
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn22911(m, 83039216)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204564
	bx = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = bx
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = base.F64_add(base.F64_mul(bw, float64(0.5)), float64(4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204565
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(aI+aJ<<3)+192))
	H = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204567
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	if l == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int32)(unsafe.Add(a, uint32(aM+aN<<3)+148))
	m.T0[aO].(func(*base.Module, int32, int32))(m, l, H)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 204568
	if g == I {
		goto b
	}
	bz = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bA = *(*float64)(unsafe.Add(a, uint32(g)+16))
	bB = *(*float64)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204569
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	p = Fn22911(m, 83039216)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204570
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	R = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_mul(base.F64_sub(bB, bA), R)
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = base.F64_mul(base.F64_sub(by, bz), R)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204571
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(aR+aS<<3)+192))
	J = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204573
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	if o == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV+aW<<3)+148))
	m.T0[aX].(func(*base.Module, int32, int32))(m, o, J)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204575
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == K {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ+a0<<3)+152))
	r = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, q, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204576
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	t = Fn22911(m, 83039216)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204577
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if r == 0 {
		goto b
	}
	bC = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204578
	bD = *(*float64)(unsafe.Add(a, uint32(r)+16))
	bE = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = base.F64_sub(base.F64_mul(bE, float64(0.5)), bD)
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = base.F64_neg(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204579
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4+a5<<3)+192))
	L = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204581
	if s == N {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = *(*int32)(unsafe.Add(a, uint32(a8+a9<<3)+148))
	m.T0[ba].(func(*base.Module, int32, int32))(m, s, L)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204583
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == O {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	be = *(*int32)(unsafe.Add(a, uint32(bc+bd<<3)+152))
	z = m.T0[be].(func(*base.Module, int32, int32) int32)(m, u, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204584
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = Fn22911(m, 83039216)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204585
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204586
	bG = *(*float64)(unsafe.Add(a, uint32(z)+16))
	bH = *(*float64)(unsafe.Add(a, uint32(d)+16))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_sub(base.F64_mul(bH, float64(0.5)), bG)
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204587
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(bh+bi<<3)+192))
	Q = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204589
	if v == A {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	bn = *(*int32)(unsafe.Add(a, uint32(bl+bm<<3)+148))
	m.T0[bn].(func(*base.Module, int32, int32))(m, v, Q)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = bp
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn8221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var I, ao, b, ap, aq, o, ar, J, as, at, p, au, q, K, g, av int32
	var L, r, c, aw, N, O, ax, k, ay, s, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, t, aK, u, aL, P, aM, Q, aN, aO, v, aP int32
	var aQ, R, w, aR, x, aS, S, aT, aU, T, U, h, aV, aW, aX, V int32
	var e, aY, W, X, Y, d, Z, y, z, aZ, a0, a1, A, a2, a3, a4 int32
	var B, a5, a6, a7, a8, aa, a9, ba, bb, C, ab, D, E, bc, bd, be int32
	var i, bf, bg, ac, ad, bh, bi, ae, af, l, bj, bk, bl, F, bm, bn int32
	var bo, ag, bp, bq, br, G, bs, bt, n, ah, ai, aj, bu, bv, bw, bx int32
	var ak, by, bz, bA, al, bB, bC, bD, f, bE int32
	var am, H, j float64
	var an int64
	_ = bn
	I = 0
	ao = m.G0
	b = ao - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	base.MemoryFill(m, b+28, I, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79558
	if l3 == I {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79559
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	aq = *(*int32)(unsafe.Add(a, _consts[59]))
	o = Fn15667(m, l3, aq, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79560
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	J = Fn8171(m, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79561
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	at = *(*int32)(unsafe.Add(a, _consts[60]))
	p = Fn15667(m, l3, at, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79562
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79563
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79564
	K = *(*int32)(unsafe.Add(a, uint32(q)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	g = Fn8163(m, p, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79565
	if g == L {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if r != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79566
	c = Fn22911(m, 82844344)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	O = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79567
	Fn7954(m, c, J, O, N)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79568
	ay = *(*int32)(unsafe.Add(a, _consts[62]))
	s = Fn15667(m, l3, ay, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79570
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if s == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[63]))
	aB = Fn1714(m, s, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79571
	Fn8166(m, g, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79572
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aE = Fn18063(m, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	aJ = base.I32_div_s(c-aI, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aH+aJ))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aE
i:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79573
	aK = *(*int32)(unsafe.Add(a, _consts[64]))
	u = Fn15667(m, l3, aK, t)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79574
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	P = Fn5754(m, u)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79575
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, _consts[65]))
	if Q&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = Q | 1
	Fn8060(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
j:
	aO = 0
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	if v == aO {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	V = v
l:
	e = Fn5063(m, V, P)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79583
	if e == W {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X < 1 {
		goto e
	}
	Y = (e + 15) & -4
	d = 0
	Z = X
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79584
	y = Y + d<<2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if z == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[67]))
	a0 = Fn1714(m, z, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79588
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	if A == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[68]))
	a3 = Fn1714(m, A, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79590
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	if B == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[69]))
	a6 = Fn1714(m, B, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		n = d
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if a8 == 0 {
		goto p
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79591
	a9 = *(*int32)(unsafe.Add(a, _consts[70]))
	ba = Fn8458(m, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = ba
c:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = bE
	m.G0 = b + 64
	return f
g:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79607
	bB = *(*int32)(unsafe.Add(a, _consts[71]))
	bC = Fn8458(m, bB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	f = bC
	goto c
b:
	Fn22909(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	ak = b + 40
	an = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = an
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79610
	by = Fn8458(m, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = by
	goto c
e:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	if p != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79608
	bu = Fn7962(m, l1, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	f = bu
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79576
	aP = *(*int32)(unsafe.Add(a, _consts[72]))
	aQ = *(*int32)(unsafe.Add(a, _consts[73]))
	R = 0
	w = Fn5117(m, aP, aQ, 1, 2, R, R)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79577
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	x = Fn5127(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79578
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	S = Fn5133(m, w, x)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79579
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	aU = *(*int32)(unsafe.Add(a, _consts[74]))
	T = 0
	U = -1
	h = Fn5102(m, aU, T, S, T, U, U)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79580
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	Fn5103(m, w, x)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79582
	if h == aX {
		goto b
	}
	V = h
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79583
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	ah = n + 1
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah < ai {
		d = ah
		Z = ai
		goto m
	}
	goto e
n:
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(bt)
	n = d
	goto d
o:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(bs)
	n = d
	goto d
p:
	am = float64(50)
	C = d + 1
	if Z <= C {
		G = d
		j = am
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79592
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	D = Y + C<<2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	if E == ab {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, _consts[75]))
	bd = Fn2169(m, E, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		G = d
		j = am
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79596
	if i == 0 {
		goto b
	}
	bf = Fn1709(m, i)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79598
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = Fn1706(m, i, ac, bf+-1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	H = Fn8159(m, ad)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if base.F64_eq(H, H) != 0 {
		G = C
		j = H
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79600
	l = Fn22911(m, 82569200)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79601
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	Fn1584(m, l)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79602
	bl = *(*int32)(unsafe.Add(a, _consts[76]))
	F = Fn1572(m, l, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	if F == 0 {
		goto b
	}
	bn = Fn1572(m, F, ae)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 79605
	ag = Fn1573(m, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79606
	bq = Fn8458(m, ag)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = bq
	goto c
f:
	if base.F64_le(j, float64(0)) != 0 {
		goto g
	}
	if base.F64_gt(j, float64(90)) != 0 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_div(j, float64(100))
	n = G
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 79609
	bw = Fn7967(m, l1, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	f = bw
	goto c
}
func Fn8381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, G, b, H, e, I, g, h, J, i, K, t, d, L, c, N int32
	var O, P, u, Q, f, R, S, T, U, V, W, X, v, w, Y, Z int32
	var aa, x, ab, j, ac, ad, ae, af, ag, ah, ai, aj, ak, al, k, am int32
	var an, ao, ap, aq, ar, as, at, au, av, l, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, y, aG, aH, z, aI, n, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, o, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, A, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, B, bl, bm, bn, bo, p, bp, bq, br, bs, bt, bu, bv, q int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var r, bM, bN, bO, bP, bQ, C, D, bR, bS, bT, bU, bV, E, bW, bX int32
	var F int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = T, Z, ae, ag, aj, ao, aq, at, ay, aA, aD, aK, aM, aP, aU, aW
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a2, a8, bc, bi, bm, br, bt, by, bA, bG, bN, bP, bR
	s = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 271540717355013
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	if l1 == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	e = Fn21028(m, l1, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63225
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63226
	h = Fn20799(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63228
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	i = Fn19197(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63229
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63231
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	if g == 0 {
		goto b
	}
	d = Fn15613(m, g, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63232
	c = Fn22911(m, 82569200)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63233
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn1584(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63234
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	u = Fn15667(m, d, P, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63235
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	f = Fn5741(m, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63236
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	S = *(*int32)(unsafe.Add(a, _consts[78]))
	T = Fn1723(m, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63237
	V = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if V&1 != 0 {
		goto e
	}
	Fn4157(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63238
	X = 0
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	if f == X {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63239
	w = Fn2186(m, f, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63240
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	Z = Fn1723(m, c, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63241
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	ab = *(*int32)(unsafe.Add(a, _consts[81]))
	j = Fn15668(m, d, ab, x)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63242
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	ad = *(*int32)(unsafe.Add(a, _consts[82]))
	ae = Fn1723(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63243
	ag = Fn1723(m, c, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63244
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ai = *(*int32)(unsafe.Add(a, _consts[83]))
	aj = Fn1723(m, c, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63245
	al = *(*int32)(unsafe.Add(a, _consts[84]))
	k = Fn15668(m, d, al, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63246
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	an = *(*int32)(unsafe.Add(a, _consts[85]))
	ao = Fn1723(m, c, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63247
	aq = Fn1723(m, c, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63248
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	as = *(*int32)(unsafe.Add(a, _consts[86]))
	at = Fn1723(m, c, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63249
	av = *(*int32)(unsafe.Add(a, _consts[87]))
	l = Fn15667(m, d, av, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63250
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	ax = *(*int32)(unsafe.Add(a, _consts[88]))
	ay = Fn1723(m, c, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63251
	aA = Fn1723(m, c, l)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63252
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aC = *(*int32)(unsafe.Add(a, _consts[83]))
	aD = Fn1723(m, c, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63253
	aF = *(*int32)(unsafe.Add(a, _consts[84]))
	y = Fn15668(m, d, aF, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if y != 0 {
		n = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63254
	aH = *(*int32)(unsafe.Add(a, _consts[89]))
	z = Fn15667(m, d, aH, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if z == 0 {
		goto j
	}
	n = z
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63255
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	aJ = *(*int32)(unsafe.Add(a, _consts[90]))
	aK = Fn1723(m, c, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63256
	aM = Fn1723(m, c, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63257
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aO = *(*int32)(unsafe.Add(a, _consts[91]))
	aP = Fn1723(m, c, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63258
	aR = *(*int32)(unsafe.Add(a, _consts[59]))
	o = Fn15667(m, d, aR, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63259
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	aT = *(*int32)(unsafe.Add(a, _consts[92]))
	aU = Fn1723(m, c, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63260
	aW = Fn1723(m, c, o)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63261
	aY = *(*int32)(unsafe.Add(a, _consts[93]))
	aZ = Fn15667(m, d, aY, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63262
	a1 = *(*int32)(unsafe.Add(a, _consts[94]))
	a2 = Fn1723(m, c, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63263
	a4 = *(*int32)(unsafe.Add(a, _consts[95]))
	a5 = Fn15667(m, d, a4, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63264
	a7 = *(*int32)(unsafe.Add(a, _consts[96]))
	a8 = Fn1723(m, c, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63265
	ba = *(*int32)(unsafe.Add(a, _consts[95]))
	A = Fn15667(m, d, ba, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63266
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	bc = Fn1723(m, c, A)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63267
	be = *(*int32)(unsafe.Add(a, _consts[97]))
	bf = Fn15667(m, d, be, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63268
	bh = *(*int32)(unsafe.Add(a, _consts[98]))
	bi = Fn1723(m, c, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63269
	bk = *(*int32)(unsafe.Add(a, _consts[97]))
	B = Fn15667(m, d, bk, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63270
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	bm = Fn1723(m, c, B)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63271
	bo = *(*int32)(unsafe.Add(a, _consts[99]))
	p = Fn15667(m, d, bo, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63272
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	bq = *(*int32)(unsafe.Add(a, _consts[100]))
	br = Fn1723(m, c, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63273
	bt = Fn1723(m, c, p)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63274
	bv = *(*int32)(unsafe.Add(a, _consts[101]))
	q = Fn15667(m, d, bv, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63275
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	bx = *(*int32)(unsafe.Add(a, _consts[102]))
	by = Fn1723(m, c, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63276
	bA = Fn1723(m, c, q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63277
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bC = *(*int32)(unsafe.Add(a, _consts[103]))
	bD = Fn2174(m, f, bC)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63278
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bF = *(*int32)(unsafe.Add(a, _consts[104]))
	bG = Fn1723(m, c, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63279
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bI = Fn20800(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63280
	bK = Fn20800(m, e)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	r = bK + -1
	if r < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 63281
	bM = *(*int32)(unsafe.Add(a, _consts[105]))
	bN = Fn1723(m, c, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63282
	bP = Fn1626(m, c, r)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 63283
	if r == 1 {
		goto r
	}
	C = 42248
s:
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	bR = Fn1723(m, c, D)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 63284
	bT = Fn1573(m, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	E = bT
t:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = bW
	m.G0 = b + 48
	return E
b:
	Fn22909(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	bV = *(*int32)(unsafe.Add(a, _consts[106]))
	E = bV
	goto t
r:
	C = 42244
	goto s
}
func Fn10275(m *base.Module) int32 {
	a := m.M
	var G, H, b, I, J, K, x, L, N, O, c, P, Q, R, S, T int32
	var U, V, d, i, W, j, X, Y, Z, e, aa, ab, ac, ad, ae, af int32
	var ag, g, k, ah, ai, aj, y, ak, al, am, l, an, ao, ap, aq, z int32
	var ar, as, at, n, au, av, aw, A, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, B, aI, aJ, aK, o, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var p, aT, q, aU, aV, aW, f, aX, aY, aZ, a0, a1, a2, a3, h, r int32
	var a4, a5, a6, C, a7, a8, a9, s, ba, bb, bc, bd, D, be, bf, bg int32
	var t, bh, bi, bj, E, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var F, bv, bw, bx, by, bz, bA, bB, bC, bD, u, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, v, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var w int64
	_ = G
	G = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 344860104065030
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	J = Fn25522(m, 82952568)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = Fn1569(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80295
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	N = Fn25510(m, 83183456)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = Fn22907(m, N, 9)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Q = Fn15630(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80297
	i = Fn22911(m, 83202440)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = Fn22911(m, 83201928)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80299
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Y = Fn25510(m, 83183456)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Fn22907(m, Y, 5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80300
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	ab = Fn15626(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	ag = base.I32_div_s(e-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	g = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80301
	k = Fn22911(m, 83202184)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80302
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	ai = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn15622(m, k, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = 0
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	am = base.I32_div_s(e-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80303
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	l = Fn22911(m, 83202184)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80304
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	ao = *(*int32)(unsafe.Add(a, _consts[108]))
	ap = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn15624(m, l, 1, ao, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	z = 0
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	at = base.I32_div_s(e-as, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ar+at))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80305
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	n = Fn22911(m, 83202184)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80306
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	av = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn15622(m, n, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	az = base.I32_div_s(e-ay, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ax+az))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80307
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	aA = Fn15626(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = base.I32_div_s(e-aE, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aD+aF))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80308
	Fn15239(m, j, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80309
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn15628(m, i, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	B = 0
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = base.I32_div_s(c-aJ, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aI+aK))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80310
	o = Fn22911(m, 83202184)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80311
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	aM = *(*int32)(unsafe.Add(a, _consts[111]))
	aN = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn15624(m, o, 1, aM, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	aS = base.I32_div_s(c-aR, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aQ+aS))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80312
	p = Fn22911(m, 83202440)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80313
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = Fn22911(m, 83201928)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	aV = Fn25510(m, 83183456)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = Fn22907(m, aV, 5)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80315
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	aY = Fn15626(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	a3 = base.I32_div_s(f-a2, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a1+a3))) = uint8(a0)
	h = (f + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80316
	r = Fn22911(m, 83202184)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80317
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	a5 = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn15622(m, r, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	C = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = base.I32_div_s(f-a8, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a7+a9))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80318
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	s = Fn22911(m, 83202184)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80319
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	bb = *(*int32)(unsafe.Add(a, _consts[113]))
	bc = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn15624(m, s, 1, bb, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	D = 0
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	bg = base.I32_div_s(f-bf, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(be+bg))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80320
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	t = Fn22911(m, 83202184)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80321
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	bi = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn15622(m, t, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	E = 0
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	bl = *(*int32)(unsafe.Add(a, _consts[8]))
	bm = base.I32_div_s(f-bl, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bk+bm))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80322
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	bn = Fn15626(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	bs = base.I32_div_s(f-br, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bq+bs))) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80323
	Fn15239(m, q, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80324
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn15628(m, p, q)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	F = 0
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	bw = *(*int32)(unsafe.Add(a, _consts[8]))
	bx = base.I32_div_s(c-bw, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bv+bx))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80325
	by = Fn15626(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	bD = base.I32_div_s(c-bC, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bB+bD))) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80326
	u = Fn22911(m, 83202184)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80327
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	bF = *(*int32)(unsafe.Add(a, _consts[114]))
	bG = *(*int32)(unsafe.Add(a, _consts[115]))
	Fn15624(m, u, 1, bF, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[7]))
	bK = *(*int32)(unsafe.Add(a, _consts[8]))
	bL = base.I32_div_s(c-bK, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bJ+bL))) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80328
	bM = Fn15626(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[7]))
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	bR = base.I32_div_s(c-bQ, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bP+bR))) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80329
	v = Fn22911(m, 83202184)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80330
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	bT = *(*int32)(unsafe.Add(a, _consts[116]))
	bU = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn15624(m, v, 1, bT, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[7]))
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	bZ = base.I32_div_s(c-bY, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bX+bZ))) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80331
	b0 = Fn15631(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[7]))
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
	b5 = base.I32_div_s(c-b4, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(b3+b5))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80332
	b6 = Fn15228(m, x, c)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = b8
		m.G0 = b + 48
		return b6
	}
a:
	return 0
}
func Fn10384(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, I, b, J, K, L, N, c, O, d, P, Q, R, S, j, T int32
	var U, V, W, k, X, Y, Z, aa, l, ab, g, ac, ad, ae, af, ag int32
	var ah, ai, aj, n, ak, al, am, an, o, ao, h, ap, aq, ar, as, at int32
	var au, av, aw, p, q, ax, ay, az, aA, aB, x, aC, aD, aE, aF, aG int32
	var e, aH, aI, aJ, aK, aL, v, aM, y, aN, aO, aP, aQ, z, aR, aS int32
	var aT, aU, aV, f, aW, aX, aY, aZ, a0, r, a1, s, a2, a3, a4, a5 int32
	var A, a6, a7, a8, a9, ba, bb, bc, bd int32
	var B int64
	var t, be, bf, bg, C, D, i, u, E, F, bh, G, H, bi, bj, bk float64
	var bl, bm, bn, bo float64
	w = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 701832015904773
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	if l1 == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+184))
	c = m.T0[N].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163410
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	d = Fn13616(m, l0, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	t = Fn10378(m, l0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163412
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163413
	be = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Fn10300(m, b, l1, t, float64(0), be, float64(0.4), float64(25))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163414
	bf = Fn10380(m, l0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163416
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+132))
	bg = m.T0[V].(func(*base.Module, int32, int32) float64)(m, j, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163417
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	k = Fn22911(m, 83039216)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163418
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = t
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = float64(0)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163419
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+192))
	l = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l1, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163420
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	g = Fn12007(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163421
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163422
	C = float64(0)
	Fn12013(m, g, C, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163423
	D = float64(12)
	i = base.F64_sub(base.F64_add(bf, bg), t)
	u = base.F64_mul(i, float64(0.5))
	E = base.F64_add(u, float64(-9))
	Fn12016(m, g, float64(9), float64(0), D, E, D, u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163424
	F = base.F64_add(u, float64(9))
	Fn12016(m, g, float64(12), F, float64(15), i, float64(24), i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163426
	if l == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+120))
	m.T0[ai].(func(*base.Module, int32, int32))(m, l, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163427
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	n = Fn22911(m, 83039216)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163428
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = t
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = base.F64_add(bh, float64(-24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163429
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+192))
	o = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l1, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163430
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	h = Fn12007(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163431
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163432
	Fn12013(m, h, float64(0), i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163433
	G = float64(12)
	Fn12016(m, h, float64(9), i, G, F, G, u)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163434
	H = float64(0)
	Fn12016(m, h, float64(12), E, float64(15), H, float64(24), H)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163436
	if o == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	av = *(*int32)(unsafe.Add(a, uint32(at+au<<3)+120))
	m.T0[av].(func(*base.Module, int32, int32))(m, o, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163437
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	q = Fn22911(m, 83039216)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163439
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	bi = Fn10380(m, l0, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = bi
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = float64(24)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163440
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+192))
	x = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l1, q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163442
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	if p == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD+aE<<3)+148))
	m.T0[aF].(func(*base.Module, int32, int32))(m, p, x)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163443
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	e = Fn10379(m, l0, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[118]))
	if e == aI {
		goto c
	}
	bj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163444
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163445
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<3)+152))
	v = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163446
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	if v == 0 {
		goto b
	}
	bk = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163447
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	y = Fn12063(m, base.F64_mul(base.F64_sub(bj, bk), float64(0.5)))
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163448
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO+aP<<3)+192))
	z = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163449
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(aS+aT<<3)+148))
	m.T0[aU].(func(*base.Module, int32, int32))(m, e, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163450
	f = Fn10382(m, l0, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[118]))
	if f == aX {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163451
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163452
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+aZ<<3)+152))
	r = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163453
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if r == 0 {
		goto b
	}
	bm = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163454
	s = Fn22911(m, 83039216)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163455
	bn = *(*float64)(unsafe.Add(a, uint32(r)+16))
	bo = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_sub(bo, bn)
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = base.F64_mul(base.F64_sub(bl, bm), float64(0.5))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163456
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3+a4<<3)+192))
	A = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, l1, s)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163457
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = *(*int32)(unsafe.Add(a, uint32(a8+a9<<3)+148))
	m.T0[ba].(func(*base.Module, int32, int32))(m, f, A)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
d:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = bc
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn10395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, U, V, W, X, d, Y, j, Z, aa, ab, x, ac, e int32
	var ad, ae, B, y, k, af, C, ag, ah, ai, D, aj, ak, E, z, l int32
	var al, F, am, an, ao, ap, aq, G, ar, n, as, at, au, av, o, aw int32
	var ax, ay, az, p, aA, f, aB, aC, aD, aE, q, aF, H, aG, aH, aI int32
	var aJ, I, r, aK, aL, aM, c, aN, J, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, s, aW, K, aX, aY, aZ, a0, a1, A, L, g, a2, N, t, a3 int32
	var u, a4, a5, a6, a7, a8, v, a9, ba, bb, bc, bd, O, P, be, bf int32
	var bg, bh, Q, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv int32
	var w int64
	var bw, bx, h, R, i, by, bz, bA, bB, bC, bD, bE, bF float64
	_, _ = aa, ap
	S = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 700002359836680
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if l1 == S {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162983
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+184))
	d = m.T0[X].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162984
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = Fn13616(m, l0, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162985
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aa = Fn10391(m, l0, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162986
	x = Fn10391(m, l0, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162988
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if x == 0 {
		goto b
	}
	e = Fn13583(m, x, float64(10), float64(0))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162990
	ae = 0
	B = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if y == ae {
		goto b
	}
	k = Fn17681(m, y, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162992
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	if k == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+100))
	D = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, k, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162994
	ak = 0
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	if z == ak {
		goto b
	}
	l = Fn17681(m, z, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162996
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	if l == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+100))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, l, F)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162997
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	if j == 0 {
		goto b
	}
	bw = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162998
	if e == 0 {
		goto b
	}
	bx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162999
	G = Fn13826(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163000
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	n = Fn22911(m, 83039216)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	h = base.F64_mul(base.F64_sub(bw, bx), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = float64(0)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163002
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(at+au<<3)+192))
	o = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l1, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163004
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	if o == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+192))
	p = m.T0[az].(func(*base.Module, int32, int32) int32)(m, o, D)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163005
	f = Fn22911(m, 83045880)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163006
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	R = float64(5)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = float64(1)
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = R
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163008
	if p == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)+192))
	q = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, p, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163010
	if q == H {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH<<3)+120))
	m.T0[aI].(func(*base.Module, int32, int32))(m, q, G)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163012
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == I {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(aK+aL<<3)+224))
	c = m.T0[aM].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163013
	if c == J {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163014
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO+aP<<3)+108))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto d
	}
	i = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163015
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(aT+aU<<3)+104))
	s = m.T0[aV].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163016
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	K = 0
	if s == K {
		A = K
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+aY<<3)+16))
	if uint32(aZ+-1) < 2 {
		A = s
		goto c
	}
	a0 = Fn25607(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	A = a0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163017
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	g = Fn13790(m, A, L)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163018
	if g == N {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163019
	t = Fn13895(m, g, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163020
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	u = Fn22911(m, 83039216)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163023
	by = *(*float64)(unsafe.Add(a, uint32(t)+16))
	bz = Fn13894(m, g, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = base.F64_sub(base.F64_add(i, by), bz)
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = base.F64_add(h, float64(5))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163024
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+a7<<3)+192))
	v = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l1, u)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163026
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	if v == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	bc = *(*int32)(unsafe.Add(a, uint32(ba+bb<<3)+120))
	m.T0[bc].(func(*base.Module, int32, int32))(m, v, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if base.F64_gt(i, float64(0)) == 0 {
		goto f
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163027
	P = Fn12180(m, float64(0.3))
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163028
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(bf+bg<<3)+192))
	Q = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, l1, P)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163029
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	Fn10299(m, b, Q, i, float64(0), bA)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163014
	bB = *(*float64)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = *(*int32)(unsafe.Add(a, uint32(bl+bm<<3)+108))
	bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		i = base.F64_add(i, bB)
		goto e
	}
d:
	if base.F64_gt(h, float64(0)) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163031
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bC = Fn10390(m, l0, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn10300(m, b, l1, bC, float64(0), h, float64(0.5), float64(25))
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163032
	bD = Fn10390(m, l0, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bF = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163033
	Fn10300(m, b, l1, bD, base.F64_add(h, bF), bE, float64(0.5), float64(25))
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = bu
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn10719(m *base.Module, l0 int32) {
	a := m.M
	var D, T, b, U, h, i, c, j, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, E, k, ag, ah, ai, aj, d, ak, F, al, am, an, ao int32
	var ap, aq, ar, as, l, at, G, au, H, av, s, aw, ax, ay, t, u int32
	var I, az, aA, aB, v, aC, g, aD, w, J, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, x, n, aT, aU, aV, aW, e int32
	var aX, K, aY, aZ, a0, a1, a2, a3, a4, a5, o, a6, a7, a8, a9, L int32
	var ba, y, z, bb, N, bc, bd, O, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, A, p, bq, br, bs, q, bt, bu, bv, bw, f, bx int32
	var P, by, bz, bA, bB, bC, bD, bE, bF, r, bG, bH, bI, bJ, Q, bK int32
	var B, C, bL, R, bM, bN, S, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1 int32
	D = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 418488728420358
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97438
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97439
	j = Fn10721(m, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+112))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	af = base.I32_div_s(c-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
c:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97458
	if h == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97459
	n = Fn10722(m, h)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97461
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(aU+aV<<3)+224))
	e = m.T0[aW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97462
	if e == K {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97463
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+aZ<<3)+108))
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97464
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3+a4<<3)+104))
	o = m.T0[a5].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a7+a8<<3)+16))
	if uint32(a9+-5067) < 2 {
		y = o
		goto j
	}
	L = Fn25607(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	y = L
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97467
	z = Fn11798(m, y)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97469
	if z == 0 {
		goto b
	}
	bc = Fn2923(m, z, N)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 1 {
		goto k
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97470
	be = Fn11798(m, y)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	bj = base.I32_div_s(c-bi, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bh+bj))) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97463
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = *(*int32)(unsafe.Add(a, uint32(bl+bm<<3)+108))
	bo = m.T0[bn].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97471
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97473
	if p == A {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = *(*int32)(unsafe.Add(a, uint32(bq+br<<3)+132))
	q = m.T0[bs].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97475
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = *(*int32)(unsafe.Add(a, uint32(bu+bv<<3)+224))
	f = m.T0[bw].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97476
	if f == P {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97477
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = *(*int32)(unsafe.Add(a, uint32(by+bz<<3)+108))
	bB = m.T0[bA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97478
	bD = *(*int32)(unsafe.Add(a, _consts[2]))
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = *(*int32)(unsafe.Add(a, uint32(bD+bE<<3)+104))
	r = m.T0[bF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97480
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH+bI<<3)+16))
	if uint32(bJ+-5067) < 2 {
		B = r
		goto n
	}
	Q = Fn25607(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	B = Q
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97481
	C = Fn11798(m, B)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97483
	if C == 0 {
		goto b
	}
	bM = Fn2923(m, C, R)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM < 1 {
		goto o
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97484
	bO = Fn11798(m, B)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[7]))
	bS = *(*int32)(unsafe.Add(a, _consts[8]))
	bT = base.I32_div_s(c-bS, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bR+bT))) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bO
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97477
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bU
	bV = *(*int32)(unsafe.Add(a, _consts[2]))
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	bX = *(*int32)(unsafe.Add(a, uint32(bV+bW<<3)+108))
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto m
	}
l:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = b0
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97450
	goto b
g:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97442
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	k = Fn10721(m, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97444
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+224))
	d = m.T0[aj].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97445
	if d == F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97446
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+108))
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto c
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97447
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+104))
	l = m.T0[as].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97448
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	H = au << 3
	av = *(*int32)(unsafe.Add(a, uint32(G+H)+16))
	if 4294967287 < uint32(av+-6029) {
		t = l
		u = G
		I = H
		goto q
	}
	s = Fn25607(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	t = s
	u = ay
	I = ax << 3
q:
	az = *(*int32)(unsafe.Add(a, uint32(u+I)+16))
	switch az&-2 + -6024 {
	case 0, 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97450
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	aB = *(*int32)(unsafe.Add(a, uint32(u+aA<<3)+108))
	v = m.T0[aB].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97452
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == 0 {
		goto b
	}
	g = Fn11779(m, v)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if w == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97453
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97454
	J = Fn11798(m, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97455
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	aF = Fn2923(m, w, J)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if -1 < aF {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
f:
	aH = Fn11798(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	aM = base.I32_div_s(c-aL, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aK+aM))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97446
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO+aP<<3)+108))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto p
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 97457
	if g == 0 {
		goto b
	}
	goto f
	goto f
}
func Fn10995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, Z, b, aa, ab, ac, ad, ae, af, f, u, ag, E, c, ah, ai int32
	var o, aj, ak, al, v, am, p, an, w, ao, F, ap, G, aq, ar, as int32
	var at, d, au, h, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var e, aH, aI, aJ, x, H, i, I, aK, J, aL, aM, aN, aO, aP, aQ int32
	var aR, y, aS, aT, aU, aV, aW, aX, aY, aZ, a0, q, a1, a2, a3, j int32
	var a4, K, a5, k, a6, a7, r, a8, a9, ba, bb, L, bc, g, bd, be int32
	var N, bf, l, bg, bh, O, bi, P, bj, Q, bk, bl, bm, bn, n, bo int32
	var bp, bq, z, A, br, s, bs, bt, bu, R, bv, S, bw, bx, by, T int32
	var bz, bA, U, bB, bC, bD, bE, bF, bG, V, W, bH, B, bI, bJ, C int32
	var bK, bL, bM int32
	var D, X, Y int64
	_ = bC
	t = 0
	Z = m.G0
	b = Z - 48
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 368366460076039
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l1 == t {
		f = t
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+16))
	if ad&-2 == 1458 {
		f = l1
		goto c
	}
	ae = Fn25607(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = ae
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85768
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85769
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	u = Fn20799(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85771
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	c = Fn243(m, E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85772
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn11842(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85774
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+104))
	v = m.T0[al].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == 0 {
		goto b
	}
	p = Fn395(m, v, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85778
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	w = Fn405(m, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85780
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if w == 0 {
		goto b
	}
	F = Fn1709(m, w)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85781
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	if c == G {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85782
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aq == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar - F
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85783
	Fn11842(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85784
	d = Fn22911(m, 82653248)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85785
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	h = Fn10990(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85787
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	aw = Fn3474(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85788
	ay = Fn25510(m, 82571160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85789
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = Fn22907(m, ay, aA+1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = base.I32_div_s(d-aF, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aE+aG))) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85791
	e = Fn3477(m, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85792
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85793
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(aI < aJ) == 0 {
		goto k
	}
	x = 0
	H = -1
l:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85794
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	I = Fn3478(m, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85795
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85796
	J = H + 1
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aL <= J {
		goto m
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = base.I32_div_s(i-aO, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aN+aP))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32((i+15)&-4+x))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85793
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aQ < aR {
		x = x + 4
		H = J
		goto l
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85797
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aS + -1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85800
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if q == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+a2<<3)+108))
	j = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, q, f, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85801
	if j == K {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85802
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a5 == 0 {
		goto o
	}
	k = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85804
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if a6 == a7 {
		goto d
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85806
	r = Fn3603(m, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if r == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = *(*int32)(unsafe.Add(a, uint32(a9+ba<<3)+16))
	if uint32(bb+-4737) < 102 {
		g = r
		goto q
	}
	L = Fn25607(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	g = L
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85809
	bd = Fn11843(m, g, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85810
	N = Fn11841(m, g, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85811
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	l = Fn11840(m, g, f, N)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85812
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85813
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bh != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	X = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(k))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85814
	O = Fn10694(m, l)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85815
	B = O
f:
	bI = Fn8458(m, B)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	C = bI
g:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = bK
	m.G0 = b + 48
	return C
a:
	return 0
m:
	Fn22930(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as + F
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aT = Fn25510(m, 82571160)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn22907(m, aT, 8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	a0 = base.I32_div_s(d-aZ, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aY+a0))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV
	goto n
o:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 85833
	W = Fn10694(m, j)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85834
	B = W
	goto f
d:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(k))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85805
	bG = *(*int32)(unsafe.Add(a, _consts[121]))
	B = bG
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85804
	bE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if base.B2i32(bE == bF) == 0 {
		goto p
	}
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85816
	P = Fn10692(m, j)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85817
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	Q = Fn10692(m, l)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85818
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = *(*int32)(unsafe.Add(a, uint32(bl+bm<<3)+100))
	n = m.T0[bn].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, f, P, Q)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85819
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85820
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(bp == 0) == 0 {
		C = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85822
	bq = 0
	z = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if z == bq {
		goto b
	}
	A = Fn395(m, z, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85824
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if A == 0 {
		goto b
	}
	s = Fn405(m, A)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85825
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85826
	bt = Fn1709(m, s)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		C = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85827
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	R = Fn1709(m, s)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85828
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bw == S {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bx - R
t:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85829
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	Fn3645(m, T, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85830
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	U = Fn10990(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	bC = Fn3482(m, d, U)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto e
s:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by + R
	goto t
}
func Fn11156(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, W, b, X, C, h, Y, Z, aa, ab, i, ac, ad, ae, af, D int32
	var ag, ah, ai, aj, ak, E, al, am, r, an, ao, ap, aq, s, t, u int32
	var ar, v, as, F, at, au, av, aw, j, ax, G, ay, az, aA, aB, d int32
	var aC, H, k, aD, aE, aF, aG, I, l, aH, aI, aJ, aK, aL, J, aM int32
	var aN, aO, aP, c, aQ, n, K, aR, aS, aT, L, aU, aV, aW, aX, o int32
	var aY, w, aZ, N, a0, a1, a2, a3, a4, a5, f, a6, e, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, O, P, x, Q, y, bh, R, bi, S int32
	var T, bj, p, bk, U, bl, bm, bn, bo, g, bp, V, bq, br, bs, bt int32
	var bu, bv int32
	var z, bw, bx, by, bz, bA, A, q float64
	B = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 691511209492485
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == B {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+100))
	z = m.T0[aa].(func(*base.Module, int32, int32) float64)(m, h, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161006
	i = Fn22911(m, 83039216)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161007
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161008
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+184))
	D = m.T0[af].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161009
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	bw = Fn11149(m, l0, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161010
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = bw
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161011
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+192))
	E = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161013
	Fn11124(m, l0, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161014
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<3)+212))
	m.T0[ap].(func(*base.Module, int32, int32))(m, l1, r)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161015
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161016
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	u = Fn11116(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161018
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if u == 0 {
		goto b
	}
	v = Fn18004(m, u)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161019
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	if v == 0 {
		goto b
	}
	bx = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161020
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	F = Fn12062(m, bx)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161021
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<3)+192))
	j = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l1, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161022
	G = Fn12063(m, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161024
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	if j == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+192))
	d = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, j, G)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161026
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD+aE<<3)+100))
	by = m.T0[aF].(func(*base.Module, int32, int32) float64)(m, k, H)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161028
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+aI<<3)+104))
	bz = m.T0[aJ].(func(*base.Module, int32, int32) float64)(m, l, I)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161030
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	bA = Fn11152(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	J = Fn12063(m, base.F64_mul(base.F64_sub(base.F64_sub(base.F64_add(by, bz), z), bA), float64(0.5)))
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161032
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	if d == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(aN+aO<<3)+192))
	c = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto c
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161033
	aR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(aR != K) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161034
	aS = Fn11332(m, n, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = aS
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161043
	A = Fn11152(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161044
	e = Fn22911(m, 83119808)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161045
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn13868(m, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161046
	q = base.F64_mul(A, float64(0.5))
	Fn13873(m, e, q, float64(0))
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161047
	Fn13873(m, e, A, q)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161048
	Fn13873(m, e, q, A)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161049
	Fn13873(m, e, float64(0), q)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161051
	if f == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(bd+be<<3)+120))
	m.T0[bf].(func(*base.Module, int32, int32))(m, f, e)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = c
g:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bp == 0 {
		goto h
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161061
	if g == V {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(bq+br<<3)+216))
	m.T0[bs].(func(*base.Module, int32))(m, g)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
h:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = bu
	m.G0 = b + 64
	return
b:
	Fn22909(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161052
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 691008698318849
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	if x == O {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161053
	Q = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	y = Fn12457(m, Q, t)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161054
	R = Fn11118(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161055
	S = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	T = Fn22911(m, 83110744)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161057
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	if y == 0 {
		goto b
	}
	p = Fn12499(m, y, R, S, T)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161059
	if p == U {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = *(*int32)(unsafe.Add(a, uint32(bl+bm<<3)+148))
	m.T0[bn].(func(*base.Module, int32, int32))(m, p, d)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	g = d
	goto g
c:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161035
	L = Fn11115(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	if c == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV+aW<<3)+192))
	o = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161038
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	w = Fn11117(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161040
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if w == 0 {
		goto b
	}
	N = Fn12321(m, w)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161042
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	if o == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+a2<<3)+192))
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, o, N)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	f = a4
	goto f
}
func Fn11360(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, Z, b, aa, n, ab, ac, ad, d, ae, E, F, G, o, af, ag int32
	var ah, p, ai, aj, ak, H, al, am, an, c, ao, q, ap, aq, I, ar int32
	var as, at, i, j, au, r, av, aw, ax, s, ay, az, t, J, f, aA int32
	var g, aB, aC, aD, aE, aF, aG, aH, aI, K, aJ, aK, aL, u, aM, aN int32
	var aO, v, aP, aQ, aR, L, aS, aT, aU, w, aV, aW, N, aX, aY, aZ int32
	var a0, a1, O, a2, a3, a4, x, P, Q, R, a5, a6, a7, a8, a9, ba int32
	var S, T, U, y, bb, bc, bd, z, be, bf, bg, V, bh, k, bi, bj int32
	var bk, bl, bm, e, bn, A, bo, bp, l, bq, br, bs, h, B, bt, bu int32
	var C, bv, bw, bx, D, by, bz, W, bA, bB, bC, bD, bE, X, bF, bG int32
	var bH, bI, bJ int32
	Y = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	base.MemoryFill(m, b+20, Y, int32(44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95687
	n = Fn22911(m, 82510672)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95688
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	ac = Fn25510(m, 82509136)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = Fn22907(m, ac, 3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95689
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	o = Fn22911(m, 82509392)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95690
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	ag = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn413(m, o, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95691
	p = Fn22911(m, 82509392)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95692
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	aj = *(*int32)(unsafe.Add(a, _consts[125]))
	Fn413(m, p, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95693
	H = Fn11771(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95694
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	am = Fn25510(m, 82509136)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = Fn22907(m, am, 4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95695
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = Fn22911(m, 82509904)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95696
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	Fn419(m, q, E, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = 0
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	at = base.I32_div_s(c-as, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ar+at))) = uint8(I)
	i = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95697
	j = Fn22911(m, 82509648)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95698
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	r = Fn22911(m, 82509392)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	aw = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn413(m, r, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95700
	s = Fn22911(m, 82509904)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95701
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	Fn419(m, s, F, H)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95702
	f = Fn370(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95703
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	g = Fn22911(m, 82498072)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95704
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = base.I32_div_s(g-aE, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aD+aF))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95705
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if f != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95706
	Fn238(m, f, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95707
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn238(m, f, t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95708
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = base.I32_div_s(j-aK, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aJ+aL))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	u = 0
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = base.I32_div_s(c-aN, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aM+aO))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95709
	v = Fn22911(m, 82509392)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95710
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	aQ = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn413(m, v, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	L = 0
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = base.I32_div_s(c-aT, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aS+aU))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95711
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	w = Fn22911(m, 82509904)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95712
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Fn419(m, w, G, p)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	N = 0
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	aY = *(*int32)(unsafe.Add(a, _consts[8]))
	aZ = base.I32_div_s(c-aY, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aX+aZ))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95713
	a0 = Fn409(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	O = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[7]))
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	a4 = base.I32_div_s(d-a3, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a2+a4))) = uint8(O)
	x = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95714
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	a5 = Fn11361(m, R, Q, P)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	a9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ba = base.I32_div_s(d-a9, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a8+ba))) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95715
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	y = Fn22911(m, 82509392)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95716
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	bc = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn413(m, y, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95717
	z = Fn22911(m, 82509392)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95718
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	bf = *(*int32)(unsafe.Add(a, _consts[125]))
	Fn413(m, z, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95719
	V = Fn11771(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95720
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	k = Fn22911(m, 82509392)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95721
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	bj = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn413(m, k, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95722
	bl = Fn25510(m, 82509136)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = Fn22907(m, bl, 5)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95723
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	A = Fn22911(m, 82509904)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95724
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	Fn419(m, A, T, V)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	l = 0
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	bs = base.I32_div_s(e-br, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bq+bs))) = uint8(l)
	h = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95725
	B = Fn22911(m, 82509904)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95726
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	Fn419(m, B, S, y)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	C = 0
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	bw = *(*int32)(unsafe.Add(a, _consts[8]))
	bx = base.I32_div_s(e-bw, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bv+bx))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95727
	D = Fn22911(m, 82509904)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95728
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn419(m, D, U, z)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	W = 0
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	bC = base.I32_div_s(e-bB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bA+bC))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95729
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	bD = Fn409(m, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	X = 0
	bF = *(*int32)(unsafe.Add(a, _consts[7]))
	bG = *(*int32)(unsafe.Add(a, _consts[8]))
	bH = base.I32_div_s(d-bG, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(bF+bH))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95730
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Fn428(m, n, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = bJ
	m.G0 = b + 64
	return n
}
func Fn13149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var R, S, b, T, U, V, W, h, X, Y, Z, aa, y, ab, i, ac int32
	var j, ad, ae, af, ag, k, ah, ai, aj, ak, d, al, z, am, an, ao int32
	var ap, aq, q, r, l, ar, as, at, f, au, av, aw, ax, ay, az, aA int32
	var aB, aC, n, aD, aE, aF, aG, c, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, s, A, t, B, C, o, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, D, bW, bX, p int32
	var bY, bZ, b0, u, b1, v, b2, E, b3, b4, F, G, H, b5, b6 int32
	var w, I, J, K int64
	var b7, b8, L, x, g, b9, ca, cb, cc, cd, ce, cf, cg, N, O, P float64
	var Q float64
	_ = bX
	R = 0
	w = 0
	S = m.G0
	b = S - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 798120887713798
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l1 == R {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185828
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+208))
	h = m.T0[W].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185830
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+116))
	y = m.T0[aa].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185831
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn22907(m, 82492040, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185832
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = Fn22907(m, 82492552, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185833
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+208))
	k = m.T0[ag].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+224))
	d = m.T0[ak].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185836
	if d == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185837
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+108))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto d
	}
	q = (j + 15) & -4
	r = (i + 19) & -8
	l = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185838
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+104))
	f = m.T0[at].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185840
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(av+aw<<3)+100))
	b7 = m.T0[ax].(func(*base.Module, int32) float64)(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185841
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if az <= l {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_promote_f32(base.F32_demote_f64(b7))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185842
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB<<3)+104))
	n = m.T0[aC].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185844
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = *(*int32)(unsafe.Add(a, uint32(aE+aF<<3)+180))
	c = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185845
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185846
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(aI+aJ<<3)+104))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185847
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(aN+aO<<3)+108))
	b8 = m.T0[aP].(func(*base.Module, int32) float64)(m, f)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185848
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	L = base.F64_mul(b8, base.F64_convert_i32_s(aL))
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	x = base.F64_floor(L)
	if base.F64_ge(base.F64_sub(L, x), float64(0.5)) != 0 {
		goto f
	}
	g = x
g:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	K = base.I64_trunc_sat_f64_s(g)
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185849
	e = Fn22911(m, 83047504)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(aU+aV<<3)+108))
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185851
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ+a0<<3)+112))
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185852
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4+a5<<3)+128))
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185853
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	A = base.I32_wrap_i64(K)
	if s < A {
		goto j
	}
	t = s
k:
	B = 255
	if t < B {
		goto l
	}
	C = B
m:
	o = 255
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C & o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a7 & o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a2 & o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aX & o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185854
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185855
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bd <= l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a9<<16&16711680 | ba<<24 | bb<<8&65280 | bc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185837
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(bf+bg<<3)+108))
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		q = q + 4
		r = r + 8
		l = l + 1
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185856
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+bk<<3)+164))
	bo = m.T0[bn].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185857
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(bq+br<<3)+100))
	b9 = m.T0[bs].(func(*base.Module, int32) float64)(m, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185858
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(bu+bv<<3)+112))
	ca = m.T0[bw].(func(*base.Module, int32) float64)(m, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185859
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(by+bz<<3)+104))
	cb = m.T0[bA].(func(*base.Module, int32) float64)(m, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185860
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(bC+bD<<3)+132))
	cc = m.T0[bE].(func(*base.Module, int32) float64)(m, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	N = base.F64_add(l3, base.F64_mul(l5, cb))
	O = base.F64_add(l4, base.F64_mul(l6, cc))
	P = base.F64_add(l3, base.F64_mul(l5, b9))
	Q = base.F64_add(l4, base.F64_mul(l6, ca))
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185865
	D = *(*int32)(unsafe.Add(a, _consts[128]))
	if D&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = D | 1
	Fn13188(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185866
	bX = 0
	p = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+bZ<<3)+204))
	u = m.T0[b0].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185867
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185868
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185869
	if v < 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if b2 <= v {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32((p+15)&-4+v<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185871
	if l0 != 0 {
		goto q
	}
b:
	Fn22909(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	F = 2
	if E == F {
		goto r
	}
	G = 0
s:
	if E == 1 {
		goto t
	}
	H = G
u:
	Fn19242(m, l0, base.F64_promote_f32(base.F32_demote_f64(P)), base.F64_promote_f32(base.F32_demote_f64(Q)), base.F64_promote_f32(base.F32_demote_f64(N)), base.F64_promote_f32(base.F32_demote_f64(O)), i, j, H)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = b6
	m.G0 = b + 48
	return
c:
	Fn22930(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	if base.F64_gt(g, float64(0)) != 0 {
		goto v
	}
	I = int64(-9223372036854775807 - 1)
w:
	if base.F64_ne(g, g) != 0 {
		goto x
	}
	J = I
y:
	K = J
	goto i
f:
	g = base.F64_add(x, float64(1))
	goto g
v:
	I = 9223372036854775807
	goto w
x:
	J = 0
	goto y
j:
	t = A
	goto k
l:
	C = t
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185861
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(bG+bH<<3)+100))
	cd = m.T0[bI].(func(*base.Module, int32) float64)(m, l1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185862
	bK = *(*int32)(unsafe.Add(a, _consts[2]))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(bK+bL<<3)+112))
	ce = m.T0[bM].(func(*base.Module, int32) float64)(m, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185863
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO+bP<<3)+104))
	cf = m.T0[bQ].(func(*base.Module, int32) float64)(m, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185864
	bS = *(*int32)(unsafe.Add(a, _consts[2]))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bS+bT<<3)+132))
	cg = m.T0[bU].(func(*base.Module, int32) float64)(m, l1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	N = cf
	O = cg
	P = cd
	Q = ce
	goto o
r:
	G = F
	goto s
t:
	H = 1
	goto u
}
func Fn13299(m *base.Module, l0 int32) {
	a := m.M
	var ad, ae, b, af, p, ag, J, K, q, ah, L, N, r, f, ai, aj int32
	var ak, g, al, am, an, ao, h, ap, aq, ar, as, at, au, i, av, s int32
	var aw, ax, ay, O, j, az, aA, t, aB, aC, u, aD, v, aE, P, aF int32
	var aG, aH, aI, k, w, aJ, x, aK, aL, y, aM, Q, aN, l, aO, aP int32
	var z, aQ, aR, aS, aT, R, aU, S, aV, aW, A, aX, T, aY, n, aZ int32
	var a0, B, a1, a2, a3, a4, U, a5, V, a6, a7, C, o, a8, a9, ba int32
	var c, bb, bc, bd, be, bf, bg, bh, W, bi, bj, bk, X, D, bl, bm int32
	var bn, E, F, Y, bo, bp, Z, G, bq, br, bs, H, bt, aa, bu, bv int32
	var bw, I, bx, ab, by, bz, bA, bB, bC int32
	var ac, d, e float64
	_, _, _, _, _, _, _, _, _ = am, aq, at, aF, aS, a3, bc, be, bg
	ad = 0
	ae = m.G0
	b = ae - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 460832810991619
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == ad {
		goto b
	}
	ac = *(*float64)(unsafe.Add(a, uint32(p)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = base.F64_mul(ac, base.F64_convert_i32_s(ag))
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto d
	}
	q = base.I32_trunc_sat_f64_s(d)
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = base.F64_mul(ac, base.F64_convert_i32_s(ah))
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_s(e)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 107297
	f = Fn22911(m, 82569200)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107298
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1584(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107299
	ak = *(*int32)(unsafe.Add(a, _consts[130]))
	g = Fn1572(m, f, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107300
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107301
	am = Fn1626(m, g, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107302
	ao = *(*int32)(unsafe.Add(a, _consts[131]))
	h = Fn1572(m, g, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107303
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107304
	aq = Fn1626(m, h, r)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107305
	as = *(*int32)(unsafe.Add(a, _consts[132]))
	at = Fn1572(m, h, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107306
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn1573(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s == 0 {
		k = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107307
	aw = *(*int32)(unsafe.Add(a, _consts[133]))
	ax = Fn1714(m, aw, s)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		k = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107308
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	j = Fn22911(m, 82569200)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107309
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1584(m, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107310
	t = Fn1572(m, j, i)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if t == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[134]))
	u = Fn1572(m, t, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107314
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if u == 0 {
		goto b
	}
	v = Fn1572(m, u, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107316
	if v == P {
		goto b
	}
	aF = Fn1586(m, v, 59)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 107317
	aH = Fn1573(m, j)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	k = aH
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107318
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if w == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+20)))
	if aJ == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107320
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if x == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, _consts[135]))
	Fn13211(m, x, aK, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107321
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Q = Fn13210(m, l0, base.F64_convert_i32_s(aM))
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107322
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	l = Fn22911(m, 82569200)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn1584(m, l)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107324
	z = Fn1572(m, l, Q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107326
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	if z == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[136]))
	aS = Fn1572(m, z, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107327
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	R = Fn1573(m, l)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107329
	if y == S {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn13211(m, y, aV, R)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107330
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	T = Fn13210(m, l0, base.F64_convert_i32_s(aX))
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107331
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	n = Fn22911(m, 82569200)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107332
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn1584(m, n)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107333
	B = Fn1572(m, n, T)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107335
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if B == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[136]))
	a3 = Fn1572(m, B, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107336
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	U = Fn1573(m, n)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107338
	if A == V {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[138]))
	Fn13211(m, A, a6, U)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107339
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	o = Fn22911(m, 82569200)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107340
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1584(m, o)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107341
	ba = *(*int32)(unsafe.Add(a, _consts[139]))
	c = Fn1572(m, o, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107342
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107343
	bc = Fn1626(m, c, q)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107344
	be = Fn1586(m, c, 32)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107345
	bg = Fn1626(m, c, r)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107346
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = Fn1573(m, o)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107348
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	if C == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn13211(m, C, bj, W)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107350
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if D == X {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, _consts[141]))
	bm = *(*int32)(unsafe.Add(a, _consts[142]))
	Fn13211(m, D, bl, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107351
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if E == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107353
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	if F == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, _consts[143]))
	Fn13211(m, F, bo, Y)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107355
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	if G == Z {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, _consts[144]))
	br = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn13211(m, G, bq, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if H == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107356
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aa = Fn13210(m, l0, base.F64_convert_i32_s(bt))
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107357
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	bv = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn13211(m, H, bv, aa)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107358
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ab = Fn13210(m, l0, base.F64_convert_i32_s(bx))
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 107360
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	if I == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[138]))
	Fn13211(m, I, bz, ab)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
i:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = bB
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if base.F64_gt(d, float64(0)) != 0 {
		goto j
	}
	J = -2147483648
k:
	if base.F64_ne(d, d) != 0 {
		goto l
	}
	K = J
m:
	q = K
	goto e
j:
	J = 2147483647
	goto k
l:
	K = 0
	goto m
f:
	if base.F64_gt(e, float64(0)) != 0 {
		goto n
	}
	L = -2147483648
o:
	if base.F64_ne(e, e) != 0 {
		goto p
	}
	N = L
q:
	r = N
	goto g
n:
	L = 2147483647
	goto o
p:
	N = 0
	goto q
a:
	return
}
func Fn14714(m *base.Module, l0 int32) int32 {
	a := m.M
	var af, ag, b, ah, j, ai, aj, c, ak, l, al, am, z, an, f, ao int32
	var ap, aq, p, ar, O, as, at, au, av, aw, A, ax, ay, az, P, aA int32
	var aB, aC, k, aD, d, aE, aF, q, aG, B, aH, aI, Q, g, aJ, aK int32
	var aL, r, aM, aN, aO, aP, R, aQ, C, D, h, aR, aS, aT, s, t int32
	var aU, aV, aW, aX, aY, aZ, E, F, e, a0, G, a1, a2, H, a3, a4 int32
	var S, a5, T, U, u, a6, V, W, a7, a8, X, a9, ba, I, bb, bc int32
	var J, bd, i, be, bf, bg, n, v, bh, bi, bj, bk, bl, bm, K, L int32
	var w, bn, Y, bo, bp, bq, Z, br, aa, ab, ac, x, bs, bt, o, bu int32
	var bv, ad, bw, N, bx, by, bz, ae, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, y, bL, bM int32
	af = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	base.MemoryFill(m, b+24, af, int32(40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123505
	j = Fn22911(m, 83166472)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123506
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn14733(m, j, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123507
	c = Fn22911(m, 83166728)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123508
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = Fn22911(m, 83165960)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123509
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	Fn14734(m, l, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123510
	z = Fn14735(m, l)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if z == 0 {
		goto b
	}
	f = Fn3477(m, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123513
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123514
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(ap < aq) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123515
	p = Fn3478(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123517
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	O = 0
	if p == O {
		A = O
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	au = *(*int32)(unsafe.Add(a, uint32(as+at<<3)+16))
	if 4294967293 < uint32(au+-6217) {
		A = p
		goto f
	}
	av = Fn25607(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = av
f:
	Fn14736(m, l, A, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123514
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ay < az {
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123518
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Fn14737(m, c, j, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123519
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aB = Fn14738(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		y = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123520
	k = Fn22911(m, 83166728)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123521
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	d = Fn22911(m, 83165960)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123522
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn14734(m, d, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123523
	q = Fn14735(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123524
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	B = Fn22911(m, 83166216)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123525
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	Fn3706(m, q, B)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123527
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	if q == Q {
		goto b
	}
	g = Fn3477(m, q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123528
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123529
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(aK < aL) == 0 {
		goto g
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123530
	r = Fn3478(m, g)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123531
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	if r != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123532
b:
	Fn22909(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = bL
	m.G0 = b + 64
	return y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123558
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	Fn14737(m, k, j, ae)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 123559
	bB = Fn14738(m, k)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123560
	bD = Fn14738(m, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bB != bD {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bF < bG {
		goto d
	}
	y = c
	goto c
r:
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = *(*int32)(unsafe.Add(a, uint32(aN+aO<<3)+16))
	if uint32(aP+-6217) < 4294967294 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123532
	C = r
u:
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123534
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	if D == 0 {
		goto b
	}
	h = Fn3477(m, D)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123535
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123536
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(aS < aT) == 0 {
		goto h
	}
	s = 2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123537
	t = Fn3478(m, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123538
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	if t != 0 {
		goto w
	}
	E = 0
i:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123540
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	if F == 0 {
		goto b
	}
	e = Fn14739(m, F, E)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if e == 0 {
		o = s
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G+a1<<3)+16))
	if a2&-2 != 6042 {
		I = G
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123542
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(G+a3<<3)+16))
	if a4&-2 == 6042 {
		T = e
		goto x
	}
	S = Fn25607(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	T = S
x:
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123544
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	if H == 0 {
		goto b
	}
	u = Fn3383(m, H, U)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123545
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	if u == V {
		I = W
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(W+a7<<3)+16))
	if a8&-2 == 738 {
		ad = u
		goto l
	}
	X = Fn25607(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if X != 0 {
		ad = X
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	I = ba
k:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123546
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(I+bb<<3)+100))
	J = m.T0[bc].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123548
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if J == 0 {
		goto b
	}
	i = Fn3477(m, J)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123549
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123550
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(bf < bg) == 0 {
		o = s
		goto j
	}
	n = s
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123551
	v = Fn3478(m, i)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123552
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	if v != 0 {
		goto z
	}
	K = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123554
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if L == 0 {
		goto b
	}
	w = Fn3383(m, L, K)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123555
	if w == Y {
		x = n
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	bq = *(*int32)(unsafe.Add(a, uint32(bo+bp<<3)+16))
	if bq&-2 == 738 {
		aa = w
		goto A
	}
	Z = Fn25607(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if Z == 0 {
		x = n
		goto n
	}
	aa = Z
A:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123556
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if n < ab {
		goto B
	}
	ac = ab
C:
	x = ac
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123550
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bs < bt {
		n = x
		goto y
	}
	o = x
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123536
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(bu < bv) == 0 {
		goto D
	}
	s = o
	goto v
t:
	R = Fn25607(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123532
	if R == 0 {
		goto b
	}
	C = R
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123557
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Fn14736(m, d, C, N)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123529
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if by < bz {
		goto q
	}
	goto g
h:
	N = 0
	goto e
D:
	if o != 2147483647 {
		N = o
		goto e
	}
	goto h
E:
	bw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	N = bw
	goto e
w:
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV+aW<<3)+16))
	if 4294967293 < uint32(aX+-6041) {
		E = t
		goto i
	}
	aY = Fn25607(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	E = aY
	goto i
l:
	goto E
z:
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	bk = *(*int32)(unsafe.Add(a, uint32(bi+bj<<3)+16))
	if 4294967293 < uint32(bk+-6041) {
		K = v
		goto m
	}
	bl = Fn25607(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	K = bl
	goto m
B:
	ac = n
	goto C
d:
	y = k
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123561
	bH = Fn14738(m, k)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123562
	bJ = Fn14738(m, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ <= bH {
		y = c
		goto c
	}
	goto d
	goto d
}
func Fn16152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var al, am, b, an, J, ao, ap, K, t, aq, L, ar, as, at, au, av int32
	var g, u, aw, ax, ay, az, aA, aB, h, v, aC, C, aD, aE, aF, aG int32
	var aH, e, w, aI, aJ, aK, aL, aM, aN, d, N, O, P, aO, j, aP int32
	var Q, R, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, D, a0, E, S int32
	var F, T, l, a1, x, a2, n, a3, y, a4, o, p, a5, a6, z, a7 int32
	var a8, a9, ba, bb, A, B, bc, U, V, bd, be, W, X, bf, bg, Y int32
	var Z, bh, bi, bj, bk, bl, aa, ab, bm, bn int32
	var G, H, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, c, f, by, bz float64
	var ac, ad, i, ae, af, k, ag, bA, bB, q, ah, ai, r, aj, ak, I float64
	var bC, s, bD, bE, bF, bG, bH float64
	al = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	base.MemoryFill(m, b+16, al, int32(48))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181607
	J = *(*int32)(unsafe.Add(a, _consts[146]))
	if J&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = J | 1
	Fn16080(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181608
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l0 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap != 4 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181609
	K = 0
	t = Fn3618(m, l0, K)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181610
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	L = 0
	if t == L {
		g = L
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+16))
	if uint32(at+-4653) < 2 {
		g = t
		goto i
	}
	au = Fn25607(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = au
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181611
	u = Fn3618(m, l0, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181612
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == 0 {
		h = K
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+16))
	if uint32(az+-4653) < 2 {
		h = u
		goto j
	}
	aA = Fn25607(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	h = aA
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181613
	v = Fn3618(m, l0, 2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181614
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	C = 0
	if v == C {
		e = C
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD+aE<<3)+16))
	if uint32(aF+-4653) < 2 {
		e = v
		goto k
	}
	aG = Fn25607(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = aG
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181615
	w = Fn3618(m, l0, 3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181616
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if w == 0 {
		d = C
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<3)+16))
	if uint32(aL+-4653) < 2 {
		d = w
		goto l
	}
	aM = Fn25607(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aM
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181617
	if g == 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181618
	if h == 0 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(h)+8))
	N = base.F64_ne(G, H)
	if N != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181619
	if e == 0 {
		goto b
	}
	bo = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181620
	if d == 0 {
		goto b
	}
	bp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(bo, bp) != 0 {
		goto c
	}
	bq = *(*float64)(unsafe.Add(a, uint32(h)+16))
	br = *(*float64)(unsafe.Add(a, uint32(g)+16))
	bs = *(*float64)(unsafe.Add(a, uint32(d)+16))
	bt = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_le(base.F64_mul(base.F64_sub(bq, br), base.F64_sub(bs, bt)), float64(0)) == 0 {
		goto m
	}
c:
	ab = l0
t:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = bm
	m.G0 = b + 64
	return ab
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 181623
	if l1 == O {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181624
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	P = Fn16199(m, l1, float64(0), float64(4))
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181625
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	j = base.F64_eq(G, H)
	c = Fn16158(m, P, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181626
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if l2 == Q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	R = Fn16199(m, l2, float64(0), float64(4))
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181628
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	f = Fn16158(m, R, j)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181629
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	by = Fn16158(m, d, j)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181630
	bz = Fn16158(m, g, j)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if base.F64_lt(base.F64_mul(base.F64_sub(f, c), base.F64_sub(by, bz)), float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(c, c) != 0 {
		ad = c
		goto n
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	i = f
u:
	if base.F64_ne(c, c) != 0 {
		af = c
		goto o
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto f
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto f
	}
	k = f
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181631
	ag = Fn16158(m, h, j)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181632
	bA = Fn16158(m, g, j)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181633
	bB = Fn16158(m, d, j)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = base.F64_mul(base.F64_add(bA, bB), float64(0.5))
	if base.F64_ne(k, k) != 0 {
		ai = k
		goto p
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto g
	}
	if base.F64_ne(q, float64(0)) != 0 {
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), q), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto g
	}
	r = q
w:
	if base.F64_ne(i, i) != 0 {
		ak = i
		goto q
	}
	if base.F64_ne(base.F64_div(float64(1), i), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto h
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto h
	}
	if base.F64_ne(r, float64(0)) != 0 {
		goto h
	}
	I = r
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181634
	bC = Fn16159(m, l0, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181635
	aY = Fn16160(m, l0, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181636
	D = Fn22907(m, 82492040, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	E = (D + 19) & -8
	*(*float64)(unsafe.Add(a, uint32(E)+8)) = base.F64_mul(base.F64_add(ag, I), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(E))) = I
	S = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if S < 1 {
		goto c
	}
	F = E
	T = S
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181637
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	s = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(base.F64_sub(s, ag)), float64(1)) != 0 {
		goto c
	}
	if N != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181638
	l = Fn22911(m, 83102656)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181642
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	x = Fn22911(m, 83102656)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181643
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = bE
	o = l
	p = x
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181646
	a5 = Fn25510(m, 83102656)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	z = Fn22907(m, a5, 4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	bb = base.I32_div_s(z-ba, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a9+bb))) = uint8(a8)
	A = (z + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181647
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	B = Fn3469(m, z)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181648
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	bd = Fn16146(m, g, o, l3, V, U, float64(4))
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181649
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	bf = Fn16146(m, o, p, l3, X, W, float64(4))
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181650
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	bh = Fn16146(m, p, d, l3, Z, Y, float64(4))
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181651
	bH = Fn16159(m, B, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if base.F64_le(bH, bC) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181652
	bk = Fn16160(m, B, l4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk <= aY {
		ab = B
		goto t
	}
d:
	aa = T + -1
	if aa != 0 {
		F = F + 8
		T = aa
		goto y
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181621
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181622
	if d == 0 {
		goto b
	}
	bu = *(*float64)(unsafe.Add(a, uint32(e)+16))
	bv = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_ne(bu, bv) != 0 {
		goto c
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_le(base.F64_mul(base.F64_sub(H, G), base.F64_sub(bw, bx)), float64(0)) != 0 {
		goto c
	}
	goto m
n:
	i = ad
	goto u
e:
	if base.F64_le(c, f) != 0 {
		goto B
	}
	ac = f
C:
	ad = ac
	goto n
B:
	ac = c
	goto C
o:
	k = af
	goto v
f:
	if base.F64_ge(c, f) != 0 {
		goto D
	}
	ae = f
E:
	af = ae
	goto o
D:
	ae = c
	goto E
p:
	r = ai
	goto w
g:
	if base.F64_le(k, q) != 0 {
		goto F
	}
	ah = q
G:
	ai = ah
	goto p
F:
	ah = k
	goto G
q:
	I = ak
	goto x
h:
	if base.F64_ge(i, r) != 0 {
		goto H
	}
	aj = r
I:
	ak = aj
	goto q
H:
	aj = i
	goto I
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181640
	n = Fn22911(m, 83102656)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181641
	bF = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = bF
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	y = Fn22911(m, 83102656)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181645
	bG = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = bG
	*(*float64)(unsafe.Add(a, uint32(y)+8)) = s
	o = n
	p = y
	goto A
}
func Fn20457(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, ac, b, ad, p, q, e, ae, af, ag, c, ah, h, ai, aj, r int32
	var s, i, ak, al, am, an, ao, ap, t, aq, ar, P, u, as, v, j int32
	var at, au, av, aw, ax, ay, az, w, aA, aB, x, f, aC, aD, Q, aE int32
	var aF, aG, aH, aI, aJ, aK, y, aL, aM, z, aN, aO, k, R, aP, aQ int32
	var aR, aS, S, A, aT, aU, B, aV, l, C, aW, d, aX, aY, aZ, a0 int32
	var a1, a2, D, a3, T, a4, a5, a6, n, a7, a8, a9, U, ba, g, bb int32
	var V, E, bc, W, bd, be, bf, bg, X, bh, bi, bj, F, bk, bl, Y int32
	var Z, G, bm, aa, bn, bo, H, bp, bq, I, br, bs, ab, o, bt, bu int32
	var bv, bw, J, K, bx, L, by, bz, N, bA, bB, bC, bD int32
	_, _, _, _, _, _, _ = aq, aL, aN, aT, bk, bp, br
	O = 0
	ac = m.G0
	b = ac - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 76540612182020
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if p == O {
		goto b
	}
	q = p
	e = 0
j:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+136))
	c = m.T0[ag].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17823
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ai == aj {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17825
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if r == 0 {
		goto b
	}
	i = Fn3608(m, r)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17826
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i != 0 {
		goto l
	}
	t = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17828
	if s == 0 {
		goto b
	}
	aq = Fn3413(m, s, t)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17829
	u = Fn22911(m, 83355544)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17831
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if v == 0 {
		goto b
	}
	j = Fn3608(m, v)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17833
	au = *(*int32)(unsafe.Add(a, _consts[147]))
	if j == 0 {
		w = P
		goto f
	}
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(av+aw<<3)+16))
	if uint32(ax+-1403) < 2 {
		w = j
		goto f
	}
	ay = Fn25607(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	w = ay
f:
	Fn19355(m, u, au, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17834
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, u)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17872
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	N = Fn22911(m, 83355544)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17873
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	bB = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn19355(m, N, bB, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17874
	Fn22925(m, N)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = bz
	m.G0 = b + 32
	return c
b:
	Fn22909(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17836
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	if x == 0 {
		goto b
	}
	f = Fn19478(m, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aD == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17837
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Q = Fn19315(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17838
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if aF&1 != 0 {
		goto o
	}
	Fn19339(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
o:
	aH = *(*int32)(unsafe.Add(a, _consts[150]))
	if Q == aH {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17839
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aI = Fn19315(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[151]))
	if aI != aK {
		k = e
		goto c
	}
	if e == 0 {
		goto q
	}
	k = e + -1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	J = 17845
	K = k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	Fn20398(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17821
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if L != 0 {
		q = L
		e = K
		goto j
	}
	goto n
a:
	return 0
l:
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+16))
	if uint32(an+-1403) < 2 {
		t = i
		goto e
	}
	ao = Fn25607(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = ao
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17846
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	R = Fn19315(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17847
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if aQ&1 != 0 {
		goto r
	}
	Fn19339(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
r:
	aS = *(*int32)(unsafe.Add(a, _consts[150]))
	if R != aS {
		goto s
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17849
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if A == S {
		goto b
	}
	aT = Fn3413(m, A, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17851
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	if B == 0 {
		goto b
	}
	Fn3602(m, B, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17852
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	C = Fn19197(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17853
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	d = Fn22911(m, 83363384)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17854
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn19363(m, d, C)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17855
	Fn19379(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17856
	a0 = *(*int32)(unsafe.Add(a, _consts[152]))
	Fn19382(m, d, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17857
	Fn19379(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17858
	D = Fn19370(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	T = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	a6 = base.I32_div_s(d-a5, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a4+a6))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == T {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a7+a8<<3)+104))
	U = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17861
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	g = Fn22911(m, 83364168)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17862
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	E = Fn19470(m, g, C, V, l)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17864
	if E == W {
		goto b
	}
	bd = Fn20092(m, E)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto t
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bf)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17866
	if l == 0 {
		goto b
	}
	Fn19475(m, l, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	J = 17868
	K = e
	goto h
p:
	k = e + 1
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17841
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if y == 0 {
		goto b
	}
	aL = Fn19481(m, y)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17843
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if z == 0 {
		goto b
	}
	aN = Fn3605(m, z)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = 0
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17869
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bh = Fn19315(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[151]))
	if bh != bj {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17871
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if F == 0 {
		goto b
	}
	bk = Fn3413(m, F, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17875
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	G = Fn19470(m, f, c, Z, Y)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17877
	if G == aa {
		goto b
	}
	bn = Fn20092(m, G)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17879
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	if H == 0 {
		goto b
	}
	bp = Fn19481(m, H)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17881
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	if I == 0 {
		goto b
	}
	br = Fn3605(m, I)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	J = 17885
	K = e
	goto h
u:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17883
	if o == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(bt+bu<<3)+108))
	m.T0[bv].(func(*base.Module, int32, int32, int32))(m, o, ab, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn20943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, al, b, I, v, am, w, an, e, ao, ap, aq, ar, J, as, at int32
	var K, au, av, aw, ax, c, ay, az, aA, x, aB, n, aC, aD, o, L int32
	var N, aE, aF, y, i, j, f, aG, O, k, aH, p, aI, aJ, P, z int32
	var q, aK, aL, aM, aN, Q, aO, R, A, g, aP, S, aQ, aR, aS, T int32
	var aT, aU, aV, aW, B, aX, C, aY, r, aZ, U, a0, a1, a2, a3, a4 int32
	var V, a5, a6, a7, a8, a9, D, s, ba, bb, bc, bd, W, be, X, bf int32
	var bg, E, t, bh, bi, bj, bk, Y, bl, Z, bm, bn, bo, bp, bq, br int32
	var bs, aa, bt, bu, F, ab, bv, bw, bx, by, ac, bz, bA, bB, ad, bC int32
	var bD int32
	var ae int64
	var bE, bF, af, bG, bH, h, l, ag, ah, G, d, u, ai, aj, ak, bI float64
	H = 0
	al = m.G0
	b = al - 48
	m.G0 = b
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 772802055503878
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if v == H {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if am == 0 {
		ad = I
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179933
	w = Fn20866(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179935
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if w == 0 {
		goto b
	}
	e = Fn12079(m, w, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179936
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179937
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+184))
	J = m.T0[ar].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179938
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	bE = Fn20934(m, l0, J)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179939
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = Fn12062(m, bE)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179940
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(av+aw<<3)+192))
	c = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, e, K)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179941
	Fn20944(m, l0, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aA == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179942
	x = Fn20945(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	n = Fn20937(m, l0, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179944
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179945
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aD <= 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32((n+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179946
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if o == 0 {
		goto b
	}
	bF = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179947
	af = *(*float64)(unsafe.Add(a, uint32(o)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	if x == L {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179948
	bG = *(*float64)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	N = Fn13861(m, base.F64_sub(bG, af))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179949
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	Fn20871(m, b, c, bF, af, N)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179950
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if y == 0 {
		goto b
	}
	i = y
	j = 0
k:
	f = j + 1
	aG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f < aG {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = i
	k = 0
m:
	aH = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if aH <= k {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179968
	p = Fn20937(m, l0, k)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179969
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179970
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aJ <= 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32((p+15)&-4)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179972
	if z == 0 {
		goto b
	}
	q = Fn3618(m, z, k)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179974
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if q == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = *(*int32)(unsafe.Add(a, uint32(aL+aM<<3)+16))
	if uint32(aN+-6721) < 2 {
		R = q
		goto o
	}
	Q = Fn25607(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	R = Q
o:
	A = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if A == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179975
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	g = Fn20867(m, l0, A)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179976
	if c == S {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179977
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR<<3)+184))
	T = m.T0[aS].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179978
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179979
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(aU+aV<<3)+152))
	B = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179980
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	C = Fn12025(m, P)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179981
	r = Fn22911(m, 83039216)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179982
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if B == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179983
	bH = *(*float64)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = base.F64_neg(bH)
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = float64(2)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179985
	if C == 0 {
		goto b
	}
	U = Fn12026(m, C, r)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179986
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2+a3<<3)+192))
	V = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179987
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+a7<<3)+148))
	m.T0[a8].(func(*base.Module, int32, int32))(m, g, V)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179967
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if D != 0 {
		O = D
		k = k + 1
		goto m
	}
b:
	Fn22909(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn22930(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 48
	return
a:
	return
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179988
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ab = Fn12062(m, float64(-5))
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179990
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	if c == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	by = *(*int32)(unsafe.Add(a, uint32(bw+bx<<3)+192))
	ac = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179991
	Fn20862(m, l0, ac)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = bB
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179951
	s = Fn3618(m, i, j)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179954
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if s == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	bd = *(*int32)(unsafe.Add(a, uint32(bb+bc<<3)+16))
	if uint32(bd+-6721) < 2 {
		X = s
		goto q
	}
	W = Fn25607(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	X = W
q:
	bf = Fn20480(m, X)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179956
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	if E == 0 {
		goto b
	}
	t = Fn3618(m, E, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179959
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if t == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = *(*int32)(unsafe.Add(a, uint32(bi+bj<<3)+16))
	if uint32(bk+-6721) < 2 {
		Z = t
		goto r
	}
	Y = Fn25607(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	Z = Y
r:
	bm = Fn20480(m, Z)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179960
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn20939(m, l0, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179961
	l = Fn20939(m, l0, j)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if base.F64_ne(h, h) != 0 {
		ah = h
		goto h
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), l), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	G = l
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179962
	d = Fn20940(m, l0, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179963
	u = Fn20940(m, l0, j)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		aj = d
		goto i
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(u, float64(0)) != 0 {
		goto d
	}
	ak = u
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179964
	bI = Fn20938(m, l0, f)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179965
	aa = Fn13861(m, base.F64_sub(ak, G))
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	Fn20871(m, b, c, bI, G, aa)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179950
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	if F != 0 {
		i = F
		j = f
		goto k
	}
	goto b
h:
	G = ah
	goto s
c:
	if base.F64_le(h, l) != 0 {
		goto u
	}
	ag = l
v:
	ah = ag
	goto h
u:
	ag = h
	goto v
i:
	ak = aj
	goto t
d:
	if base.F64_ge(d, u) != 0 {
		goto w
	}
	ai = u
x:
	aj = ai
	goto i
w:
	ai = d
	goto x
}
func Fn21059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, Q, b, R, c, d, S, T, U, V, y, W, X, f, o, Y int32
	var Z, z, aa, ab, ac, A, ad, ae, g, p, af, ag, B, ah, ai, aj int32
	var C, ak, al, h, q, am, an, D, ao, ap, aq, E, ar, as, i, r int32
	var at, au, F, av, aw, ax, G, ay, az, j, s, aA, aB, H, aC, aD int32
	var aE, I, aF, aG, k, t, aH, aI, J, aJ, aK, aL, K, aM, aN, l int32
	var u, aO, aP, L, N, aQ, aR, n, O, v, aS, aT, P, w, aU, aV int32
	var aW, e, aX, aY, aZ, a0, a1 int32
	x = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183793
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l1 == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183794
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183795
	d = Fn1741(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 3382 < d {
		goto f
	}
	if d == 3201 {
		goto g
	}
	if d == 3246 {
		goto h
	}
	if d != 3276 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183798
	T = *(*int32)(unsafe.Add(a, _consts[153]))
	U = Fn1714(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183811
	y = *(*int32)(unsafe.Add(a, _consts[154]))
	if y&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = y | 1
	Fn21060(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183812
	X = 0
	f = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l0 == X {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183813
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183814
	if o < 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y <= o {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+o<<2)))
	z = Z + -1
	if 7 <= uint32(z) {
		goto c
	}
	e = z<<2 + 68765724
e:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aZ
	m.G0 = b + 32
	return aY
d:
	Fn22930(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183831
	N = *(*int32)(unsafe.Add(a, _consts[154]))
	if N&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = N | 1
	Fn21060(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183832
	aR = 0
	n = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l0 == aR {
		goto b
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183833
	if n == O {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183834
	if v < 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aS <= v {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32((n+15)&-4+v<<2)))
	P = aT + -1
	if uint32(P) < 7 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183835
	w = Fn22911(m, 82573472)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183836
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	Fn1610(m, w)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183837
	Fn22925(m, w)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = D<<2 + 68765836
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183801
	aJ = *(*int32)(unsafe.Add(a, _consts[156]))
	aK = Fn1714(m, c, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183823
	K = *(*int32)(unsafe.Add(a, _consts[154]))
	if K&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = K | 1
	Fn21060(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183824
	aN = 0
	l = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l0 == aN {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183825
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183826
	if u < 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aO <= u {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32((l+15)&-4+u<<2)))
	L = aP + -1
	if 7 <= uint32(L) {
		goto c
	}
	e = L<<2 + 68765808
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183799
	aC = *(*int32)(unsafe.Add(a, _consts[157]))
	aD = Fn1714(m, c, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183815
	I = *(*int32)(unsafe.Add(a, _consts[154]))
	if I&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = I | 1
	Fn21060(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183816
	aG = 0
	k = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if l0 == aG {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183817
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if k == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183818
	if t < 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aH <= t {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32((k+15)&-4+t<<2)))
	J = aI + -1
	if 7 <= uint32(J) {
		goto c
	}
	e = J<<2 + 68765752
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183797
	av = *(*int32)(unsafe.Add(a, _consts[158]))
	aw = Fn1714(m, c, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183807
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	if G&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = G | 1
	Fn21060(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183808
	az = 0
	j = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if l0 == az {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183809
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183810
	if s < 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aA <= s {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32((j+15)&-4+s<<2)))
	H = aB + -1
	if 7 <= uint32(H) {
		goto c
	}
	e = H<<2 + 68765696
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183796
	ao = *(*int32)(unsafe.Add(a, _consts[159]))
	ap = Fn1714(m, c, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183803
	E = *(*int32)(unsafe.Add(a, _consts[154]))
	if E&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = E | 1
	Fn21060(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183804
	as = 0
	i = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if l0 == as {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183805
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183806
	if r < 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at <= r {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32((i+15)&-4+r<<2)))
	F = au + -1
	if 7 <= uint32(F) {
		goto c
	}
	e = F<<2 + 68765668
	goto e
f:
	if 3650 < d {
		goto s
	}
	if d == 3383 {
		goto o
	}
	if d != 3428 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183800
	aa = *(*int32)(unsafe.Add(a, _consts[160]))
	ab = Fn1714(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183819
	A = *(*int32)(unsafe.Add(a, _consts[154]))
	if A&1 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = A | 1
	Fn21060(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183820
	ae = 0
	g = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l0 == ae {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183821
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183822
	if p < 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if af <= p {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+p<<2)))
	B = ag + -1
	if 7 <= uint32(B) {
		goto c
	}
	e = B<<2 + 68765780
	goto e
a:
	return 0
s:
	if d == 3651 {
		goto m
	}
	if d != 3886 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183802
	ah = *(*int32)(unsafe.Add(a, _consts[161]))
	ai = Fn1714(m, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183827
	C = *(*int32)(unsafe.Add(a, _consts[154]))
	if C&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = C | 1
	Fn21060(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183828
	al = 0
	h = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l0 == al {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183829
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if h == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183830
	if q < 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am <= q {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32((h+15)&-4+q<<2)))
	D = an + -1
	if uint32(D) < 7 {
		goto l
	}
	goto c
k:
	e = P<<2 + 68765864
	goto e
}
func Fn21061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, Q, b, R, c, d, S, T, U, V, y, W, X, f, o, Y int32
	var Z, z, aa, ab, ac, A, ad, ae, g, p, af, ag, B, ah, ai, aj int32
	var C, ak, al, h, q, am, an, D, ao, ap, aq, E, ar, as, i, r int32
	var at, au, F, av, aw, ax, G, ay, az, j, s, aA, aB, H, aC, aD int32
	var aE, I, aF, aG, k, t, aH, aI, J, aJ, aK, aL, K, aM, aN, l int32
	var u, aO, aP, L, N, aQ, aR, n, O, v, aS, aT, P, w, aU, aV int32
	var aW, e, aX, aY, aZ, a0, a1 int32
	x = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183838
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l1 == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183839
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183840
	d = Fn1741(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 3382 < d {
		goto f
	}
	if d == 3201 {
		goto g
	}
	if d == 3246 {
		goto h
	}
	if d != 3276 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183843
	T = *(*int32)(unsafe.Add(a, _consts[153]))
	U = Fn1714(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183856
	y = *(*int32)(unsafe.Add(a, _consts[154]))
	if y&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = y | 1
	Fn21060(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183857
	X = 0
	f = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l0 == X {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183858
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183859
	if o < 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y <= o {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+o<<2)))
	z = Z + -1
	if 7 <= uint32(z) {
		goto c
	}
	e = z<<2 + 68765948
e:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aZ
	m.G0 = b + 32
	return aY
d:
	Fn22930(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183876
	N = *(*int32)(unsafe.Add(a, _consts[154]))
	if N&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = N | 1
	Fn21060(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183877
	aR = 0
	n = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l0 == aR {
		goto b
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183878
	if n == O {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183879
	if v < 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aS <= v {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32((n+15)&-4+v<<2)))
	P = aT + -1
	if uint32(P) < 7 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183880
	w = Fn22911(m, 82573472)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183881
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	Fn1610(m, w)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183882
	Fn22925(m, w)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = D<<2 + 68766060
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183846
	aJ = *(*int32)(unsafe.Add(a, _consts[156]))
	aK = Fn1714(m, c, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183868
	K = *(*int32)(unsafe.Add(a, _consts[154]))
	if K&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = K | 1
	Fn21060(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183869
	aN = 0
	l = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l0 == aN {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183870
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183871
	if u < 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aO <= u {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32((l+15)&-4+u<<2)))
	L = aP + -1
	if 7 <= uint32(L) {
		goto c
	}
	e = L<<2 + 68766032
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183844
	aC = *(*int32)(unsafe.Add(a, _consts[157]))
	aD = Fn1714(m, c, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183860
	I = *(*int32)(unsafe.Add(a, _consts[154]))
	if I&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = I | 1
	Fn21060(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183861
	aG = 0
	k = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if l0 == aG {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183862
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if k == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183863
	if t < 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aH <= t {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32((k+15)&-4+t<<2)))
	J = aI + -1
	if 7 <= uint32(J) {
		goto c
	}
	e = J<<2 + 68765976
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183842
	av = *(*int32)(unsafe.Add(a, _consts[158]))
	aw = Fn1714(m, c, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183852
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	if G&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = G | 1
	Fn21060(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183853
	az = 0
	j = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if l0 == az {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183854
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183855
	if s < 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aA <= s {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32((j+15)&-4+s<<2)))
	H = aB + -1
	if 7 <= uint32(H) {
		goto c
	}
	e = H<<2 + 68765920
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183841
	ao = *(*int32)(unsafe.Add(a, _consts[159]))
	ap = Fn1714(m, c, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183848
	E = *(*int32)(unsafe.Add(a, _consts[154]))
	if E&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = E | 1
	Fn21060(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183849
	as = 0
	i = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if l0 == as {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183850
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183851
	if r < 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at <= r {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32((i+15)&-4+r<<2)))
	F = au + -1
	if 7 <= uint32(F) {
		goto c
	}
	e = F<<2 + 68765892
	goto e
f:
	if 3650 < d {
		goto s
	}
	if d == 3383 {
		goto o
	}
	if d != 3428 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183845
	aa = *(*int32)(unsafe.Add(a, _consts[160]))
	ab = Fn1714(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183864
	A = *(*int32)(unsafe.Add(a, _consts[154]))
	if A&1 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = A | 1
	Fn21060(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183865
	ae = 0
	g = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l0 == ae {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183866
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183867
	if p < 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if af <= p {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+p<<2)))
	B = ag + -1
	if 7 <= uint32(B) {
		goto c
	}
	e = B<<2 + 68766004
	goto e
a:
	return 0
s:
	if d == 3651 {
		goto m
	}
	if d != 3886 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183847
	ah = *(*int32)(unsafe.Add(a, _consts[161]))
	ai = Fn1714(m, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183872
	C = *(*int32)(unsafe.Add(a, _consts[154]))
	if C&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = C | 1
	Fn21060(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183873
	al = 0
	h = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l0 == al {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183874
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if h == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183875
	if q < 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am <= q {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32((h+15)&-4+q<<2)))
	D = an + -1
	if uint32(D) < 7 {
		goto l
	}
	goto c
k:
	e = P<<2 + 68766088
	goto e
}
func Fn21062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, Q, b, R, c, d, S, T, U, V, y, W, X, f, o, Y int32
	var Z, z, aa, ab, ac, A, ad, ae, g, p, af, ag, B, ah, ai, aj int32
	var C, ak, al, h, q, am, an, D, ao, ap, aq, E, ar, as, i, r int32
	var at, au, F, av, aw, ax, G, ay, az, j, s, aA, aB, H, aC, aD int32
	var aE, I, aF, aG, k, t, aH, aI, J, aJ, aK, aL, K, aM, aN, l int32
	var u, aO, aP, L, N, aQ, aR, n, O, v, aS, aT, P, w, aU, aV int32
	var aW, e, aX, aY, aZ, a0, a1 int32
	x = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183883
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l1 == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183884
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183885
	d = Fn1741(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 3382 < d {
		goto f
	}
	if d == 3201 {
		goto g
	}
	if d == 3246 {
		goto h
	}
	if d != 3276 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183888
	T = *(*int32)(unsafe.Add(a, _consts[153]))
	U = Fn1714(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183901
	y = *(*int32)(unsafe.Add(a, _consts[154]))
	if y&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = y | 1
	Fn21060(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183902
	X = 0
	f = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l0 == X {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183903
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183904
	if o < 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y <= o {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+o<<2)))
	z = Z + -1
	if 12 <= uint32(z) {
		goto c
	}
	e = z<<2 + 68766212
e:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aZ
	m.G0 = b + 32
	return aY
d:
	Fn22930(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183921
	N = *(*int32)(unsafe.Add(a, _consts[154]))
	if N&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = N | 1
	Fn21060(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183922
	aR = 0
	n = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l0 == aR {
		goto b
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183923
	if n == O {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183924
	if v < 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aS <= v {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32((n+15)&-4+v<<2)))
	P = aT + -1
	if uint32(P) < 12 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183925
	w = Fn22911(m, 82573472)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183926
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	Fn1610(m, w)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183927
	Fn22925(m, w)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = D<<2 + 68766500
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183891
	aJ = *(*int32)(unsafe.Add(a, _consts[156]))
	aK = Fn1714(m, c, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183913
	K = *(*int32)(unsafe.Add(a, _consts[154]))
	if K&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = K | 1
	Fn21060(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183914
	aN = 0
	l = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l0 == aN {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183915
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183916
	if u < 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aO <= u {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32((l+15)&-4+u<<2)))
	L = aP + -1
	if 12 <= uint32(L) {
		goto c
	}
	e = L<<2 + 68766260
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183889
	aC = *(*int32)(unsafe.Add(a, _consts[157]))
	aD = Fn1714(m, c, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183905
	I = *(*int32)(unsafe.Add(a, _consts[154]))
	if I&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = I | 1
	Fn21060(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183906
	aG = 0
	k = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if l0 == aG {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183907
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if k == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183908
	if t < 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aH <= t {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32((k+15)&-4+t<<2)))
	J = aI + -1
	if 12 <= uint32(J) {
		goto c
	}
	e = J<<2 + 68766500
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183887
	av = *(*int32)(unsafe.Add(a, _consts[158]))
	aw = Fn1714(m, c, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183897
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	if G&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = G | 1
	Fn21060(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183898
	az = 0
	j = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if l0 == az {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183899
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183900
	if s < 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aA <= s {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32((j+15)&-4+s<<2)))
	H = aB + -1
	if 12 <= uint32(H) {
		goto c
	}
	e = H<<2 + 68766164
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183886
	ao = *(*int32)(unsafe.Add(a, _consts[159]))
	ap = Fn1714(m, c, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183893
	E = *(*int32)(unsafe.Add(a, _consts[154]))
	if E&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = E | 1
	Fn21060(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183894
	as = 0
	i = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if l0 == as {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183895
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183896
	if r < 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at <= r {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32((i+15)&-4+r<<2)))
	F = au + -1
	if 12 <= uint32(F) {
		goto c
	}
	e = F<<2 + 68766116
	goto e
f:
	if 3650 < d {
		goto s
	}
	if d == 3383 {
		goto o
	}
	if d != 3428 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183890
	aa = *(*int32)(unsafe.Add(a, _consts[160]))
	ab = Fn1714(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183909
	A = *(*int32)(unsafe.Add(a, _consts[154]))
	if A&1 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = A | 1
	Fn21060(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183910
	ae = 0
	g = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l0 == ae {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183911
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183912
	if p < 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if af <= p {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+p<<2)))
	B = ag + -1
	if 12 <= uint32(B) {
		goto c
	}
	e = B<<2 + 68766548
	goto e
a:
	return 0
s:
	if d == 3651 {
		goto m
	}
	if d != 3886 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183892
	ah = *(*int32)(unsafe.Add(a, _consts[161]))
	ai = Fn1714(m, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183917
	C = *(*int32)(unsafe.Add(a, _consts[154]))
	if C&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = C | 1
	Fn21060(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183918
	al = 0
	h = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l0 == al {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183919
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if h == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183920
	if q < 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am <= q {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32((h+15)&-4+q<<2)))
	D = an + -1
	if uint32(D) < 12 {
		goto l
	}
	goto c
k:
	e = P<<2 + 68766308
	goto e
}
func Fn21063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, Q, b, R, c, d, S, T, U, V, y, W, X, f, o, Y int32
	var Z, z, aa, ab, ac, A, ad, ae, g, p, af, ag, B, ah, ai, aj int32
	var C, ak, al, h, q, am, an, D, ao, ap, aq, E, ar, as, i, r int32
	var at, au, F, av, aw, ax, G, ay, az, j, s, aA, aB, H, aC, aD int32
	var aE, I, aF, aG, k, t, aH, aI, J, aJ, aK, aL, K, aM, aN, l int32
	var u, aO, aP, L, N, aQ, aR, n, O, v, aS, aT, P, w, aU, aV int32
	var aW, e, aX, aY, aZ, a0, a1 int32
	x = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183928
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l1 == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183929
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183930
	d = Fn1741(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 3382 < d {
		goto f
	}
	if d == 3201 {
		goto g
	}
	if d == 3246 {
		goto h
	}
	if d != 3276 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183933
	T = *(*int32)(unsafe.Add(a, _consts[153]))
	U = Fn1714(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183946
	y = *(*int32)(unsafe.Add(a, _consts[154]))
	if y&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = y | 1
	Fn21060(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183947
	X = 0
	f = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l0 == X {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183948
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183949
	if o < 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y <= o {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+o<<2)))
	z = Z + -1
	if 12 <= uint32(z) {
		goto c
	}
	e = z<<2 + 68766452
e:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aZ
	m.G0 = b + 32
	return aY
d:
	Fn22930(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183966
	N = *(*int32)(unsafe.Add(a, _consts[154]))
	if N&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = N | 1
	Fn21060(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183967
	aR = 0
	n = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l0 == aR {
		goto b
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183968
	if n == O {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183969
	if v < 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aS <= v {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32((n+15)&-4+v<<2)))
	P = aT + -1
	if uint32(P) < 12 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183970
	w = Fn22911(m, 82573472)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183971
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	Fn1610(m, w)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183972
	Fn22925(m, w)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = D<<2 + 68766644
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183936
	aJ = *(*int32)(unsafe.Add(a, _consts[156]))
	aK = Fn1714(m, c, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183958
	K = *(*int32)(unsafe.Add(a, _consts[154]))
	if K&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = K | 1
	Fn21060(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183959
	aN = 0
	l = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l0 == aN {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183960
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183961
	if u < 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aO <= u {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32((l+15)&-4+u<<2)))
	L = aP + -1
	if 12 <= uint32(L) {
		goto c
	}
	e = L<<2 + 68766596
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183934
	aC = *(*int32)(unsafe.Add(a, _consts[157]))
	aD = Fn1714(m, c, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183950
	I = *(*int32)(unsafe.Add(a, _consts[154]))
	if I&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = I | 1
	Fn21060(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183951
	aG = 0
	k = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if l0 == aG {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183952
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if k == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183953
	if t < 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aH <= t {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32((k+15)&-4+t<<2)))
	J = aI + -1
	if 12 <= uint32(J) {
		goto c
	}
	e = J<<2 + 68766500
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183932
	av = *(*int32)(unsafe.Add(a, _consts[158]))
	aw = Fn1714(m, c, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183942
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	if G&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = G | 1
	Fn21060(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183943
	az = 0
	j = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if l0 == az {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183944
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183945
	if s < 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aA <= s {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32((j+15)&-4+s<<2)))
	H = aB + -1
	if 12 <= uint32(H) {
		goto c
	}
	e = H<<2 + 68766404
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183931
	ao = *(*int32)(unsafe.Add(a, _consts[159]))
	ap = Fn1714(m, c, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183938
	E = *(*int32)(unsafe.Add(a, _consts[154]))
	if E&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = E | 1
	Fn21060(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183939
	as = 0
	i = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if l0 == as {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183940
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183941
	if r < 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at <= r {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32((i+15)&-4+r<<2)))
	F = au + -1
	if 12 <= uint32(F) {
		goto c
	}
	e = F<<2 + 68766356
	goto e
f:
	if 3650 < d {
		goto s
	}
	if d == 3383 {
		goto o
	}
	if d != 3428 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183935
	aa = *(*int32)(unsafe.Add(a, _consts[160]))
	ab = Fn1714(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183954
	A = *(*int32)(unsafe.Add(a, _consts[154]))
	if A&1 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = A | 1
	Fn21060(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183955
	ae = 0
	g = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l0 == ae {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183956
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183957
	if p < 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if af <= p {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+p<<2)))
	B = ag + -1
	if 12 <= uint32(B) {
		goto c
	}
	e = B<<2 + 68766548
	goto e
a:
	return 0
s:
	if d == 3651 {
		goto m
	}
	if d != 3886 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183937
	ah = *(*int32)(unsafe.Add(a, _consts[161]))
	ai = Fn1714(m, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183962
	C = *(*int32)(unsafe.Add(a, _consts[154]))
	if C&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = C | 1
	Fn21060(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183963
	al = 0
	h = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if l0 == al {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183964
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if h == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183965
	if q < 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am <= q {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32((h+15)&-4+q<<2)))
	D = an + -1
	if uint32(D) < 12 {
		goto l
	}
	goto c
k:
	e = P<<2 + 68766692
	goto e
}
func Fn23491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, ah, b, ai, I, aj, ak, al, i, am, an, ao, ap, J, s, aq int32
	var t, u, K, L, N, ar, O, as, at, au, av, aw, ax, ay, az, d int32
	var v, aA, aB, aC, P, j, aD, aE, aF, w, aG, x, aH, aI, aJ, aK int32
	var Q, aL, y, aM, R, aN, e, aO, aP, z, S, T, aQ, aR, U, V int32
	var aS, aT, c, aU, aV, f, aW, aX, aY, aZ, k, a0, W, a1, a2, a3 int32
	var a4, a5, X, a6, g, A, l, a7, h, a8, a9, ba, bb, n, bc, bd int32
	var be, bf, bg, bh, bi, o, Y, bj, B, p, Z, bk, bl, bm, bn, bo int32
	var bp, bq, C, br, aa, q, bs, bt, D, bu, bv, bw, bx, ab, by, E int32
	var bz, ac, bA, bB, ad, r, bC, bD, F, bE, bF, bG, bH, ae, bI, G int32
	var bJ, af, bK, bL int32
	var H int64
	_, _, _, _ = aJ, aQ, bw, bG
	ag = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 127272765882375
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	I = *(*int32)(unsafe.Add(a, _consts[163]))
	if I&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = I | 1
	Fn23481(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
	if l3 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29634
	ak = Fn25510(m, 82575928)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = Fn22907(m, ak, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	s = ap - 16
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	if J < 1 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = (i + 15) & -4
	u = aq
	K = J
l:
	L = 4
	N = u + L
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	O = K + -1
	if O != 0 {
		t = t + L
		u = N
		K = O
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29635
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	Fn23485(m, l1, l3, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29637
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	at = *(*int32)(unsafe.Add(a, _consts[164]))
	au = Fn3917(m, l3, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29639
	aw = *(*int32)(unsafe.Add(a, _consts[164]))
	ax = Fn4067(m, l3, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = ax
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29640
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if l2 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch v {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if l3 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29642
	aA = *(*int32)(unsafe.Add(a, _consts[165]))
	aB = Fn3917(m, l3, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29643
	P = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	j = Fn22911(m, 82569200)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29644
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	Fn1584(m, j)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29645
	aF = *(*int32)(unsafe.Add(a, _consts[167]))
	w = Fn1572(m, j, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29647
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	if w == 0 {
		goto b
	}
	x = Fn1572(m, w, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29649
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	if x == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[168]))
	aJ = Fn1572(m, x, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29650
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Q = Fn1573(m, j)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29651
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	y = Fn24163(m, P, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29653
	if y == R {
		goto b
	}
	Fn22925(m, y)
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
e:
	az = *(*int32)(unsafe.Add(a, _consts[169]))
	d = az
	goto m
b:
	Fn22909(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29686
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bB
	ad = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	r = Fn22911(m, 82569200)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29687
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	Fn1584(m, r)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29688
	F = Fn1572(m, r, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29690
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	if F == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, _consts[170]))
	bG = Fn1572(m, F, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29691
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ae = Fn1573(m, r)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29692
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	G = Fn24163(m, ad, ae)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29694
	if G == af {
		goto b
	}
	Fn22925(m, G)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29661
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c == 0 {
		goto b
	}
	aU = Fn3474(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29663
	f = Fn3618(m, c, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[169]))
	if d == aX {
		X = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29664
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	aY = Fn25510(m, 82571160)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	k = Fn22907(m, aY, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	W = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	a3 = base.I32_div_s(k-a2, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a1+a3))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32((k+15)&-4))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29665
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	if l0 == W {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	a4 = Fn23919(m, l0, d, k)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	X = a4
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a6 < 2 {
		C = f
		goto g
	}
	g = X
	A = 1
	l = f
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29667
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29668
	Fn23904(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29669
	h = Fn3618(m, c, A)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[169]))
	if d == a9 {
		o = h
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29670
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	ba = Fn25510(m, 82571160)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	n = Fn22907(m, ba, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	bg = base.I32_div_s(n-bf, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(be+bg))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32((n+15)&-4))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29671
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	bh = Fn23919(m, l0, d, n)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = bh
s:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29672
	Y = Fn24201(m, o, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if l4 == 0 {
		goto t
	}
	if 0 < Y {
		goto d
	}
	B = g
	p = l
h:
	Z = A + 1
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z < bk {
		g = B
		A = Z
		l = p
		goto r
	}
	C = p
g:
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, _consts[0])) = br
	m.G0 = b + 64
	return C
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29658
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	V = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	aS = Fn24168(m, V)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = aS
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29654
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	e = Fn22911(m, 82646704)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29655
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	Fn3419(m, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if v < 1 {
		c = e
		goto c
	}
	z = (l2 + 15) & -4
	S = v
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29656
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29657
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	aQ = Fn3413(m, e, T)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	U = S + -1
	if U != 0 {
		z = z + 4
		S = U
		goto u
	}
	c = e
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29677
	aa = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	q = Fn22911(m, 82569200)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29678
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1584(m, q)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29679
	D = Fn1572(m, q, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if D == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[172]))
	bw = Fn1572(m, D, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29682
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ab = Fn1573(m, q)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29683
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	E = Fn24163(m, aa, ab)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29685
	if E == ac {
		goto b
	}
	Fn22925(m, E)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if l3 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29674
	bl = *(*int32)(unsafe.Add(a, _consts[165]))
	bm = Fn3917(m, l3, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 29676
	bo = *(*int32)(unsafe.Add(a, _consts[165]))
	bp = Fn4067(m, l3, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	C = bp
	goto g
d:
	B = o
	p = h
	goto h
t:
	if -1 < Y {
		B = g
		p = l
		goto h
	}
	goto d
	goto d
}
func Fn23886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, aa, b, ab, ac, ad, ae, af, ag, ah, ai, aj, n, ak, x, al int32
	var y, z, am, d, an, ao, ap, aq, ar, as, f, at, au, c, av, o int32
	var aw, A, g, ax, ay, az, h, aA, aB, aC, aD, aE, aF, B, aG, p int32
	var aH, C, aI, aJ, aK, aL, aM, aN, D, aO, q, aP, aQ, e, aR, aS int32
	var aT, aU, E, aV, aW, aX, aY, i, aZ, a0, F, a1, a2, a3, G, a4 int32
	var r, a5, a6, a7, H, I, J, j, a8, a9, s, ba, bb, bc, bd, K int32
	var be, t, bf, L, bg, N, O, bh, k, bi, bj, bk, u, bl, v, bm int32
	var P, bn, bo, bp, Q, bq, w, br, R, bs, bt, bu, bv, S, bw, T int32
	var U, bx, by, bz, bA, bB, bC, V, bD, W, bE, X, bF, bG, bH, bI int32
	var bJ, l, bK, bL int32
	var Y int64
	var bM float64
	_, _, _, _ = aB, aE, bc, bo
	Z = 0
	aa = m.G0
	b = aa - 32
	m.G0 = b
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 153106994167812
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if l1 == Z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35649
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	ac = Fn1708(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	if l0 != 0 {
		goto i
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35653
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	at = Fn24207(m, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35654
	c = Fn23881(m, l1, 115)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35655
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	if o == 0 {
		goto e
	}
	if o == 115 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35656
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	A = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	g = Fn22911(m, 82569200)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35657
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn1584(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35658
	az = *(*int32)(unsafe.Add(a, _consts[173]))
	h = Fn1572(m, g, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35659
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35660
	aB = Fn1586(m, h, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35661
	aD = *(*int32)(unsafe.Add(a, _consts[174]))
	aE = Fn1572(m, h, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35662
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	B = Fn1573(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35663
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	p = Fn24163(m, A, B)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35665
	if p == C {
		goto b
	}
	Fn22925(m, p)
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
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = bK
	m.G0 = b + 32
	return l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35707
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bI = Fn24344(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ == 0 {
		l = bI
		goto c
	}
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35704
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(bA+bB<<3)+16))
	if bC&-2 == 738 {
		W = d
		goto l
	}
	V = Fn25607(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	W = V
l:
	bE = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 35705
	X = Fn23881(m, l1, 100)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35706
	bG = Fn23888(m, bE, X)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	l = bG
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35700
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(bt+bu<<3)+16))
	if bv&-2 == 750 {
		T = d
		goto n
	}
	S = Fn25607(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	T = S
n:
	bM = *(*float64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 35701
	U = Fn23881(m, l1, 103)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35702
	by = Fn23887(m, bM, U)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	l = by
	goto c
i:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+16))
	if base.B2i32(uint32(ag+-2153) < 2) == 0 {
		d = l0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35650
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+16))
	if base.B2i32(uint32(aj+-2153) < 2) == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35651
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	x = l0
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 35652
	y = 0
	z = Fn2054(m, base.B2i32(al != y))
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if z == 0 {
		f = y
		goto d
	}
	d = z
o:
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<3)+16))
	if ap&-2 == 738 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+16))
	if as&-2 == 750 {
		goto m
	}
	f = d
	goto d
p:
	n = Fn25607(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35651
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n == 0 {
		goto b
	}
	x = n
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35687
	N = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	O = Fn24180(m, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35688
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	k = Fn22911(m, 82569200)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35689
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1584(m, k)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35690
	bk = *(*int32)(unsafe.Add(a, _consts[175]))
	u = Fn1572(m, k, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35692
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if u == 0 {
		goto b
	}
	v = Fn1572(m, u, O)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35694
	if v == P {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[176]))
	bo = Fn1572(m, v, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 35695
	Q = Fn1573(m, k)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35696
	w = Fn24163(m, N, Q)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35698
	if w == R {
		goto b
	}
	Fn22925(m, w)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aJ != 0 {
		goto r
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aK != 0 {
		goto s
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if aL != 61 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if aM != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35666
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	D = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	aO = *(*int32)(unsafe.Add(a, _consts[177]))
	q = Fn24163(m, D, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35668
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if q == 0 {
		goto b
	}
	Fn22925(m, q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35678
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	H = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	if a7 == 32 {
		goto t
	}
	I = 32060
u:
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	j = Fn22911(m, 82569200)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35679
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1584(m, j)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35680
	s = Fn1572(m, j, J)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35682
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if s == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, _consts[178]))
	bc = Fn1572(m, s, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35683
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	K = Fn1573(m, j)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35684
	t = Fn24163(m, H, K)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35686
	if t == L {
		goto b
	}
	Fn22925(m, t)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35675
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	G = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	a4 = *(*int32)(unsafe.Add(a, _consts[179]))
	r = Fn24163(m, G, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35677
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if r == 0 {
		goto b
	}
	Fn22925(m, r)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35669
	e = Fn24209(m, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aS < 0 {
		i = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35670
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	aT = Fn24217(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aT <= E {
		i = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35672
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35673
	aV = Fn24259(m, e, E)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn1706(m, e, 0, aV)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	i = aX
g:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if aZ == 0 {
		goto v
	}
	a0 = 60
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a0)
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 35674
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	F = *(*int32)(unsafe.Add(a, _consts[180]))
	a1 = Fn23884(m, c, F, F, i, 60)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	l = a1
	goto c
t:
	I = 2096
	goto u
}
func Fn25163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, bM, b, A, ah, bN, ai, bO, aj, ak, B, n, C, al, am, d int32
	var an, D, ao, ap, aq, ar, bP, as, at, bQ, au, bR, av, aw, ax, ay int32
	var az, c, E, F, G, H, I, J, K, aA, L, aB, o, N, bS, aC int32
	var p, aD, bT, aE, aF, aG, bU, aH, aI, bV, bW, bX, bY, aJ, aK, q int32
	var e, j, O, P, aL, aM, aN, f, g, bZ, b0, aO, aP, aQ, aR, b1 int32
	var b2, aS, b3, b4, aT, aU, aV, Q, aW, r, aX, b5, b6, b7, aY, s int32
	var t, u, h, aZ, a0, R, S, T, b8, a1, i, U, V, a2, a3, a4 int32
	var a5, a6, W, a7, b9, a8, ca, a9, ba, bb, v, cb, X, bc, cc, bd int32
	var be, bf, Y, Z, bg, bh, cd, aa, bi, bj, bk, bl, ce, k, bm, bn int32
	var bo, bp, cf, bq, br, bs, bt, bu, w, l, ab, ac, bv, cg, bw, bx int32
	var by, ad, ae, bz, bA, ch, bB, bC, bD, x, af, bE, bF, bG, ag, bH int32
	var bI, y, bJ, bK, bL int32
	z = 0
	bM = m.G0
	b = bM - 5520
	m.G0 = b
	base.MemoryFill(m, b+2304, z, int32(132))
	if l4 == z {
		goto d
	}
	A = l0 + l1*288 + 36626
	ah = l2
e:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ai = b + 2304 + bN<<2
	bO = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bO + aj
	ak = ah + -1
	if ak != 0 {
		A = A + aj
		ah = ak
		goto e
	}
f:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3476)) = by
	ad = b + 3472 | 8
	ae = b + 2304 | 4
	bz = by
	bA = l3 + -1
g:
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	bB = (ch + bz) << 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB
	bC = 4
	bD = bA + -1
	if bD != 0 {
		ad = ad + bC
		ae = ae + bC
		bz = bB
		bA = bD
		goto g
	}
	x = 0
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1*288+36626+x))))
	if af == 0 {
		goto i
	}
	bE = b + 3472 + af<<2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF + bG
	ag = bF
	bH = 0
	bI = af + bG
j:
	y = 1
	bJ = ag&y | bH<<(uint(y)%32)
	bK = bI + -1
	if uint32(y) < uint32(bK) {
		ag = int32(uint32(ag) >> (uint(y) % 32))
		bH = bJ
		bI = bK
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(l0+l1*576+34898+x<<1))) = uint16(bJ)
i:
	bL = x + 1
	if bL != l2 {
		x = bL
		goto h
	}
	m.G0 = b + 5520
	return
d:
	B = l0 + l1*576 + 33170
	n = z
	C = 0
k:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if al == 0 {
		d = n
		goto l
	}
	am = b + 1152 + n<<2
	*(*uint16)(unsafe.Add(a, uint32(am)+2)) = uint16(C)
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(al)
	d = n + 1
l:
	an = C + 1
	if l2 != an {
		B = B + 2
		n = d
		C = an
		goto k
	}
	base.MemoryFill(m, b+3472, int32(0), int32(2048))
	if d != 0 {
		goto m
	}
	av = 1
n:
	aw = av
	ax = 2
o:
	ay = 1
	if aw&ay != 0 {
		aw = 0
		ax = ay
		goto o
	}
	az = 0
	E = b
	G = b + 3472
	I = b + 1152
	K = az
	L = az
	c = E
	F = G
	H = I
	J = K
	aA = L
p:
	aB = 0
	o = aB
	N = aB
q:
	*(*int32)(unsafe.Add(a, uint32(b+2448+o))) = N
	bS = *(*int32)(unsafe.Add(a, uint32(F+o)))
	aC = o + 4
	if aC != 1024 {
		o = aC
		N = bS + N
		goto q
	}
	if d == 0 {
		goto r
	}
	p = H
	aD = d
s:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aE = 2
	aF = b + 2448 + int32(uint32(bT)>>(uint(J)%32))&255<<(uint(aE)%32)
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG + 1
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c+aG<<(uint(aE)%32)))) = bU
	aH = aD + -1
	if aH != 0 {
		p = p + 4
		aD = aH
		goto s
	}
r:
	aI = aA + 1
	if aI != ax {
		E = H
		G = F + 1024
		I = c
		K = J + 8
		L = aI
		c = E
		F = G
		H = I
		J = K
		aA = L
		goto p
	}
	switch d {
	case 0:
		goto a
	case 1:
		goto t
	default:
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bY = bW + bX
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bY)
	aJ = d + -1
	if aJ < 2 {
		goto u
	}
	aK = 2
	q = 0
	e = c + 4
	j = aK
	O = aK
v:
	P = O + -1
	aL = c + q<<2
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if d <= j {
		goto w
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+j<<2))))
	if uint32(aN) <= uint32(aM&65535) {
		goto x
	}
w:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aM)
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(P)
	f = q + 1
	g = j
y:
	if g < d {
		goto z
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+f<<2))))
	aR = bZ
A:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	b2 = b1 + aR
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(b2)
	*(*uint16)(unsafe.Add(a, uint32(c+f<<2))) = uint16(P)
	aT = f + 1
	aU = g
B:
	aV = O + 1
	if d != aV {
		q = aT
		e = e + 4
		j = aU
		O = aV
		goto v
	}
u:
	Q = d + -2
	aW = 0
	*(*uint16)(unsafe.Add(a, uint32(c+Q<<2))) = uint16(aW)
	if d+-3 < aW {
		goto C
	}
	r = c + d<<2 + -12
	aX = Q
D:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+b5<<2))))
	b7 = b6 + 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(b7)
	aY = aX + -1
	if aY != 0 {
		r = r + -4
		aX = aY
		goto D
	}
C:
	s = 1
	t = 0
	u = aJ
	h = Q
E:
	aZ = 0
	if h < aZ {
		i = aZ
		U = h
		goto b
	}
	a0 = h + 1
	R = c + h<<2
	S = 0
	T = h
F:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if t != b8 {
		i = S
		U = T
		goto b
	}
	a1 = S + 1
	if a0 != a1 {
		R = R + -4
		S = a1
		T = T + -1
		goto F
	}
	i = a0
	U = -1
b:
	if s <= i {
		a4 = u
		goto G
	}
	V = c + u<<2
	a2 = s
H:
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(t)
	a3 = a2 + -1
	if i < a3 {
		V = V + -4
		a2 = a3
		goto H
	}
	a4 = u + i - s
G:
	a5 = 1
	a6 = i << (uint(a5) % 32)
	if 0 < a6 {
		s = a6
		t = t + a5
		u = a4
		h = U
		goto E
	}
	if d < 1 {
		goto a
	}
I:
	W = c
	a7 = d
J:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	a8 = b + 2304 + b9<<2
	ca = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ca + 1
	a9 = a7 + -1
	if a9 != 0 {
		W = W + 4
		a7 = a9
		goto J
	}
	if uint32(d) < 2 {
		goto a
	}
	ba = b + 2304
	bb = l3 << 2
	v = ba + bb
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	X = bb
	bc = cb
K:
	cc = *(*int32)(unsafe.Add(a, uint32(ba|4+X)))
	bd = cc + bc
	*(*int32)(unsafe.Add(a, uint32(v))) = bd
	be = X + 4
	if be != 128 {
		X = be
		bc = bd
		goto K
	}
	bf = 0
	Y = b + 2304 + l3<<2
	Z = bf
	bg = l3 + 1
	bh = bf
L:
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = int32(int64(cd<<(uint(Z)%32)) + int64(bh))
	bi = 1
	bj = bg + -1
	if uint32(bi) < uint32(bj) {
		Y = Y + -4
		Z = Z + bi
		bg = bj
		bh = aa
		goto L
	}
	bk = int32(1) << (uint(l3) % 32)
	if aa == bk {
		goto a
	}
	bl = aa
M:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ce + -1
	k = l3<<2 + (b + 2304) + -4
	bm = l3 + 1
N:
	bn = bm + -1
	if bn < 2 {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if bo == 0 {
		k = k + -4
		bm = bn
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k+0))) = bo + -1
	bp = k + 4
	cf = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf + 2
O:
	bq = bl + -1
	if bq != bk {
		bl = bq
		goto M
	}
a:
	br = 288
	bs = l0 + l1*br + 36626
	bt = 0
	base.MemoryFill(m, bs, bt, br)
	bu = 576
	base.MemoryFill(m, l0+l1*bu+34898, bt, bu)
	w = d
	l = 1
P:
	ab = *(*int32)(unsafe.Add(a, uint32(b+2304+l<<2)))
	if ab < 1 {
		bx = w
		goto Q
	}
	ac = c + -2 + w<<2
	bv = ab + 1
R:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(bs+cg))) = uint8(l)
	bw = bv + -1
	if 1 < uint32(bw) {
		ac = ac + -4
		bv = bw
		goto R
	}
	bx = w - ab
Q:
	if l != l3 {
		w = bx
		l = l + 1
		goto P
	}
	goto f
m:
	D = b + 1152
	ao = d
S:
	ap = b + 3472
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	ar = ap + aq&255<<2
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bP + as
	at = ap + int32(uint32(aq)>>6)&1020
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+1024))
	*(*int32)(unsafe.Add(a, uint32(at)+1024)) = bQ + as
	au = ao + -1
	if au != 0 {
		D = D + 4
		ao = au
		goto S
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	av = base.B2i32(d == bR)
	goto n
t:
	bV = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bV)
	goto I
x:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aN)
	f = q
	g = j + 1
	goto y
c:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	b4 = b3 + aS
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(b4)
	aT = f
	aU = g + 1
	goto B
z:
	if !(f < P) {
		b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g<<2))))
		aS = b0
		goto c
	}
	aO = 2
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+f<<(uint(aO)%32)))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g<<(uint(aO)%32)))))
	if uint32(aQ) <= uint32(aP) {
		aS = aQ
		goto c
	}
	aR = aP
	goto A
}
func Fn25337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, d, L, am, an, ao, a8, a9, ap, aq, ar, ba, as, at, bb int32
	var N, O, P, n, f, g, Q, R, o, S, T, h, i, U, V, W int32
	var X, au, av, aw, ax, ay, p, az, aA, aB, aC, aD, q, r, s, t int32
	var u, v, w, x, y, Y, z, Z, A, aE, B, aF, aG, aH, bc, C int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, aa, aI, aJ, bn, bo, D int32
	var aK, E, bp, aL, aM, aN, ab, aO, bq, aP, br, aQ, bs, bt, bu, bv int32
	var aR, bw, bx, by, bz, ac, bA, bB, j, bC, aS, aT, F, G, e, H int32
	var bD, bE, k, bF, ad, ae, aU, bG, bH, af, I, aV, aW, bI, aX, bJ int32
	var aY, J, ag, aZ, a0, bK, bL, bM, bN, bO, bP, K, bQ, a1, bR, a2 int32
	var bS, bT, bU, bV, l, ah, ai, a3, aj, bW, bX, bY, ak, bZ, al, b0 int32
	var a4, c int32
	var b1, b2, a5, b3, b4, b5, a6 int64
	a7 = m.G0
	b = a7 - 352
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d == 0 {
		goto d
	}
	L = 0
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if am == L {
		c = L
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an < 1 {
		c = L
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ao == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ao+an<<2+-4)))
	if am != a9+1 {
		c = -1
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aq = 3
	if ap&aq != aq {
		c = -2
		goto a
	}
	if ap&4 == 0 {
		goto l
	}
	ar = l0 + 92
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(ar))) = b2
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[182]))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[183]))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[184]))) = l1
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	b3 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b5
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ba
	as = int32(uint32(l2) >> 7)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[185]))) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 1
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[186]))) = at
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[187]))) = bb
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[188]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if N < O {
		goto n
	}
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	P = 0
	q = P
	r = N
	s = P
	t = P
o:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if s <= v {
		c = u
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if w <= t {
		c = u
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if q <= x {
		c = u
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if y <= r {
		c = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = 0
	if v <= t {
		Y = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	Y = v
p:
	if x <= r {
		z = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	z = x
q:
	if s <= w {
		Z = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	Z = w
r:
	if q <= y {
		A = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	A = y
s:
	aE = A - z
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z - Y
	B = 8
	aF = 256
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = A<<(uint(B)%32) + aF
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = Z<<(uint(B)%32) + aF
	aG = -256
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = z<<(uint(B)%32) + aG
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = Y<<(uint(B)%32) + aG
	aH = base.I32_div_s(aE, as)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	if aH != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
t:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bc < 39 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39
u:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[189]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bd <= C {
		l = C
		ah = at
		goto g
	}
v:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[185])))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be + bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bg == bh+-1 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bi <= bj {
		goto x
	}
w:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
x:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm
	aa = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	if uint32(aa) < uint32(aa) {
		goto h
	}
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[182]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = bn - bo
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[190]))) = D
	aK = D << 2
	if D&3 != 0 {
		goto z
	}
	E = aK
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aI + E
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[183])))
	aL = bp & -16
	if aL <= E {
		goto e
	}
	aM = aL - E
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = int32(uint32(aM) >> 4)
	if uint32(aM) < 32 {
		goto e
	}
	if D < 1 {
		goto B
	}
	aN = 0
	ab = aN
	aO = aN
C:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(bq+ab))) = 0
	aP = aO + 1
	br = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[190])))
	if aP < br {
		ab = ab + 4
		aO = aP
		goto C
	}
B:
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bv
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bw - bx
	by = Fn25338(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	switch by + 4 {
	case 0:
		goto e
	default:
		c = aQ
	case 4:
		goto D
	}
a:
	m.G0 = b + 352
	return c
d:
	c = -1
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 36028792732385279
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = -36028792732385280
	goto m
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	if O != 1 {
		goto E
	}
	av = g
	aw = f
	ax = g
	ay = f
F:
	p = 6
	az = ax >> (uint(p) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = ay >> (uint(p) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = 63
	aC = (av + aB) >> (uint(p) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC
	aD = (aw + aB) >> (uint(p) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aD
	q = aC
	r = az
	s = aD
	t = aA
	goto o
E:
	Q = g
	R = f
	o = n + 8
	S = g
	T = f
G:
	h = *(*int32)(unsafe.Add(a, uint32(o+4)))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if T <= i {
		U = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	U = i
H:
	if i <= R {
		V = R
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	V = i
I:
	if S <= h {
		W = S
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	W = h
J:
	if h <= Q {
		X = Q
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	X = h
K:
	au = o + 8
	if uint32(au) < uint32(n+O<<3) {
		Q = X
		R = V
		o = au
		S = W
		T = U
		goto G
	}
	av = X
	aw = V
	ax = W
	ay = U
	goto F
g:
	if ah == 0 {
		ak = l
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[191])))
	if l <= ai {
		ak = l
		goto i
	}
	a3 = 0
	if a3 < ai {
		goto L
	}
	aj = a3
M:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[187])))
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, l-aj, l0+aj<<4+116, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[188])))
	ak = bY
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[191]))) = bZ - ak
	al = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[189])))
	if b0 < 9 {
		c = al
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[185])))
	if a4 < 17 {
		c = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[185]))) = int32(uint32(a4) >> 1)
	c = al
	goto a
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[186])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[188])))
	l = bV
	ah = bU
	goto g
h:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = bR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a2 < bT {
		goto v
	}
	goto N
z:
	E = aK&-16 + 16
	goto A
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a1 = bQ + K
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1
	if uint32(b+32) <= uint32(a1) {
		goto y
	}
	goto h
e:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = *(*int32)(unsafe.Add(a, uint32(aY)))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = (ag - J) >> 1
	if aZ != 0 {
		goto O
	}
	c = -6
	goto a
D:
	ac = -8
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bA == 0 {
		K = ac
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[190])))
	if bB < 1 {
		K = ac
		goto c
	}
	j = 0
P:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[182])))
	aS = *(*int32)(unsafe.Add(a, uint32(bC+j<<2)))
	if aS == 0 {
		goto f
	}
	aT = 0
	F = aT
	G = aT
	e = aS
Q:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if G == 0 {
		k = H
		goto j
	}
	if H <= F {
		k = H
		goto j
	}
	Fn25339(m, l0, F, j, G<<9, H-F)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	k = bE
j:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = bF + G
	ae = ad << 9
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ae == aU {
		af = k
		goto k
	}
	if k < 0 {
		af = k
		goto k
	}
	Fn25339(m, l0, k, j, ae-aU, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	af = bH
k:
	I = af + 1
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aV != 0 {
		F = I
		G = ad
		e = aV
		goto Q
	}
	if ad == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aW <= I {
		goto f
	}
	Fn25339(m, l0, I, j, ae, aW-I)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
f:
	aX = j + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[190])))
	if aX < bJ {
		j = aX
		goto P
	}
	K = ac
	goto c
b:
	return 0
O:
	a0 = aZ + J
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[185])))
	if J-ag < bK {
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[189]))) = bL + 1
R:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = J
	bN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = a0
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bO))) = a0
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = ag
	K = 8
	goto c
L:
	aj = ai
	goto M
}
