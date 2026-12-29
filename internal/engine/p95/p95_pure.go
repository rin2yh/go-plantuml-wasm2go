package p95

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p94"
	"math"
	"unsafe"
)

func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, N, b, O, P, Q, c, R, S, d, T, U, v, V, W, f int32
	var e, w, x, X, y, Y, Z, i, g, z, A, aa, B, ab, ac, j int32
	var C, ad, D, ae, af, k, l, n, E, F, ag, G, ah, ai, o, aj int32
	var ak, al, am, p, an, q, r, ao, H, I, ap, aq, ar, as, s, t int32
	var at, h, au, av, aw, ax, ay, az, u, aA, J, aB, aC, aD, aE int32
	var K int64
	var aF, aG, aH, aI, aJ, aK, aL, aM float64
	_ = L
	L = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 552916909817860
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if P&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128737
	c = Fn22911(m, 82560744)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128738
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn1451(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128739
	d = Fn22911(m, 82560744)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128740
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1451(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128741
	v = Fn24819(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128742
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	Fn1455(m, c, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	w = -3
	if uint32(w) < uint32(l2+w) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128743
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128744
	aF = *(*float64)(unsafe.Add(a, uint32(e)+24))
	aG = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = Fn1529(m, aG, aF)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128745
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	y = Fn781(m, l0, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128747
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if f == 0 {
		goto b
	}
	Fn1220(m, f, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128748
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if g == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128749
	aH = *(*float64)(unsafe.Add(a, uint32(g)+24))
	aI = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	A = Fn1529(m, aI, aH)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128750
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = Fn781(m, l0, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128752
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if i == 0 {
		goto b
	}
	Fn1220(m, i, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 128765
	o = Fn24819(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128767
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if o == 0 {
		goto b
	}
	Fn1455(m, o, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 128768
	al = Fn24836(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128769
	p = Fn24836(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128770
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128771
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = Fn24836(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128772
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128773
	H = *(*int32)(unsafe.Add(a, uint32(r)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	I = Fn781(m, l0, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128775
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	if q == 0 {
		goto b
	}
	Fn1220(m, q, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128776
	ar = Fn24857(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 1 {
		goto h
	}
	s = 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128777
	t = Fn24821(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128779
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if t == 0 {
		goto b
	}
	h = Fn24729(m, t, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128781
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h != 0 {
		goto j
	}
	u = 0
c:
	Fn783(m, l0, u, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128776
	J = s + 1
	aB = Fn24857(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if J <= aB {
		s = J
		goto i
	}
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aD
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128753
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128754
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128755
	aK = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	C = Fn1529(m, aJ, aK)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128756
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	D = Fn781(m, l0, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128758
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if f == 0 {
		goto b
	}
	Fn1220(m, f, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128759
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if l == 0 {
		goto b
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128760
	if n == E {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 128761
	aM = *(*float64)(unsafe.Add(a, uint32(n)+24))
	F = Fn1529(m, aL, aM)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128762
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = Fn781(m, l0, F)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128764
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	if k == 0 {
		goto b
	}
	Fn1220(m, k, G)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
j:
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(av+aw<<3)+16))
	if uint32(ax+-5331) < 2 {
		u = h
		goto c
	}
	ay = Fn25607(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	u = ay
	goto c
}
func Fn1125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, W, b, X, c, Y, Z, aa, q, r, G, h, i, s, j, ab int32
	var ac, ad, ae, H, af, d, e, I, f, t, k, ag, ah, ai, aj, J int32
	var ak, l, K, al, am, an, L, ao, ap, aq, u, ar, v, w, as, x int32
	var at, au, av, aw, N, y, ax, O, g, z, n, ay, az, aA, aB, P int32
	var aC, o, Q, aD, aE, aF, R, aG, aH, aI, A, aJ, B, C, aK, D int32
	var aL, aM, aN, aO, S, E, p, F, T, aP int32
	var U int64
	var aQ, aR, aS, aT float64
	V = 0
	W = m.G0
	b = W - 32
	m.G0 = b
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 598383433613316
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if l0 == V {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139323
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	c = Fn1485(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139324
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if Z&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 139325
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139327
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if q == 0 {
		goto b
	}
	r = 0
	G = q
	h = 1
	i = r
	s = r
f:
	j = Fn24729(m, G, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139328
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+16))
	if uint32(ae+-5335) < 2 {
		d = j
		goto g
	}
	H = Fn25607(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H == 0 {
		goto d
	}
	d = H
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if r < l1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139345
	if e == 0 {
		goto b
	}
	I = e
	f = i
	t = h
i:
	k = Fn24729(m, I, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139346
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		p = f
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+16))
	if uint32(aj+-5335) < 2 {
		l = k
		goto j
	}
	J = Fn25607(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if J == 0 {
		p = f
		goto c
	}
	l = J
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139347
	K = Fn536(m, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139348
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	am = Fn24913(m, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139349
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	L = Fn536(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139350
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	ap = Fn24913(m, L)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139351
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	u = Fn24949(m, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139352
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139353
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139354
	aQ = *(*float64)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	w = Fn24949(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139355
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139356
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if x == 0 {
		goto b
	}
	aR = *(*float64)(unsafe.Add(a, uint32(x)+16))
	if base.F64_lt(base.F64_mul(base.F64_sub(aQ, aR), base.F64_convert_i32_s(am-ap)), float64(0)) == 0 {
		N = f
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139357
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	at = Fn24964(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139358
	av = Fn24964(m, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = at*av + f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139345
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if y != 0 {
		I = y
		f = N
		t = t + 1
		goto i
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
a:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 139327
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	T = 1
	if F != 0 {
		G = F
		h = h + T
		i = p
		s = s + T
		goto f
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139330
	if e == 0 {
		goto b
	}
	O = e
	g = i
	z = h
l:
	n = Fn24729(m, O, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139331
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		p = g
		goto c
	}
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+16))
	if uint32(aB+-5335) < 2 {
		o = n
		goto m
	}
	P = Fn25607(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if P == 0 {
		p = g
		goto c
	}
	o = P
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139332
	Q = Fn537(m, o)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139333
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	aE = Fn24913(m, Q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139334
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	R = Fn537(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139335
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	aH = Fn24913(m, R)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139336
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	A = Fn24957(m, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139337
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139338
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if B == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139339
	aS = *(*float64)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	C = Fn24957(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139340
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139341
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	if D == 0 {
		goto b
	}
	aT = *(*float64)(unsafe.Add(a, uint32(D)+16))
	if base.F64_lt(base.F64_mul(base.F64_sub(aS, aT), base.F64_convert_i32_s(aE-aH)), float64(0)) == 0 {
		S = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139342
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aL = Fn24964(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139343
	aN = Fn24964(m, o)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	S = aL*aN + g
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 139330
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	if E != 0 {
		O = E
		g = S
		z = z + 1
		goto l
	}
	goto b
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ax
	m.G0 = b + 32
	return i
}
func Fn1611(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, R, b, v, w, x, l, y, z, A, B, S, T, C, U, V int32
	var D, E, e, c, k, f, d, g, n, o, W, X, Y, Z, aa, ab int32
	var ac, ad, F, G, p, q, ae, af, ag, ah, i, H, j, ai, aj, I int32
	var J, r, s, ak, al, am, K, an, L, ao, ap, aq, ar, N, O, t int32
	var P, Q, as, u, at, au, av, aw, ax int32
	var ay int64
	h = 0
	R = m.G0
	b = R - 224
	m.G0 = b
	v = b + 200
	w = b + 196
	x = -1
	l = h
	y = h
	z = h
	A = h
	B = h
f:
	if x == 1 {
		e = l
		c = y
		k = z
		f = A
		d = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 56554
	C = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = w
	Fn1612(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 12
	D = b + 12
	E = b + 8
	if E == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	e = b + 184
	c = C
	k = 0
	f = v
	d = w
g:
	if k != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56555
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	o = Fn22911(m, 82571424)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 56556
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn1613(m, o, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 56557
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22925(m, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ar = int32(m.ExcTag)
	ay = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ar == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return 0
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(am)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if k != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	an = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = 56567
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn1614(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 56568
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22925(m, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa < ab {
		i = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 56558
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	ac = Fn1607(m, l0, n, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != -1 {
		goto o
	}
	F = -1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = F
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	r = F
	s = 56559
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn1614(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = b + 224
	return r
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = H
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H-j < 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 56564
	if j < 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < ai {
		goto r
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22930(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == p {
		i = g
		goto c
	}
	if p != 0 {
		i = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 56560
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	q = Fn22911(m, 82571424)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = 56561
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn1613(m, q, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 56562
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22925(m, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
p:
	J = -1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = J
	r = J
	s = 56566
	goto d
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i+12+j))))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	r = I
	s = 56565
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn95(m, K, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
l:
	N = int32(ay)
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(N+4)))
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	P = b + 8
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if Q == 0 {
		goto e
	}
	if P == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if as == P {
		goto s
	}
	u = 0
t:
	if u != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(b)+220))
		au = *(*int32)(unsafe.Add(a, uint32(b)+216))
		av = *(*int32)(unsafe.Add(a, uint32(b)+212))
		aw = *(*int32)(unsafe.Add(a, uint32(b)+208))
		x = u
		l = aw
		y = av
		z = O
		A = au
		B = at
		goto f
	}
	Fn95(m, t, O)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u = Q
	goto t
}
func Fn2248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, F, b, G, H, I, J, K, L, N, O, P, i, Q, R, S int32
	var e, T, U, V, W, X, j, Y, Z, aa, g, c, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, f, k, h, ao, r, ap, aq int32
	var s, ar, as, t, at, au, u, av, v, aw, ax, ay, az, aA, aB, d int32
	var w, aC, x, y, aD, l, aE, aF, aG, n, aH, aI, aJ, aK, aL, o int32
	var aM, aN, aO, aP, p, aQ, aR, aS, q, aT, aU, aV int32
	var z, A, B, C, D int64
	_, _ = L, U
	E = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if l0 == E {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	if l3|l1|l4 < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 715
	H = Fn2293(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < l4+l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 716
	J = Fn2293(m, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < l4+l3 {
		goto c
	}
	if l0 == l2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 718
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 2074469203968
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn25522(m, O+P<<3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 720
	if i == R {
		goto d
	}
	e = Fn1946(m, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 722
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 2074469203968
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = Fn25522(m, W+X<<3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 724
	if j == Z {
		goto d
	}
	g = b + 28
	c = Fn1946(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	if c == 0 {
		goto f
	}
	if e == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 729
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+12)))
	if ad&240 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 731
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+12)))
	if af&240 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 732
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ag = Fn25510(m, 82571160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = Fn25509(m, ag, ai+aj<<3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		f = l0
		goto j
	}
	am = Fn25607(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = am
j:
	if l4 < 1 {
		goto k
	}
	k = (f+15)&-4 + l1<<2
	h = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 733
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 734
	if l1 < 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ao <= l1+h {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 735
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	ap = Fn1943(m, c, r)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto m
	}
	s = h + 1
	if l4 != s {
		k = k + 4
		h = s
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	u = 740
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	av = Fn23114(m, l0)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(av)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ax = Fn23100(m, v)
	a = m.M
	if ax != 0 {
		d = aw
		goto o
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = base.I32_div_s(l2-aA, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(ay)
	d = 4
o:
	w = d + 11
	aC = base.I32_rem_u_s(w, d)
	x = d * l4
	if x == 0 {
		goto p
	}
	y = w - aC
	base.MemoryCopy(m, l2+y+d*l3, l0+y+d*l1, x)
p:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aD
	m.G0 = b + 64
	return
i:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 745
	q = Fn22911(m, 82581680)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 746
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	Fn1610(m, q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 747
	Fn22925(m, q)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 736
	Fn1609(m, l0, l1, l2, l3, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 737
	p = Fn22911(m, 82581680)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 738
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	Fn1610(m, p)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 739
	Fn22925(m, p)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn22930(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 725
	o = Fn22911(m, 82581680)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 726
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn1610(m, o)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 727
	Fn22925(m, o)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 751
	n = Fn22911(m, 82572704)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 752
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn1605(m, n, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 753
	Fn22925(m, n)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 748
	l = Fn22911(m, 82571680)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 749
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn1610(m, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 750
	Fn22925(m, l)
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	u = 744
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 741
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+12)))
	if as&240 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 743
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+12)))
	if au&240 == t {
		goto i
	}
	goto b
	goto b
}
func Fn2316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, Q, b, R, S, T, v, U, V, w, W, X, x, Y, Z, y int32
	var z, A, B, e, C, r, aa, ab, ac, i, ad, l, D, n, ae, af int32
	var f, ag, ah, ai, aj, ak, E, al, am, d, o, j, an, ao, g, s int32
	var c, ap, F, G, aq, p, ar, H, I, J, as, K, at, au, av, L int32
	var aw, ax, ay, az, aA, aB, k, aC, aD, aE, aF, q, t, aG, N, aH int32
	var aI, aJ, h, aK, u, aL, aM, aN, aO, aP, aQ int32
	var O int64
	P = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if l1 < P {
		goto f
	}
	switch l1 {
	case 0:
		goto g
	case 1:
		h = l0
		goto c
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33893
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	U = Fn2321(m, l0, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		h = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33894
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	W = Fn2321(m, l0, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		h = l0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 33895
	x = 0
	Y = Fn2322(m, l0, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto h
	}
	y = 0
	z = x
	A = y
	B = y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33909
	e = z + l1
	C = A + l1<<2
	r = B + 1
	aa = Fn2322(m, l0, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		z = e
		A = C
		B = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33910
	ac = 0
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == ac {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e < ad {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 33911
	l = e >> 5
	D = l + 1
	n = Fn22907(m, 82492552, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33912
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if l < 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if af <= l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32((n+15)&-4+l<<2))) = int32(1) << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33913
	f = Fn22911(m, 82594000)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -8589934591
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = base.I32_div_s(f-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	q = f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33916
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	t = Fn2324(m, l0, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33918
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == 0 {
		goto b
	}
	N = Fn2316(m, t, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33920
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	if q == 0 {
		goto b
	}
	aI = Fn2317(m, q, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	h = aI
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aK
	m.G0 = b + 32
	return h
d:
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
f:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33921
	u = Fn22911(m, 82581424)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33922
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn1605(m, u, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33923
	Fn22925(m, u)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	h = S
	goto c
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33915
	if e < 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aE <= e {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32((i+15)&-4+C)))
	q = aF
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33896
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	if E&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = E | 1
	Fn2308(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
l:
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	d = l0
	o = l1
	j = am
m:
	if o&1 == 0 {
		g = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33898
	if j == 0 {
		goto b
	}
	an = Fn2317(m, j, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = an
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33899
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33900
	c = Fn22911(m, 82594000)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33901
	G = Fn22907(m, 82492552, s<<1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33902
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	p = Fn2323(m, F, s, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33903
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == H {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if I != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33904
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	J = Fn22907(m, 82492552, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32((J+15)&-4))) = K
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = base.I32_div_s(c-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	k = c
e:
	if 3 < uint32(o) {
		d = k
		o = int32(uint32(o) >> 1)
		j = g
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33908
	if g == 0 {
		goto b
	}
	aC = Fn2317(m, g, k)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = aC
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33906
	aA = Fn2317(m, d, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = aA
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	L = 0
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = base.I32_div_s(c-ax, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aw+ay))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 33905
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	Fn2310(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = c
	goto e
}
func Fn3021(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d, o, s, w, A, E, I, N, R, V, Z, ad, ah, al, ap, at
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ax, aB, aF, aJ, aN, aR, aV, aZ, a3, a7, bb, bf, bj
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 50459
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn22911(m, 82627520)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50460
	c = Fn22911(m, 82645600)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50461
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3393(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50462
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50463
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	o = Fn3462(m, c, l, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50464
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = Fn3462(m, c, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50465
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	v = *(*int32)(unsafe.Add(a, _consts[19]))
	w = Fn3462(m, c, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50466
	y = *(*int32)(unsafe.Add(a, _consts[20]))
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	A = Fn3462(m, c, y, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50467
	C = *(*int32)(unsafe.Add(a, _consts[22]))
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	E = Fn3462(m, c, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50468
	G = *(*int32)(unsafe.Add(a, _consts[24]))
	H = *(*int32)(unsafe.Add(a, _consts[25]))
	I = Fn3462(m, c, G, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50469
	K = *(*int32)(unsafe.Add(a, _consts[26]))
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	N = Fn3462(m, c, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50470
	P = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = *(*int32)(unsafe.Add(a, _consts[29]))
	R = Fn3462(m, c, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50471
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	U = *(*int32)(unsafe.Add(a, _consts[31]))
	V = Fn3462(m, c, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50472
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	Z = Fn3462(m, c, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50473
	ab = *(*int32)(unsafe.Add(a, _consts[34]))
	ac = *(*int32)(unsafe.Add(a, _consts[35]))
	ad = Fn3462(m, c, ab, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50474
	af = *(*int32)(unsafe.Add(a, _consts[36]))
	ag = *(*int32)(unsafe.Add(a, _consts[37]))
	ah = Fn3462(m, c, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50475
	aj = *(*int32)(unsafe.Add(a, _consts[38]))
	ak = *(*int32)(unsafe.Add(a, _consts[39]))
	al = Fn3462(m, c, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50476
	an = *(*int32)(unsafe.Add(a, _consts[40]))
	ao = *(*int32)(unsafe.Add(a, _consts[41]))
	ap = Fn3462(m, c, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50477
	ar = *(*int32)(unsafe.Add(a, _consts[42]))
	as = *(*int32)(unsafe.Add(a, _consts[43]))
	at = Fn3462(m, c, ar, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50478
	av = *(*int32)(unsafe.Add(a, _consts[44]))
	aw = *(*int32)(unsafe.Add(a, _consts[45]))
	ax = Fn3462(m, c, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50479
	az = *(*int32)(unsafe.Add(a, _consts[46]))
	aA = *(*int32)(unsafe.Add(a, _consts[47]))
	aB = Fn3462(m, c, az, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50480
	aD = *(*int32)(unsafe.Add(a, _consts[48]))
	aE = *(*int32)(unsafe.Add(a, _consts[49]))
	aF = Fn3462(m, c, aD, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50481
	aH = *(*int32)(unsafe.Add(a, _consts[50]))
	aI = *(*int32)(unsafe.Add(a, _consts[51]))
	aJ = Fn3462(m, c, aH, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50482
	aL = *(*int32)(unsafe.Add(a, _consts[52]))
	aM = *(*int32)(unsafe.Add(a, _consts[53]))
	aN = Fn3462(m, c, aL, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50483
	aP = *(*int32)(unsafe.Add(a, _consts[54]))
	aQ = *(*int32)(unsafe.Add(a, _consts[55]))
	aR = Fn3462(m, c, aP, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50484
	aT = *(*int32)(unsafe.Add(a, _consts[56]))
	aU = *(*int32)(unsafe.Add(a, _consts[57]))
	aV = Fn3462(m, c, aT, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50485
	aX = *(*int32)(unsafe.Add(a, _consts[58]))
	aY = *(*int32)(unsafe.Add(a, _consts[59]))
	aZ = Fn3462(m, c, aX, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50486
	a1 = *(*int32)(unsafe.Add(a, _consts[60]))
	a2 = *(*int32)(unsafe.Add(a, _consts[61]))
	a3 = Fn3462(m, c, a1, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50487
	a5 = *(*int32)(unsafe.Add(a, _consts[62]))
	a6 = *(*int32)(unsafe.Add(a, _consts[63]))
	a7 = Fn3462(m, c, a5, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50488
	a9 = *(*int32)(unsafe.Add(a, _consts[64]))
	ba = *(*int32)(unsafe.Add(a, _consts[65]))
	bb = Fn3462(m, c, a9, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50489
	bd = *(*int32)(unsafe.Add(a, _consts[66]))
	be = *(*int32)(unsafe.Add(a, _consts[67]))
	bf = Fn3462(m, c, bd, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50490
	bh = *(*int32)(unsafe.Add(a, _consts[68]))
	bi = *(*int32)(unsafe.Add(a, _consts[69]))
	bj = Fn3462(m, c, bh, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 50491
	bl = Fn3713(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = bl
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = bn
	m.G0 = b + 32
	return
}
func Fn3634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, ar, b, as, o, at, i, au, av, aw, ax, c, w, d, x, p int32
	var y, O, z, P, Q, R, q, S, k, f, A, T, j, r, s, h int32
	var e, l, g, U, t, u, ay, V, W, az, aA, aB, aC, aD, X, aE int32
	var B, aF, C, aG, aH, aI, aJ, aK, Y, aL, aM, aN, aO, aP, Z, aQ int32
	var aR, aS, aT, aU, aa, D, ab, ac, ad, E, n, ae, v, F, G, H int32
	var aV, af, aW, aX, aY, aZ, a0, ag, ah, ai, aj, ak, a1, al, am, I int32
	var J, K, an, a2, ao, a3, a4, a5, ap, aq, a6, a7, a8, a9 int32
	var L int64
	N = 0
	ar = m.G0
	b = ar - 48
	m.G0 = b
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 3689376907271
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l0 == N {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 860
	at = *(*int32)(unsafe.Add(a, _consts[71]))
	if l1 != 0 {
		goto g
	}
	i = at
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	au = Fn25510(m, 82571160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = Fn22907(m, au, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if o < 2 {
		goto c
	}
	w = aw
	x = l0
	y = 1
	c = w
	d = x
	p = y
i:
	O = 1
	z = p << (uint(O) % 32)
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P < O {
		goto j
	}
	Q = 15
	R = -4
	q = (d + Q) & R
	S = (c + Q) & R
	k = P
	f = 0
	A = S
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 861
	T = f + p
	if k < T {
		goto l
	}
	j = T
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 862
	r = f + z
	if k < r {
		goto n
	}
	s = r
o:
	if f == j {
		E = f
		n = f
		goto f
	}
	h = f
	e = f
	l = A
	g = j
p:
	if g != s {
		goto q
	}
	if j <= e {
		goto e
	}
	U = 0
	t = U
	u = U
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 871
	if e < 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ay <= e+t {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(q+e<<2+u)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 872
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = h + t
	if W < 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az <= W {
		goto a
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = base.I32_div_s(c-aC, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aB+aD))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l+u))) = V
	X = t + 1
	if j-e != X {
		t = X
		u = u + 4
		goto r
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r < aj {
		k = aj
		f = r
		A = A + p<<3
		goto k
	}
j:
	if z < o {
		w = d
		x = c
		y = z
		c = w
		d = x
		p = y
		goto i
	}
	if c == l0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 873
	if c == ak {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 < 1 {
		goto c
	}
	al = 15
	am = -4
	I = (d + al) & am
	J = (c + al) & am
	K = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 874
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 875
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a2 <= K {
		goto a
	}
	ao = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	a5 = base.I32_div_s(d-a4, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a3+a5))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 873
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aq = K + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq < a6 {
		I = I + ap
		J = J + ap
		K = aq
		goto s
	}
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = a7
	m.G0 = b + 48
	return
a:
	Fn22930(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = l1
	goto h
b:
	return
l:
	j = k
	goto m
n:
	s = k
	goto o
f:
	if s <= n {
		goto e
	}
	ae = 2
	v = E
	F = S + E<<(uint(ae)%32)
	G = n
	H = q + n<<(uint(ae)%32)
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 869
	if n < 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aV <= G {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	if v < 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW <= v {
		goto a
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	a0 = base.I32_div_s(c-aZ, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aY+a0))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	ag = 1
	ah = 4
	ai = G + ag
	if s != ai {
		v = v + ag
		F = F + ah
		G = ai
		H = H + ah
		goto t
	}
	goto e
u:
	E = ad
	n = ab
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if e < 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE <= e {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(q+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	if g < 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF <= g {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(q+g<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 865
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 866
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH<<3)+104))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, i, B, C)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if 0 < aJ {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 867
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	if h < Y {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL <= h {
		goto a
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	aP = base.I32_div_s(c-aO, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aN+aP))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	D = e + 1
	ab = g
	ac = g
w:
	ad = h + 1
	if D != j {
		h = ad
		e = D
		l = l + 4
		g = ac
		goto p
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 868
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	if h < Z {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= h {
		goto a
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	aU = base.I32_div_s(c-aT, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aS+aU))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	aa = g + 1
	D = e
	ab = aa
	ac = aa
	goto w
}
func Fn3873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, G, b, H, I, J, g, j, K, c, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, o, ad, p, ae, af int32
	var ag, q, ah, ai, aj, h, k, ak, al, am, an, ao, r, ap, l, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, s, aA, t, aB, aC, aD, aE int32
	var aF, aG, u, aH, v, aI, aJ, d, f, aK, aL, w, x, y, i, aM int32
	var aN, n, aO, aP, aQ, aR, aS, aT, e, z, A, aU, aV, B, aW, aX int32
	var C, aY, aZ, a0, D, a1, a2, a3, a4, a5 int32
	var E, a6 int64
	_, _, _, _ = F, aP, aW, aZ
	F = 0
	E = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 71571335020548
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	Fn3885(m, l0, l1, 423)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16665
	Fn3886(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16666
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16667
	if j < 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if K <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+j<<2)))
	if c != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 16671
	L = Fn22911(m, 82671296)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = L
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16673
	Fn4042(m, h, l1, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 16674
	Fn22925(m, h)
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
d:
	Fn22930(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16685
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn22911(m, 82569200)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16686
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1584(m, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w&4 == 0 {
		e = d
		z = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16687
	if l2 == 4 {
		goto i
	}
	x = 3448
j:
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	i = Fn22911(m, 82569200)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16688
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1584(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16689
	n = Fn1572(m, i, y)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16691
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	aP = Fn1572(m, n, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 16692
	aR = Fn1573(m, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = aR
	z = aT
h:
	if z&32 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16693
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16694
	A = Fn1709(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aV <= A {
		goto e
	}
	B = A
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16696
	aW = Fn1586(m, f, 48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	C = B + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C < aY {
		B = C
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16697
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	aZ = Fn1723(m, f, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 16698
	D = Fn1573(m, f)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16699
	Fn3880(m, l0, l3, D)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = a3
	m.G0 = b + 32
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16683
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(aE+aF<<3)+16))
	if aG&-2 == 746 {
		v = c
		goto m
	}
	u = Fn25607(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	v = u
m:
	a6 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 16684
	aI = Fn22944(m, a6, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16680
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+16))
	if az&-2 == 738 {
		t = c
		goto o
	}
	s = Fn25607(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	t = s
o:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 16681
	aC = Fn22943(m, aB, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16677
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+16))
	if ao&-2 == 748 {
		l = c
		goto q
	}
	r = Fn25607(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	l = r
q:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+128))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 16678
	av = Fn22943(m, at&65535, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = av
	goto c
f:
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if Q&-2 == 746 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if T&-2 == 738 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if W&-2 == 748 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if base.B2i32(Z&-2 == 742) == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16669
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+16))
	if ac&-2 == 742 {
		p = c
		goto s
	}
	o = Fn25607(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = o
s:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 16670
	af = Fn22943(m, ae, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = af
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16671
	q = Fn22911(m, 82671296)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16672
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	ai = Fn1944(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = q
	k = ai
	goto g
i:
	x = 9028
	goto j
}
func Fn5064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, b, H, I, c, J, K, d, L, k, N, h, O, P, Q int32
	var R, S, T, U, V, u, W, v, X, Y, l, Z, f, i, n, aa int32
	var w, ab, x, ac, y, ad, ae, o, af, ag, ah, g, ai, z, aj, ak int32
	var al, e, am, an, ao, ap, aq, ar, as, at, au, av, p, aw, ax, ay int32
	var A, q, az, aA, aB, aC, r, aD, j, B, aE, aF, aG, aH, s, aI int32
	var aJ, aK, aL, t, aM, aN, aO, aP, aQ, aR int32
	var C, D, E int64
	F = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	if l0 == F {
		goto e
	}
	if 256 <= uint32(l1) {
		goto f
	}
	I = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1848
	c = Fn22911(m, 82724104)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1849
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn5065(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1850
	d = Fn22911(m, 82721176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if l1&16 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	h = l0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1854
	O = Fn1709(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn22907(m, 82491784, O+2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = base.I32_div_s(d-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1855
	u = Fn1707(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1856
	X = Fn1709(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1857
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	Fn1608(m, u, l, v, l, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1858
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1859
	n = i + -1
	if n < 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aa <= n {
		goto c
	}
	w = (f + 13) & -2
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(w+n<<1))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1860
	if uint32(i) < 2 {
		goto c
	}
	x = i + -2
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ac <= x {
		goto c
	}
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(w+x<<1))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1861
	Fn4973(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1862
	Fn4973(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = base.I32_div_s(c-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1863
	g = Fn5067(m, c, -1, l1, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	z = 0
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	al = base.I32_div_s(c-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1865
	if e == z {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if am != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if an != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if ao != ap {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aq != 0 {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ar == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1867
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(as+at<<3)+100))
	m.T0[au].(func(*base.Module, int32))(m, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if p == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1868
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	aw = Fn3713(m, p)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = aw
k:
	q = 0
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = base.I32_div_s(c-aA, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aC
	m.G0 = b + 48
	return c
c:
	Fn22930(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1845
	t = Fn22911(m, 82573472)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1846
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	aN = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn1605(m, t, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1847
	Fn22925(m, t)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1873
	s = Fn22911(m, 82572704)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1874
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	aJ = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn1605(m, s, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1875
	Fn22925(m, s)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1851
	k = Fn5066(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1852
	if k == 0 {
		goto b
	}
	h = k
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1869
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	r = Fn22911(m, 82720656)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1870
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1871
	B = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	aE = *(*int32)(unsafe.Add(a, _consts[75]))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+60))
	Fn4976(m, r, aE, B, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1872
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn22925(m, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ay = *(*int32)(unsafe.Add(a, _consts[76]))
	A = ay
	goto k
}
func Fn5371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ai, b, S, w, x, y, z, A, B, C, D, E, aj, T, ak int32
	var U, V, s, F, G, H, W, X, Y, i, d, j, t, e, f, g int32
	var k, I, J, K, al, am, u, L, an, ao, ap, aq, ar, as, Z, aa int32
	var at, au, ab, av, N, l, h, n, O, o, p, q, r, aw, ac, ax int32
	var ay, v, az, ad, P, aA, aB, aC, aD, ae, af, Q, ag, ah, aE, R int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO int64
	_, _ = aj, ap
	c = 0
	ai = m.G0
	b = ai - 240
	m.G0 = b
	S = -1
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
f:
	switch S + -1 {
	case 0:
		s = w
		F = x
		G = y
		H = z
		goto g
	case 1:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	aj = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = T
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ak != 0 {
		ab = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 16
	U = b + 16
	V = b + 12
	if V == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	s = 0
	F = b + 180
	G = b + 188
	H = l0 + 12
g:
	if s != 0 {
		N = s
		l = F
		h = G
		n = H
		O = A
		o = B
		p = C
		q = D
		r = E
		goto j
	}
	W = 0
	X = W
	Y = s
	i = F
	d = G
	j = H
	t = base.B2i32(l1 == W)
	e = b + 196
	f = b + 204
	g = b + 200
	k = l0 + 8
k:
	I = X
	J = Y
d:
	switch I {
	case 0:
		goto l
	default:
	}
	if J == 0 {
		goto m
	}
	N = J
	l = i
	h = d
	n = j
	O = t
	o = e
	p = f
	q = g
	r = k
j:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(aw)+164))
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if N == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = n
	ax = O & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+211)) = uint8(ax)
	Fn95(m, ac, N)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aD = int32(m.ExcTag)
	aO = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aD == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return 0
c:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 240
	return av
h:
	X = 1
	Y = w
	i = x
	d = y
	j = z
	t = A
	e = B
	f = C
	g = D
	k = E
	goto k
i:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	I = 0
	goto d
q:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ab = au
	goto c
l:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 42642
	if K != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = j
	al = t & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+211)) = uint8(al)
	Fn22909(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = j
	u = t & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+211)) = uint8(u)
	L = Fn1642(m, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if L == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = 42644
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+211)) = uint8(u)
	Fn22909(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+211)) = uint8(u)
	ap = Fn5372(m, l1, L)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+164))
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 16
	Z = b + 16
	aa = b + 12
	if aa != 0 {
		*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 2
		*(*int32)(unsafe.Add(a, uint32(Z))) = aa
		I = 1
		J = 0
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = n
	v = O & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+211)) = uint8(v)
	az = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = az
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 42645
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+211)) = uint8(v)
	P = Fn22911(m, 82580040)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 42646
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+211)) = uint8(v)
	Fn1828(m, P, ad)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 42647
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+211)) = uint8(v)
	Fn22925(m, P)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
o:
	ae = int32(aO)
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = b + 12
	ah = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ah == 0 {
		goto e
	}
	if ag == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aE == ag {
		goto t
	}
	R = 0
u:
	if R != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(b)+236))
		aG = *(*int32)(unsafe.Add(a, uint32(b)+232))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+228))
		aI = *(*int32)(unsafe.Add(a, uint32(b)+224))
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
		aK = *(*int32)(unsafe.Add(a, uint32(b)+216))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+212))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+211)))
		S = R
		w = af
		x = aH
		y = aG
		z = aF
		A = aM
		B = aL
		C = aK
		D = aJ
		E = aI
		goto f
	}
	Fn95(m, Q, af)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	R = ah
	goto u
}
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, H, b, I, j, t, k, J, K, L, N, O, P, Q, c, R int32
	var u, v, d, w, x, y, S, z, T, U, V, W, e, X, Y, A int32
	var Z, aa, ab, ac, ad, f, ae, B, af, ag, ah, ai, aj, l, ak, al int32
	var am, an, g, ao, n, ap, aq, ar, as, at, o, p, au, av, aw, C int32
	var q, ax, h, ay, az, aA, i, aB, D, aC, aD, aE, E, aF, F, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, r, aP, aQ int32
	var G int64
	_, _ = U, aD
	s = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 416444323987462
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == s {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96962
	t = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96963
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	k = Fn18079(m, l4, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	K = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if K != 0 {
		goto g
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[77]))
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = base.I32_div_s(l0-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = N
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96965
	c = Fn22911(m, 82771040)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416440029020161
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if d == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	w = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96968
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	y = Fn18078(m, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96969
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = Fn5765(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96970
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 677801673883648
	Fn6048(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	A = 2048
	Z = base.I32_div_s(c-Y, A)
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = base.I32_div_s(c-ac, A)
	*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	f = Fn4163(m, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96972
	if f == B {
		l = u
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+16))
	if 4294967293 < uint32(ah+-5065) {
		l = f
		goto c
	}
	ai = Fn25607(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = ai
c:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = base.I32_div_s(c-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96973
	g = Fn4163(m, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96974
	if g == n {
		o = n
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+16))
	if uint32(ar+-4609) < 2 {
		o = g
		goto d
	}
	as = Fn25607(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = as
d:
	p = 0
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = base.I32_div_s(c-av, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96975
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416435734052865
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	if q == p {
		goto b
	}
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96977
	h = *(*int32)(unsafe.Add(a, uint32(q)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == ax {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+128))
	i = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96978
	if i == D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96979
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(aC == 0) == 0 {
		r = i
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96980
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 106054
	E = Fn9665(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 106055
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	F = Fn6049(m, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96981
	Fn6050(m, l0, F)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96982
	Fn6051(m, l0, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if l3 == 0 {
		goto h
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(aK)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96983
	aL = Fn8460(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = aL
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aP
	m.G0 = b + 64
	return r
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96984
	aN = Fn8461(m)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		r = aN
		goto e
	}
a:
	return 0
}
func Fn6070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var G, H, b, I, r, J, K, L, N, O, P, Q, f, R, k, S int32
	var d, s, T, U, V, W, X, Y, c, l, Z, g, aa, ab, t, e int32
	var ac, u, v, n, ad, ae, af, h, ag, w, ah, ai, aj, ak, al, o int32
	var x, am, an, ao, i, ap, aq, ar, as, at, au, p, y, av, aw, ax int32
	var j, ay, z, az, aA, aB, aC, aD, q, A, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, B, aO, aP, aQ, C, aR, D, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, E, a0, a1 int32
	var F int64
	_, _ = G, aP
	G = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = F
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	r = b + 12
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if J != 0 {
		f = r
		goto g
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = base.I32_div_s(l0-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = L
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97061
	R = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416435734052865
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	if k == R {
		goto b
	}
	S = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	d = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if d == S {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(s+T<<3)+16))
	if U&-2 != 5058 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97063
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(s+V<<3)+16))
	if W&-2 == 5058 {
		c = d
		goto h
	}
	X = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97064
	l = Fn6049(m, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97066
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l == 0 {
		goto b
	}
	g = Fn6061(m, l, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97067
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	ab = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416440029020161
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e == ab {
		goto b
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97069
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	u = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if c == ac {
		goto b
	}
	n = 0
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = base.I32_div_s(c-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97070
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	h = Fn4163(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97071
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	w = 0
	if h == w {
		o = w
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+16))
	if uint32(aj+-3061) < 2 {
		o = h
		goto d
	}
	ak = Fn25607(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = ak
d:
	x = 0
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = base.I32_div_s(c-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97072
	i = Fn4163(m, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97073
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		p = n
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+16))
	if uint32(as+-3061) < 2 {
		p = i
		goto e
	}
	at = Fn25607(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = at
e:
	y = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = base.I32_div_s(c-aw, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(av+ax))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97074
	j = Fn4163(m, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97075
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	z = 0
	if j == z {
		q = z
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+16))
	if uint32(aB+-3061) < 2 {
		q = j
		goto f
	}
	aC = Fn25607(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	q = aC
f:
	A = 0
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = base.I32_div_s(c-aF, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aE+aG))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97076
	if g == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97077
	aH = Fn6071(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto i
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = base.I32_div_s(c-aL, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aK+aM))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
i:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(aN)
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97078
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn6044(m, l0, B)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 97079
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 106054
	C = Fn9665(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 106055
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	D = Fn6049(m, C)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97080
	Fn6050(m, l0, D)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 97081
	aV = Fn8460(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	E = aV
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = a0
	m.G0 = b + 64
	return E
b:
	Fn22909(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97082
	aX = *(*int32)(unsafe.Add(a, _consts[78]))
	aY = Fn8458(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		E = aY
		goto j
	}
a:
	return 0
}
func Fn7044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, b, H, t, k, I, J, K, u, L, c, N, v, l, O int32
	var P, Q, w, R, f, S, n, T, U, V, W, x, X, h, Y, e int32
	var Z, y, aa, o, z, p, ab, i, ac, ad, ae, af, A, ag, d, ah int32
	var ai, aj, ak, al, B, am, q, C, r, an, j, ao, ap, aq, ar, D int32
	var as, g, at, au, av, s, aw, ax, ay, az, aA, aB, aC int32
	var E int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN float64
	F = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 201498
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if l1 == F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201499
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+184))
	u = m.T0[K].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201501
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if k == 0 {
		goto b
	}
	c = Fn6875(m, k, t, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201502
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+184))
	w = m.T0[Q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	if l == 0 {
		goto b
	}
	f = Fn6875(m, l, v, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201505
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(V+T<<3)+184))
	x = m.T0[W].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	if n == 0 {
		goto b
	}
	h = Fn6611(m, n, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if Z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201509
	if e == 0 {
		goto b
	}
	y = Fn6753(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201511
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if o == 0 {
		goto b
	}
	p = Fn6753(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201513
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if p == 0 {
		goto b
	}
	i = Fn17739(m, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201515
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+112))
	A = m.T0[af].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201516
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	d = Fn6906(m, y, z, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201517
	if c == 0 {
		goto b
	}
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201518
	if d == 0 {
		goto b
	}
	aE = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201519
	Fn6907(m, d, aD, aE)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201520
	aF = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn6907(m, d, float64(0), aF)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201521
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201522
	if h == 0 {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201523
	aH = *(*float64)(unsafe.Add(a, uint32(h)+16))
	Fn6907(m, d, float64(0), base.F64_add(aG, base.F64_mul(aH, float64(0.5))))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201524
	aJ = *(*float64)(unsafe.Add(a, uint32(f)+16))
	aK = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn6907(m, d, aI, base.F64_add(aJ, base.F64_mul(aK, float64(0.5))))
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = d
d:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201538
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+120))
	m.T0[az].(func(*base.Module, int32, int32))(m, l1, s)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	m.G0 = b + 48
	return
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
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201526
	if e == 0 {
		goto b
	}
	B = Fn6753(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201528
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	if q == 0 {
		goto b
	}
	r = Fn6753(m, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if r == 0 {
		goto b
	}
	j = Fn17739(m, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201532
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+108))
	D = m.T0[ar].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	g = Fn6906(m, B, C, D)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201534
	if c == 0 {
		goto b
	}
	aL = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201535
	if g == 0 {
		goto b
	}
	aM = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201536
	Fn6907(m, g, aL, aM)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201537
	aN = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn6907(m, g, float64(0), aN)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	s = g
	goto d
}
func Fn7105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, U, V, W, X, e, Y, f, Z, n, o, aa, ab, ac int32
	var ad, ae, g, af, A, B, p, h, ag, ah, ai, q, aj, r, s, ak int32
	var C, D, E, t, F, al, u, G, v, am, an, ao, ap, i, aq, ar int32
	var as, at, H, au, w, av, I, J, c, aw, K, ax, ay, az, aA, j int32
	var aB, aC, aD, aE, k, aF, x, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR int32
	var L int64
	var aS, N, O, y, P, aT, d, aU, l, Q, R, z float64
	S = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 899391921586180
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if l1 == S {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209407
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+184))
	e = m.T0[X].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209408
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn7103(m, l0, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209410
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	o = Fn6611(m, n, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209412
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	aS = *(*float64)(unsafe.Add(a, uint32(o)+40))
	if base.F64_eq(aS, float64(2.2250738585072014e-308)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209413
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+ab<<3)+108))
	g = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if f == 0 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209415
	O = *(*float64)(unsafe.Add(a, uint32(f)+16))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if g == A {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(g)+16))
	P = *(*float64)(unsafe.Add(a, uint32(g)+8))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209416
	if p == B {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209418
	h = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+228))
	q = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209420
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		goto b
	}
	s = Fn7092(m, r, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209421
	if s == C {
		goto b
	}
	aT = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209422
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if q == D {
		goto b
	}
	d = base.F64_add(N, float64(12))
	aU = *(*float64)(unsafe.Add(a, uint32(q)+8))
	l = base.F64_add(aT, aU)
	if base.F64_ne(d, d) != 0 {
		R = d
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto c
	}
	z = l
f:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209424
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == E {
		goto b
	}
	F = Fn6602(m, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209426
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	if u == 0 {
		goto b
	}
	v = Fn6602(m, u)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209428
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<3)+224))
	i = m.T0[ap].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209430
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+108))
	H = m.T0[at].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209431
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	w = Fn6906(m, F, G, H)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209433
	J = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	if w == I {
		goto b
	}
	c = Fn6899(m, w, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209434
	if c == K {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209435
	Fn6907(m, c, N, O)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209436
	Fn6907(m, c, z, O)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209437
	Fn6907(m, c, z, y)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209438
	Fn6907(m, c, P, y)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209439
	j = Fn22911(m, 83039216)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_add(y, float64(-12))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209441
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)+192))
	k = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209442
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	x = Fn22911(m, 83113704)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209443
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	Fn13724(m, x, float64(5), float64(12))
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209445
	if k == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(aI+aJ<<3)+120))
	m.T0[aK].(func(*base.Module, int32, int32))(m, k, x)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 209446
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aM+aN<<3)+120))
	m.T0[aO].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aQ
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	z = R
	goto f
c:
	if base.F64_ge(d, l) != 0 {
		goto g
	}
	Q = l
h:
	R = Q
	goto d
g:
	Q = d
	goto h
}
func Fn7286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, S, b, T, U, V, W, d, X, k, y, Y, l, z, f, Z int32
	var aa, ab, ac, g, ad, ae, af, ag, A, ah, n, ai, B, C, o, aj int32
	var D, E, ak, c, al, F, p, q, r, am, G, an, H, ao, e, ap int32
	var I, h, aq, s, t, u, ar, v, w, i, as, J, K, L, at, x int32
	var au, av, aw, ax, ay, az, aA, aB, aC int32
	var j int64
	var aD, aE, aF, aG, aH, aI, N, aJ, aK, aL, O, P, Q float64
	R = 0
	S = m.G0
	b = S - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 877380214194184
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if l1 == R {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204282
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+184))
	d = m.T0[W].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204284
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	y = Fn6602(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204286
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if l == 0 {
		goto b
	}
	f = Fn6602(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204288
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+224))
	g = m.T0[ac].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204290
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+108))
	A = m.T0[ag].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204291
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	n = Fn6906(m, y, z, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204293
	C = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if n == B {
		goto b
	}
	o = Fn6899(m, n, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204294
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	E = Fn6598(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	if o == 0 {
		goto b
	}
	c = Fn6901(m, o, D, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204297
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204299
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == 0 {
		goto b
	}
	r = Fn7257(m, q, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204300
	G = Fn7283(m, l0, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	H = Fn7284(m, l0, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204302
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204303
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = Fn12188(m, l2, G)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204304
	if l3 == I {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204305
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	h = Fn12188(m, l3, H)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204306
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204308
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t == 0 {
		goto b
	}
	u = Fn6611(m, t, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204309
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204311
	w = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	if w == 0 {
		goto b
	}
	i = Fn6611(m, w, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204312
	if e == J {
		goto b
	}
	aD = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204313
	if i == 0 {
		goto b
	}
	aE = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204314
	if h == 0 {
		goto b
	}
	aF = *(*float64)(unsafe.Add(a, uint32(i)+16))
	aG = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204315
	aH = *(*float64)(unsafe.Add(a, uint32(h)+16))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	if u == K {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204316
	aI = *(*float64)(unsafe.Add(a, uint32(u)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if c == L {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204317
	N = base.F64_add(aE, base.F64_mul(aF, float64(0.5)))
	Fn6907(m, c, aD, N)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(i)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(e)+8))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204318
	if r == x {
		goto b
	}
	aL = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204319
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	O = float64(0.5)
	P = base.F64_add(base.F64_add(base.F64_add(aK, base.F64_mul(aJ, O)), base.F64_mul(aL, O)), float64(12))
	Fn6907(m, c, P, N)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204320
	Q = base.F64_add(aH, base.F64_mul(aI, float64(0.5)))
	Fn6907(m, c, P, Q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204321
	Fn6907(m, c, aG, Q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204322
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+120))
	m.T0[az].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	m.G0 = b + 48
	return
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
	return
}
func Fn7388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, b, O, g, P, Q, w, k, l, R, x, S, y, T, e int32
	var U, z, A, V, n, f, W, X, Y, i, Z, aa, ab, ac, o, B int32
	var C, ad, D, d, E, ae, af, ag, p, ah, q, F, G, ai, aj, ak int32
	var al, r, am, H, an, c, ao, ap, aq, ar, as, at, au, av, s, aw int32
	var ax, j, ay, az, aA, aB, aC, I, aD, aE, h, aF, J, aG, aH, aI int32
	var t, aJ, K, u, aK, aL, aM, aN int32
	var v, aO, aP float64
	_ = aB
	L = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	base.MemoryFill(m, b+28, L, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203180
	g = Fn22911(m, 82646704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203181
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn3419(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203184
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		goto b
	}
	l = Fn17649(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203185
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	x = Fn6990(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203187
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	if l == 0 {
		goto b
	}
	y = Fn17680(m, l, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203188
	e = Fn22911(m, 82823488)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203189
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	Fn7389(m, e, z, w, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203191
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if n == 0 {
		goto b
	}
	f = Fn3477(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203193
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(X < Y) == 0 {
		goto c
	}
	v = float64(0)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203194
	i = Fn3478(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203195
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203196
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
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
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203210
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	h = Fn6855(m, l1, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203211
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203212
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH<<3)+228))
	t = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203213
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	if t == 0 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203215
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	if e == K {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4618441417868443648
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203216
	u = Fn22911(m, 82796664)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203217
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	Fn6690(m, u, e, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aM
	m.G0 = b + 64
	return u
e:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+16))
	if base.B2i32(uint32(o+-5771) < 2064)&base.B2i32(uint32(o+-7641) < 4294965510)&base.B2i32(uint32(o+-7833) < 4294967128) == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	d = i
	E = B
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203197
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+228))
	p = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203198
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203199
	F = *(*int32)(unsafe.Add(a, uint32(q)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = Fn9667(m, y, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203200
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+208))
	r = m.T0[al].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203202
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	if r == 0 {
		goto b
	}
	H = Fn6204(m, r, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203203
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	c = Fn22911(m, 82823752)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203204
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = base.I32_div_s(c-ar, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aq+as))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203205
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(at+au<<3)+208))
	s = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203206
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	if s == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = 0
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = base.I32_div_s(c-az, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ay+aA))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203208
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	if g == j {
		goto b
	}
	aB = Fn3413(m, g, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203209
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	if p == I {
		goto b
	}
	aO = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203193
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aD < aE {
		v = base.F64_add(v, aO)
		goto d
	}
	goto c
f:
	C = Fn25607(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203196
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	if C == 0 {
		goto b
	}
	d = C
	E = D
	goto g
}
func Fn7492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, J, b, K, L, N, O, h, P, Q, R, S, q, i, T, r int32
	var d, U, V, s, e, W, X, Y, Z, t, aa, ab, ac, ad, u, ae int32
	var v, f, af, ag, ah, ai, w, aj, ak, al, am, x, an, ao, ap, aq int32
	var ar, y, as, z, at, au, A, av, j, aw, ax, ay, k, B, az, aA int32
	var aB, C, aC, aD, D, aE, aF, aG, l, aH, E, F, aI, g, aJ, aK int32
	var aL, aM, G, aN, aO, H, n, aP, o, aQ, aR, c, aS, I, aT, aU int32
	var aV, aW, aX int32
	var aY float64
	_ = aD
	p = 0
	J = m.G0
	b = J - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	base.MemoryFill(m, b+28, p, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208852
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208853
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+196))
	h = m.T0[O].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208854
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if Q&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208856
	S = 0
	q = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if h == S {
		goto b
	}
	i = Fn17680(m, h, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208857
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208859
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if i == 0 {
		goto b
	}
	d = Fn18002(m, i, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208860
	V = 0
	s = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if d == V {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208861
	e = Fn17681(m, d, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208862
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+176))
	t = m.T0[Z].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208864
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if e == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+100))
	u = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208865
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	f = Fn17681(m, d, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208866
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+176))
	w = m.T0[ai].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208868
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	if f == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+100))
	x = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208869
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+176))
	y = m.T0[ar].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208870
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	z = Fn17976(m, d, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208871
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	aY = Fn17892(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208872
	A = Fn17999(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208873
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	j = Fn18269(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if ax&1 != 0 {
		goto d
	}
	Fn17532(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208875
	k = 0
	B = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+192))
	C = m.T0[aB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, B, k, k, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208876
	aD = 0
	D = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aE+aF<<3)+140))
	l = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, z, C, D)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208878
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	if l == 0 {
		goto b
	}
	F = Fn12890(m, l, E)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208879
	g = Fn22911(m, 83058936)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208880
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aK+aL<<3)+112))
	G = m.T0[aM].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208881
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	Fn12462(m, g, F, A, G)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208882
	n = Fn22911(m, 83060304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208883
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	o = Fn22911(m, 82830248)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208884
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn12507(m, n, g, o, j)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208885
	c = Fn22911(m, 83341016)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208886
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4616189618054758400
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 5
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	aV = base.I32_div_s(c-aU, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aT+aV))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aW
	m.G0 = b + 64
	return c
b:
	Fn22909(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn8008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, b, ac, ad, ae, l, af, ag, n, o, ah, ai, C, aj, ak int32
	var al, D, am, E, p, an, q, F, G, ao, r, e, ap, aq, ar, g int32
	var as, H, at, au, av, aw, ax, h, s, I, J, t, ay, K, az, L int32
	var i, aA, aB, aC, aD, f, aE, N, aF, aG, aH, aI, O, aJ, aK, u int32
	var aL, aM, v, aN, aO, w, aP, aQ, x, aR, aS int32
	var P, Q int64
	var R, S, c, d, aT, j, T, U, V, k, W, X, Y, aU, y, z float64
	var A, B, Z float64
	_, _ = aa, ai
	aa = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ae = *(*int32)(unsafe.Add(a, _consts[88]))
	if ad == ae {
		goto e
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165475
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	af = Fn3474(m, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165477
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	o = Fn17649(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 710696828403712
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if aj&1 != 0 {
		D = C
		goto l
	}
	Fn18312(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	D = al
l:
	am = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165480
	E = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	if o == am {
		goto b
	}
	p = Fn17680(m, o, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165481
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165483
	F = *(*int32)(unsafe.Add(a, uint32(q)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if p == 0 {
		goto b
	}
	G = Fn17976(m, p, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165485
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if r == 0 {
		goto b
	}
	e = Fn3477(m, r)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165486
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165487
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aq < ar {
		goto m
	}
	R = float64(0)
	A = R
	B = R
n:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aJ = *(*int32)(unsafe.Add(a, _consts[90]))
	if O == aJ {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, _consts[91]))
	if O == aK {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165499
	u = Fn22911(m, 83101624)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Fn13485(m, u, B, base.F64_add(A, float64(20)))
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	x = u
g:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aR
	m.G0 = b + 64
	return x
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165503
	w = Fn22911(m, 83101624)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	Z = float64(0)
	Fn13485(m, w, Z, Z)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		x = w
		goto g
	}
a:
	return 0
m:
	S = float64(0)
	c = S
	d = S
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165488
	g = Fn3478(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	H = 0
	if g == H {
		h = H
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(at+au<<3)+16))
	if 4294967293 < uint32(av+-5681) {
		h = g
		goto h
	}
	aw = Fn25607(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = aw
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165490
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165491
	I = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	t = Fn12457(m, I, J)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165494
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	az = 0
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if t == az {
		goto b
	}
	i = Fn12499(m, t, G, L, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165496
	if i == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(aB+aC<<3)+152))
	f = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, i, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aF = *(*int32)(unsafe.Add(a, _consts[90]))
	if N == aF {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, _consts[91]))
	if N == aG {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165497
	if f == 0 {
		goto b
	}
	aT = *(*float64)(unsafe.Add(a, uint32(f)+8))
	j = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_ne(c, c) != 0 {
		U = c
		goto j
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto c
	}
	V = j
p:
	y = V
	z = base.F64_add(d, base.F64_add(base.F64_add(base.F64_add(aT, float64(12)), float64(5)), float64(15)))
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165487
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aH < aI {
		c = y
		d = z
		goto o
	}
	A = y
	B = z
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165498
	if f == 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(d, d) != 0 {
		X = d
		goto k
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto d
	}
	Y = k
r:
	aU = *(*float64)(unsafe.Add(a, uint32(f)+16))
	y = base.F64_add(c, base.F64_add(aU, float64(15)))
	z = Y
	goto q
j:
	V = U
	goto p
c:
	if base.F64_ge(c, j) != 0 {
		goto s
	}
	T = j
t:
	U = T
	goto j
s:
	T = c
	goto t
k:
	Y = X
	goto r
d:
	if base.F64_ge(d, k) != 0 {
		goto u
	}
	W = k
v:
	X = W
	goto k
u:
	W = d
	goto v
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165501
	v = Fn22911(m, 83101624)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165502
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	Fn13485(m, v, base.F64_add(base.F64_add(base.F64_add(B, float64(12)), float64(5)), float64(20)), A)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	x = v
	goto g
}
func Fn8098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 float64, l6 int32) {
	a := m.M
	var E, F, b, G, p, H, I, d, k, J, K, q, L, N, O, P int32
	var e, Q, r, R, S, T, U, f, V, l, W, s, X, t, Y, u int32
	var Z, aa, ab, g, ac, v, ad, ae, af, ag, c, ah, ai, aj, ak, al int32
	var am, an, ao, h, ap, w, aq, ar, as, at, i, au, n, av, x, aw int32
	var y, ax, z, ay, az, aA, j, aB, A, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK int32
	var B int64
	var C, D, o float64
	_ = E
	E = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 786670504902660
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	if p&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = p | 1
	Fn8139(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183162
	I = 0
	d = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if l6 == I {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183163
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183164
	if k < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J <= k {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+k<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	switch K + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183199
	Fn8140(m, b, l1, l2, l3, l4, l5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aI
	m.G0 = b + 32
	return
a:
	return
d:
	Fn22930(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183200
	Fn8140(m, b, l1, l2, l3, l4, l5)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183180
	c = Fn22911(m, 83119808)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183181
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn13868(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183182
	D = base.F64_mul(l5, float64(-0.5))
	Fn13873(m, c, float64(0), D)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183183
	o = base.F64_mul(l5, float64(0.5))
	Fn13873(m, c, D, o)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183184
	Fn13873(m, c, o, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183185
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183186
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+192))
	h = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 183187
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183188
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	w = Fn12321(m, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183190
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if h == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+192))
	i = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, w)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183191
	n = Fn12063(m, l3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183192
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	x = Fn12062(m, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183194
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if n == 0 {
		goto b
	}
	y = Fn12026(m, n, x)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183196
	if i == z {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+192))
	j = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, i, y)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183198
	if j == A {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)+120))
	m.T0[aE].(func(*base.Module, int32, int32))(m, j, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183165
	q = Fn13684(m, l5, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183166
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183167
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+192))
	e = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 183168
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183169
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	r = Fn12321(m, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183171
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if e == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+192))
	f = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183172
	C = base.F64_mul(l5, float64(0.5))
	l = Fn12063(m, base.F64_sub(l3, C))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183173
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	s = Fn12062(m, base.F64_sub(l4, C))
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183175
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if l == 0 {
		goto b
	}
	t = Fn12026(m, l, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183177
	if f == u {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+192))
	g = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, f, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183179
	if g == v {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+120))
	m.T0[af].(func(*base.Module, int32, int32))(m, g, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, J, b, K, j, L, N, O, P, Q, d, R, k, S, l, T int32
	var U, n, V, W, o, X, p, A, e, Y, q, r, Z, g, aa, ab int32
	var ac, s, ad, ae, af, ag, ah, t, c, ai, B, C, aj, u, ak, al int32
	var am, an, ao, ap, aq, v, w, x, f, ar, as, at, au, av, aw, D int32
	var ax, E, ay, az, aA, aB, aC, F, aD, aE, aF, aG, G, aH, aI, aJ int32
	var aK, y, aL, aM, aN, H, aO, aP, h, aQ int32
	var z, I int64
	_, _, _ = ae, at, av
	i = 0
	J = m.G0
	b = J - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	j = b + 24
	base.MemoryFill(m, j, i, int32(40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79655
	if l1 == i {
		d = i
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if O&-2 == 1468 {
		d = l1
		goto d
	}
	P = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79656
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79657
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	R = *(*int32)(unsafe.Add(a, _consts[95]))
	k = Fn15667(m, l3, R, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79658
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = Fn8171(m, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79659
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	U = *(*int32)(unsafe.Add(a, _consts[96]))
	n = Fn15667(m, l3, U, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79660
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	o = Fn15667(m, l3, W, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79661
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79662
	p = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79663
	A = *(*int32)(unsafe.Add(a, uint32(p)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	e = Fn8163(m, o, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79664
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q != 0 {
		goto e
	}
	if l != 0 {
		t = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79665
	r = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79666
	Z = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	g = Fn22911(m, 82569200)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79667
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn1584(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79668
	ac = *(*int32)(unsafe.Add(a, _consts[98]))
	s = Fn1572(m, g, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79670
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	if s == 0 {
		goto b
	}
	ae = Fn1626(m, s, Z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79671
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ag = Fn1573(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = ag
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79672
	c = Fn22911(m, 82844344)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	C = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79673
	Fn7954(m, c, t, C, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79674
	Fn8166(m, e, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79675
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	al = Fn18063(m, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = base.I32_div_s(c-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = al
g:
	if n == 0 {
		goto h
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79676
	w = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if w == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79677
	x = *(*int32)(unsafe.Add(a, uint32(w)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	f = Fn22911(m, 82569200)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79678
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn1584(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79679
	at = Fn1586(m, f, 35)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79680
	av = Fn1572(m, f, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79681
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	D = Fn1573(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79683
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	if x == 0 {
		goto b
	}
	E = Fn12281(m, x, D)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = base.I32_div_s(c-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
h:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79685
	aD = *(*int32)(unsafe.Add(a, _consts[100]))
	aE = Fn15667(m, l3, aD, F)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto j
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aG)
j:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	if o != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79686
	aH = Fn7962(m, d, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	h = aH
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aQ
	m.G0 = b + 64
	return h
a:
	return 0
i:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = I
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = I
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79684
	aO = Fn8461(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = aO
	goto c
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
e:
	y = b + 28
	z = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = z
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79688
	aL = Fn8458(m, q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = aL
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79687
	aJ = Fn7967(m, d, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	h = aJ
	goto c
}
func Fn8453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, O, b, P, Q, u, R, g, S, T, v, U, h, V, i, W int32
	var j, X, k, w, l, x, Y, y, Z, aa, z, ab, c, ac, n, A int32
	var B, ad, C, D, ae, af, ag, ah, E, ai, aj, o, F, ak, G, al int32
	var am, H, an, I, ao, ap, aq, ar, as, at, au, av, d, aw, ax, ay int32
	var p, az, aA, aB, J, K, aC, aD, aE, L, e, aF, aG, aH, q, aI int32
	var aJ, aK, N, aL, aM, aN, f, aO, aP int32
	var r, s int64
	_, _ = aA, aJ
	t = 0
	O = m.G0
	b = O - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 284876590809095
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	if l3 == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66329
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	Q = *(*int32)(unsafe.Add(a, _consts[101]))
	u = Fn15667(m, l3, Q, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66330
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	g = Fn5512(m, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66331
	T = *(*int32)(unsafe.Add(a, _consts[101]))
	v = Fn15667(m, l3, T, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	h = Fn5512(m, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66333
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66334
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	i = Fn5521(m, l2, 1, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = Fn5521(m, l2, 1, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66336
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if i == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if k == 0 {
		goto d
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66337
	if j == w {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if l == 0 {
		goto e
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66338
	Y = *(*int32)(unsafe.Add(a, _consts[102]))
	y = Fn15667(m, l3, Y, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66339
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	aa = *(*int32)(unsafe.Add(a, _consts[103]))
	z = Fn5514(m, y, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	c = Fn5521(m, l2, 1, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if c == 0 {
		goto b
	}
	n = b + 20
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A != 0 {
		o = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66342
	B = Fn5530(m, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66343
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	D = Fn12457(m, B, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66344
	af = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if af&1 != 0 {
		goto g
	}
	Fn5900(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66345
	ah = 0
	E = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	ai = Fn5516(m, l2, l1, c, D, E, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = ai
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66346
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	F = Fn8452(m, l0, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66347
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	G = Fn5530(m, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66348
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	am = *(*int32)(unsafe.Add(a, _consts[106]))
	H = Fn15667(m, l3, am, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66349
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	I = Fn12457(m, G, H)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66350
	ap = Fn14969(m, l2, l1, 2, k, l, o, F, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(n))) = s
	if ap != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66351
	ar = *(*int32)(unsafe.Add(a, _consts[107]))
	as = Fn8458(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = as
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	m.G0 = b + 48
	return f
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
a:
	return 0
d:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66360
	e = Fn22911(m, 82569200)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66361
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66362
	aH = *(*int32)(unsafe.Add(a, _consts[108]))
	q = Fn1572(m, e, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66364
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	aJ = Fn1572(m, q, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66365
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	N = Fn1573(m, e)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66366
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	aM = Fn8458(m, N)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = aM
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66353
	d = Fn22911(m, 82569200)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66354
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66355
	ay = *(*int32)(unsafe.Add(a, _consts[108]))
	p = Fn1572(m, d, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66357
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	aA = Fn1572(m, p, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66358
	K = Fn1573(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66359
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	aD = Fn8458(m, K)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = aD
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66352
	au = Fn8460(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = au
	goto c
}
func Fn8454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, O, b, P, Q, u, R, g, S, T, v, U, h, V, i, W int32
	var j, X, k, w, l, x, Y, y, Z, aa, z, ab, c, ac, n, A int32
	var B, ad, C, D, ae, af, ag, ah, E, ai, aj, o, F, ak, G, al int32
	var am, H, an, I, ao, ap, aq, ar, as, at, au, av, d, aw, ax, ay int32
	var p, az, aA, aB, J, K, aC, aD, aE, L, e, aF, aG, aH, q, aI int32
	var aJ, aK, N, aL, aM, aN, f, aO, aP int32
	var r, s int64
	_, _ = aA, aJ
	t = 0
	O = m.G0
	b = O - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 284709087084551
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	if l3 == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	Q = *(*int32)(unsafe.Add(a, _consts[109]))
	u = Fn15667(m, l3, Q, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66291
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	g = Fn5512(m, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66292
	T = *(*int32)(unsafe.Add(a, _consts[109]))
	v = Fn15667(m, l3, T, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66293
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	h = Fn5512(m, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66294
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66295
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	i = Fn5521(m, l2, 1, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = Fn5521(m, l2, 1, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66297
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if i == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if k == 0 {
		goto d
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66298
	if j == w {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if l == 0 {
		goto e
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66299
	Y = *(*int32)(unsafe.Add(a, _consts[110]))
	y = Fn15667(m, l3, Y, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66300
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	aa = *(*int32)(unsafe.Add(a, _consts[103]))
	z = Fn5514(m, y, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	c = Fn5521(m, l2, 1, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66302
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if c == 0 {
		goto b
	}
	n = b + 20
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A != 0 {
		o = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66303
	B = Fn5530(m, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66304
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	D = Fn12457(m, B, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66305
	af = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if af&1 != 0 {
		goto g
	}
	Fn5900(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66306
	ah = 0
	E = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	ai = Fn5516(m, l2, l1, c, D, E, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = ai
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	F = Fn8452(m, l0, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66308
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	G = Fn5530(m, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66309
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	am = *(*int32)(unsafe.Add(a, _consts[106]))
	H = Fn15667(m, l3, am, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66310
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	I = Fn12457(m, G, H)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66311
	ap = Fn14969(m, l2, l1, 1, k, l, o, F, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(n))) = s
	if ap != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66312
	ar = *(*int32)(unsafe.Add(a, _consts[107]))
	as = Fn8458(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = as
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	m.G0 = b + 48
	return f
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
a:
	return 0
d:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66321
	e = Fn22911(m, 82569200)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66322
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66323
	aH = *(*int32)(unsafe.Add(a, _consts[108]))
	q = Fn1572(m, e, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66325
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	aJ = Fn1572(m, q, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66326
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	N = Fn1573(m, e)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66327
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	aM = Fn8458(m, N)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = aM
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66314
	d = Fn22911(m, 82569200)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66315
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66316
	ay = *(*int32)(unsafe.Add(a, _consts[108]))
	p = Fn1572(m, d, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66318
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	aA = Fn1572(m, p, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66319
	K = Fn1573(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66320
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	aD = Fn8458(m, K)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = aD
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66313
	au = Fn8460(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = au
	goto c
}
func Fn8859(m *base.Module) {
	a := m.M
	var x, y, b, z, A, B, g, C, D, E, F, h, G, q, H, I int32
	var J, r, K, L, N, c, O, P, Q, R, S, T, U, e, i, V int32
	var W, X, s, Y, Z, aa, ab, ac, ad, ae, af, ag, j, ah, ai, aj int32
	var ak, t, al, am, an, k, ao, l, ap, aq, ar, d, as, at, au, av int32
	var aw, ax, ay, f, n, az, aA, aB, u, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, o, aL, aM, aN, aO, v, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, w, a4, a5, a6, a7 int32
	var p int64
	_ = a6
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 202335909314567
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = Fn25510(m, 82575928)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = Fn22907(m, A, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32((g+15)&-4))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47111
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	E = Fn3469(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47112
	h = Fn22911(m, 82887040)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47113
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	if q&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = q | 1
	Fn8859(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47114
	I = Fn25522(m, 82887040)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = Fn1569(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47115
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	L = Fn25510(m, 83183456)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = Fn22907(m, L, 6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	P = Fn15630(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47117
	i = Fn22911(m, 83202184)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47118
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn15622(m, i, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = 0
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47119
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	ab = Fn15629(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = base.I32_div_s(c-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47120
	j = Fn22911(m, 83202184)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47121
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	ai = *(*int32)(unsafe.Add(a, _consts[114]))
	aj = *(*int32)(unsafe.Add(a, _consts[115]))
	Fn15624(m, j, 1, ai, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = base.I32_div_s(c-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47122
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	k = Fn22911(m, 83202440)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47123
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = Fn22911(m, 83201928)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	aq = Fn25510(m, 83183456)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = Fn22907(m, aq, 4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47125
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	at = Fn15626(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = base.I32_div_s(d-ax, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aw+ay))) = uint8(av)
	f = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47126
	n = Fn22911(m, 83202184)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47127
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	aA = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn15622(m, n, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	u = 0
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = base.I32_div_s(d-aD, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aC+aE))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47128
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	aF = Fn15626(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = base.I32_div_s(d-aJ, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aI+aK))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47129
	o = Fn22911(m, 83202184)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47130
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	aM = *(*int32)(unsafe.Add(a, _consts[117]))
	aN = *(*int32)(unsafe.Add(a, _consts[115]))
	Fn15624(m, o, 1, aM, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = 0
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = base.I32_div_s(d-aQ, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aP+aR))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	Fn15239(m, l, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47132
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn15628(m, k, l)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	aX = base.I32_div_s(c-aW, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aV+aX))) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47133
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	aY = Fn15631(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = base.I32_div_s(c-a2, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a1+a3))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47134
	w = Fn15228(m, r, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47135
	Fn9042(m, h, w)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		a6 = 0
		*(*int32)(unsafe.Add(a, _consts[118])) = h
		a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = a7
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn9272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, e, y, z, A, j, B, f, C, D, g, E, F int32
	var G, H, k, I, J, K, c, L, N, O, P, Q, R, S, d, T int32
	var U, V, W, X, Y, h, Z, aa, ab, ac, l, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, i, an, ao, ap, aq, n, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, o, a0 int32
	var a1, p, q, a2, a3, r, s, a4, a5, t, a6, a7, a8, a9, ba, bb int32
	var u int64
	_, _ = G, a3
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 265673792028677
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	e = Fn22911(m, 82906264)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61858
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	z = Fn25522(m, 82905752)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = Fn1569(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61859
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	f = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	Fn1584(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61861
	g = Fn1572(m, f, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61863
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	G = Fn1572(m, g, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61864
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	k = Fn1573(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61865
	J = Fn25510(m, 83183456)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = Fn22907(m, J, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61866
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	N = Fn15630(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61867
	T = Fn15626(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61868
	h = Fn22911(m, 83202184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	aa = *(*int32)(unsafe.Add(a, _consts[120]))
	ab = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn15624(m, h, 1, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = base.I32_div_s(c-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	ag = *(*int32)(unsafe.Add(a, _consts[122]))
	ah = Fn18056(m, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	am = base.I32_div_s(c-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61871
	i = Fn22911(m, 83202184)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61872
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	ao = *(*int32)(unsafe.Add(a, _consts[123]))
	ap = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn15624(m, i, 1, ao, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = 0
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = base.I32_div_s(c-as, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ar+at))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	au = *(*int32)(unsafe.Add(a, _consts[125]))
	av = Fn18056(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = base.I32_div_s(c-az, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ay+aA))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61874
	aB = Fn12284(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = base.I32_div_s(c-aF, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aE+aG))) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61875
	aH = Fn15626(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = base.I32_div_s(c-aL, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aK+aM))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61876
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if aN&1 != 0 {
		goto c
	}
	Fn20997(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[127]))
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	aT = base.I32_div_s(c-aS, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aR+aT))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61877
	aU = Fn15631(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	aZ = base.I32_div_s(c-aY, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aX+aZ))) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61878
	o = Fn15228(m, k, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61879
	p = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int32)(unsafe.Add(a, _consts[129]))
	if q&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = q | 1
	Fn9064(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61880
	a3 = 0
	r = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	s = *(*int32)(unsafe.Add(a, _consts[131]))
	if s&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = s | 1
	Fn9269(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
e:
	a5 = 0
	t = *(*int32)(unsafe.Add(a, _consts[132]))
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = base.I32_div_s(e-a7, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a6+a8))) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61881
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	Fn8663(m, e, o, p, r, t)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = ba
		m.G0 = b + 48
		return e
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10535(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, b, C, c, D, E, F, G, H, h, I, J, K, i, L int32
	var e, N, O, P, d, Q, v, R, S, T, U, V, W, X, Y, j int32
	var Z, w, aa, ab, ac, ad, ae, p, af, ag, ah, ai, aj, ak, al, q int32
	var am, f, an, ao, ap, k, aq, x, ar, as, at, au, av, r, aw, ax int32
	var ay, az, aA, aB, l, aC, aD, aE, n, aF, aG, aH, aI, aJ, aK, y int32
	var aL, aM, aN, aO, aP, aQ, s, t, aR, g, aS, aT, aU, o, aV, z int32
	var aW, aX, aY, aZ, a0, u, a1, a2, a3, a4, a5 int32
	_, _, _, _, _, _, _ = A, G, aA, aG, aJ, aM, aP
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10161
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	c = Fn22911(m, 82646704)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10162
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3419(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10163
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10164
	F = *(*int32)(unsafe.Add(a, _consts[133]))
	G = Fn3413(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10166
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+116))
	i = m.T0[K].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if 40 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10168
	if e == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+224))
	d = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10169
	if d == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10170
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+108))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10171
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+104))
	j = m.T0[Y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10173
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	w = 0
	if j == w {
		p = w
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+16))
	if uint32(ac+-1403) < 2 {
		p = j
		goto d
	}
	ad = Fn25607(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = ad
d:
	Fn10538(m, b, c, p)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10170
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+108))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = a4
	m.G0 = b + 32
	return c
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10175
	if e == 0 {
		goto b
	}
	q = Fn3496(m, e, 0, 5)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10177
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	f = Fn3509(m, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10178
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10179
	ao = Fn3517(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10180
	k = Fn3518(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	x = 0
	if k == x {
		r = x
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+16))
	if uint32(at+-1403) < 2 {
		r = k
		goto e
	}
	au = Fn25607(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = au
e:
	Fn10538(m, b, c, r)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10179
	ax = Fn3517(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10183
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	az = *(*int32)(unsafe.Add(a, _consts[134]))
	aA = Fn3413(m, c, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10184
	l = Fn22911(m, 82569200)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10185
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn1584(m, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10186
	aE = *(*int32)(unsafe.Add(a, _consts[135]))
	n = Fn1572(m, l, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10187
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10188
	aG = Fn1626(m, n, i+-25)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10189
	aI = *(*int32)(unsafe.Add(a, _consts[136]))
	aJ = Fn1572(m, n, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10190
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn1573(m, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10191
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aM = Fn3413(m, c, y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10192
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aO = *(*int32)(unsafe.Add(a, _consts[134]))
	aP = Fn3413(m, c, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10194
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto b
	}
	t = Fn3496(m, s, i+-20, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10196
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t == 0 {
		goto b
	}
	g = Fn3509(m, t)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10197
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10198
	aT = Fn3517(m, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10199
	o = Fn3518(m, g)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10201
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	z = 0
	if o == z {
		u = z
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	aY = *(*int32)(unsafe.Add(a, uint32(aW+aX<<3)+16))
	if uint32(aY+-1403) < 2 {
		u = o
		goto f
	}
	aZ = Fn25607(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	u = aZ
f:
	Fn10538(m, b, c, u)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10198
	a2 = Fn3517(m, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto k
	}
	goto c
	goto c
}
func Fn12584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, G, b, H, I, J, K, v, L, N, g, j, O, P, Q, R int32
	var S, T, h, q, d, U, V, W, k, X, w, Y, x, i, r, Z int32
	var aa, ab, y, z, A, ac, l, ad, ae, af, ag, c, ah, B, ai, aj int32
	var ak, al, am, an, ao, ap, aq, n, ar, as, at, e, au, av, f, s int32
	var o, aw, ax, ay, az, C, aA, t, p, aB, aC, aD, aE, D, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var E int64
	var F, aU, aV, aW, aX float64
	u = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 487139485679621
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	if l1 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113422
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+184))
	v = m.T0[K].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113423
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	Fn12578(m, l0, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113424
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(g)+32))
	if base.F64_gt(F, float64(0)) != 0 {
		goto f
	}
	aU = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_gt(aU, float64(0)) == 0 {
		h = l1
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113425
	j = Fn22911(m, 83039216)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113426
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = aV
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113427
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+192))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113429
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if q == 0 {
		goto b
	}
	d = Fn3477(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113430
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113431
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(V < W) == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113432
	k = Fn3478(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113435
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	x = Y << 3
	i = *(*int32)(unsafe.Add(a, uint32(w+x)+16))
	if uint32(i+-7171) < 46 {
		goto d
	}
	if uint32(i+-7223) < 4294962113 {
		goto d
	}
	if uint32(i+-2042) < 4757 {
		goto d
	}
	if uint32(i+-6801) < 262 {
		goto d
	}
	if 103 < uint32(i+-7065) {
		y = k
		z = w
		A = x
		goto j
	}
d:
	r = Fn25607(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	y = r
	z = ab
	A = aa << 3
j:
	ac = *(*int32)(unsafe.Add(a, uint32(z+A)+132))
	l = m.T0[ac].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113437
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+224))
	c = m.T0[ag].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113438
	if c == B {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113439
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+108))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113440
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+104))
	n = m.T0[aq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if n == 0 {
		f = an
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(as+at<<3)+16))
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
		f = n
		goto e
	}
c:
	au = Fn25607(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = au
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113443
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if s == 0 {
		goto b
	}
	o = Fn4067(m, s, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113445
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+16))
	if 4294967293 < uint32(az+-6497) {
		t = o
		goto m
	}
	C = Fn25607(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	t = C
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113446
	p = Fn22911(m, 83039216)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113447
	aX = *(*float64)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = aX
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113449
	if h == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)+192))
	D = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, h, p)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113451
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	if f == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH<<3)+148))
	m.T0[aI].(func(*base.Module, int32, int32))(m, f, D)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113439
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(aL+aM<<3)+108))
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113431
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aQ < aR {
		goto i
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aS
	m.G0 = b + 48
	return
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
	return
}
func Fn13323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, Q, b, R, g, S, T, U, V, W, d, k, x, l, y, z int32
	var X, n, c, Y, A, Z, h, aa, ab, ac, ad, ae, af, i, ag, ah int32
	var ai, B, aj, ak, al, am, an, ao, ap, C, o, aq, ar, p, e, q int32
	var r, as, at, D, E, au, F, av, G, H, aw, I, ax, s, ay, t int32
	var az, J, aA, aB, K, L, f, aC, aD, aE, N, u, aF, O, aG, v int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, w, aQ, aR, aS, aT, aU, aV int32
	var aW int32
	var P int64
	j = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	base.MemoryFill(m, b+28, j, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103564
	if g == j {
		d = j
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if 4294967293 < uint32(U+-5089) {
		d = g
		goto c
	}
	V = Fn25607(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103565
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103566
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103567
	z = *(*int32)(unsafe.Add(a, uint32(l)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	if d == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103568
	Fn13302(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103569
	n = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	c = Fn22911(m, 83095472)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103570
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	A = *(*int32)(unsafe.Add(a, _consts[137]))
	if A&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = A | 1
	Fn13304(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103571
	h = Fn4163(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103572
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h != 0 {
		goto f
	}
	i = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103573
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if ag&1 != 0 {
		goto g
	}
	Fn16362(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103574
	ai = *(*int32)(unsafe.Add(a, _consts[139]))
	B = Fn16342(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103575
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	ak = *(*int32)(unsafe.Add(a, _consts[140]))
	al = Fn1736(m, ak, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103576
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	an = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if an&1 != 0 {
		goto i
	}
	Fn4157(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103578
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	if i == ap {
		goto b
	}
	o = Fn2186(m, i, C)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	ar = 0
	p = *(*int32)(unsafe.Add(a, _consts[143]))
	if p == ar {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103591
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	N = p
k:
	u = Fn5061(m, N, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103593
	if u == O {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[75]))
	v = Fn5020(m, u, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103595
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	if v == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[144]))
	aJ = Fn1952(m, v, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto l
	}
h:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = base.I32_div_s(c-aN, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aM+aO))) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
m:
	w = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	aS = base.I32_div_s(c-aR, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aQ+aS))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103597
	if n == w {
		goto b
	}
	Fn3622(m, n, 0, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103598
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13303(m, d)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = aV
		m.G0 = b + 64
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+16))
	if uint32(ad+-1) < 2 {
		i = h
		goto d
	}
	ae = Fn25607(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = ae
	goto d
l:
	aP = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103579
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	q = 1
	r = Fn5108(m, e, e, e, e, e, q, q, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103580
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	Fn5109(m, r, 97, 123)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103581
	D = 1
	E = Fn5111(m, r, D, D)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103582
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	F = Fn5121(m, E)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103583
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	G = 1
	H = Fn5110(m, G, G)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103584
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	I = Fn5113(m, H)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103585
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	s = Fn5112(m, F, I)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103586
	t = Fn5127(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103587
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	J = Fn5133(m, s, t)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103588
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	aB = *(*int32)(unsafe.Add(a, _consts[145]))
	K = 0
	L = -1
	f = Fn5102(m, aB, K, J, K, L, L)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103589
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	Fn5103(m, s, t)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103591
	if f == aE {
		goto b
	}
	N = f
	goto k
}
func Fn13705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, G, b, H, I, J, K, L, N, O, j, P, o, Q, c, R int32
	var w, S, T, U, V, W, p, X, Y, x, Z, aa, ab, ac, ad, ae int32
	var af, q, d, ag, k, ah, r, ai, aj, y, ak, al, z, am, an, ao int32
	var ap, A, aq, B, ar, as, at, e, au, av, aw, l, ax, C, ay, az int32
	var aA, aB, aC, f, s, g, aD, h, t, aE, aF, u, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP int32
	var D int64
	var E, aQ, aR, v, i, F, aS, aT, aU float64
	_ = aG
	n = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = base.I32_div_s(l0-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179678
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179679
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+152))
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179680
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	E = float64(0.2)
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+16))
	aR = *(*float64)(unsafe.Add(a, uint32(j)+8))
	v = base.F64_div(aQ, aR)
	if base.F64_lt(v, E) != 0 {
		i = E
		goto c
	}
	if base.F64_gt(v, float64(0.8)) == 0 {
		i = v
		goto c
	}
	i = float64(0.8)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179681
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	o = Fn22911(m, 83344488)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179682
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	c = Fn22911(m, 83344744)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179683
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	w = Fn12186(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179684
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	p = Fn22911(m, 82646704)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	Fn3419(m, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = base.I32_div_s(c-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+148))
	m.T0[ae].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179688
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	d = Fn22911(m, 83334944)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179689
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	k = Fn22911(m, 83345296)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	r = Fn22911(m, 82646704)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179691
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	Fn3419(m, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = 0
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	z = 2048
	am = base.I32_div_s(k-al, z)
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = base.I32_div_s(d-ao, z)
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179692
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	A = Fn22911(m, 83345552)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if base.F64_ne(i, i) != 0 {
		goto e
	}
	F = i
f:
	*(*float64)(unsafe.Add(a, uint32(A)+8)) = F
	B = 0
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = base.I32_div_s(d-as, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ar+at))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179694
	if q == B {
		goto b
	}
	e = Fn3477(m, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179696
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(av < aw) == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179697
	l = Fn3478(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179698
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	C = 0
	if l == C {
		f = C
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+16))
	if 4294967293 < uint32(aA+-4655) {
		f = l
		goto d
	}
	aB = Fn25607(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = aB
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179699
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179700
	g = Fn22911(m, 83102656)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179701
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if f == 0 {
		goto b
	}
	aS = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aT = *(*float64)(unsafe.Add(a, uint32(s)+8))
	aU = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_div(aU, aT)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179702
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = aS
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179703
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179705
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t == 0 {
		goto b
	}
	aE = Fn3475(m, t, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179707
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	if u == 0 {
		goto b
	}
	aG = Fn3413(m, u, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179696
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aI < aJ {
		goto h
	}
g:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = base.I32_div_s(l0-aM, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aL+aN))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	m.G0 = b + 48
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
a:
	return
e:
	F = float64(1)
	goto f
}
func Fn14366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, Q, b, R, r, k, e, S, s, l, f, T, d, U, n, V int32
	var t, W, X, u, Y, Z, E, aa, ab, ac, c, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, F, an, ao, ap, aq, ar, o, v, as, at, au int32
	var av, aw, G, ax, ay, az, aA, p, aB, aC, aD, aE, aF, aG, w, x int32
	var q, aH, y, aI, aJ, aK, aL, aM, z, A, aN, B, aO, aP, H, aQ int32
	var aR, aS, aT, aU, C, aV, aW int32
	var D int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, g, i, I, J, K, h, j, L float64
	var N, O, a5, a6, a7, a8 float64
	_ = aO
	P = 0
	Q = m.G0
	b = Q - 48
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 432722250039302
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l3 == P {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100752
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	if l2 == 0 {
		goto b
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100754
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	aY = *(*float64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 100755
	aZ = *(*float64)(unsafe.Add(a, uint32(l3)+24))
	a0 = *(*float64)(unsafe.Add(a, uint32(k)+24))
	e = Fn14365(m, l0, base.F64_add(aX, aY), base.F64_add(aZ, a0))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100756
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto b
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100757
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 100758
	a3 = *(*float64)(unsafe.Add(a, uint32(l3)+24))
	a4 = *(*float64)(unsafe.Add(a, uint32(l)+24))
	f = Fn14365(m, l0, base.F64_add(a1, a2), base.F64_add(a3, a4))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100759
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	d = Fn22911(m, 83144616)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	n = Fn22911(m, 83102656)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100761
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if e == 0 {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100762
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100763
	i = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(g, g) != 0 {
		J = g
		goto e
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), i), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	K = i
j:
	h = *(*float64)(unsafe.Add(a, uint32(e)+16))
	j = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_ne(h, h) != 0 {
		N = h
		goto f
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), j), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	O = j
k:
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = O
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100764
	t = Fn22911(m, 83101624)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	a7 = *(*float64)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100765
	Fn13485(m, t, base.F64_abs(base.F64_sub(a6, a5)), base.F64_abs(base.F64_sub(a8, a7)))
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100766
	u = Fn22911(m, 82646704)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100767
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	Fn3419(m, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = base.I32_div_s(d-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 100768
	if l1 == E {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100769
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100770
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+116))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if ah != aj {
		C = ad
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ak != 0 {
		F = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100772
	al = Fn14504(m, l0, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = base.B2i32(al != 0)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 100773
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<3)+116))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 1 {
		goto m
	}
	o = 0
	v = -1
n:
	if F == 0 {
		G = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100774
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(as+at<<3)+116))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = av + v
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100775
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+100))
	p = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100776
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		w = ax
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)+16))
	if 4294967293 < uint32(aE+-5019) {
		w = p
		goto h
	}
	aF = Fn25607(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	w = aF
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100778
	x = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	if x == 0 {
		goto b
	}
	q = Fn24729(m, x, G)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100780
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	y = 0
	if q == y {
		z = y
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(aI+aJ<<3)+16))
	if aK&-2 == 5362 {
		z = q
		goto i
	}
	aL = Fn25607(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	z = aL
i:
	A = Fn14366(m, l0, w, z, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if A == 0 {
		C = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100782
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if B == 0 {
		goto b
	}
	aO = Fn3413(m, B, A)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 100773
	H = o + 1
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR<<3)+116))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if H < aT {
		o = H
		v = v + -1
		goto n
	}
m:
	C = d
g:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aV
	m.G0 = b + 48
	return C
b:
	Fn22909(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	K = J
	goto j
c:
	if base.F64_le(g, i) != 0 {
		goto p
	}
	I = i
q:
	J = I
	goto e
p:
	I = g
	goto q
f:
	O = N
	goto k
d:
	if base.F64_le(h, j) != 0 {
		goto r
	}
	L = j
s:
	N = L
	goto f
r:
	L = h
	goto s
}
func Fn14962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, H, b, I, e, o, J, K, L, N, O, p, q, P, f, Q int32
	var R, g, S, h, T, U, u, v, V, r, W, X, Y, i, Z, aa int32
	var ab, ac, c, ad, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, j, aq, ar, as, at, w, au, x, av, aw, ax, ay, az, k, aA int32
	var aB, aC, aD, y, aE, z, aF, l, aG, aH, aI, A, aJ, B, aK, C int32
	var s, aL, aM, aN, aO, n, aP, aQ, aR, aS, D, aT, E, aU, F, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var G int64
	t = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 535234529460230
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == t {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if J == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = Fn14960(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124623
	N = Fn14961(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124625
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto a
	}
	q = Fn4303(m, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124627
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto a
	}
	f = Fn4323(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124628
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	R = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if base.B2i32(0 < R) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124630
	g = Fn4319(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124631
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124634
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+16))
	if base.B2i32(uint32(u+-809) < 3091)&base.B2i32(uint32(u+-3896) < 4294964241) != 0 {
		r = h
		goto e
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
	r = v
e:
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+104))
	i = m.T0[Y].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124636
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+224))
	c = m.T0[ac].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124637
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124638
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+108))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124639
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+104))
	d = m.T0[al].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124640
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124641
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<3)+140))
	j = m.T0[ap].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124643
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+16))
	if uint32(at+-1559) < 2 {
		x = j
		goto h
	}
	w = Fn25607(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if w == 0 {
		goto a
	}
	x = w
h:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(x)+8)))
	if av == 32 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124644
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+116))
	k = m.T0[az].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124646
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(aB+aC<<3)+16))
	if aD&-2 == 738 {
		z = k
		goto j
	}
	y = Fn25607(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if y == 0 {
		goto a
	}
	z = y
j:
	aF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124648
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH<<3)+16))
	if aI&-2 == 738 {
		B = l
		goto k
	}
	A = Fn25607(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if A == 0 {
		goto a
	}
	B = A
k:
	aK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124649
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	if l1 == C {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124650
	s = Fn7812(m, l1, aF-K, aK-N)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(aM+aN<<3)+140))
	n = m.T0[aO].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124653
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if n == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR<<3)+16))
	if uint32(aS+-1559) < 2 {
		E = n
		goto l
	}
	D = Fn25607(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if D == 0 {
		goto a
	}
	E = D
l:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(E)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124655
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if s == F {
		goto a
	}
	Fn7814(m, s, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124638
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(aW+aX<<3)+108))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 124629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if 0 < a1 {
		goto d
	}
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = a2
	m.G0 = b + 48
	return
a:
	Fn22909(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn14968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, Q, b, R, e, S, f, T, g, t, U, h, V, W, X, i int32
	var Y, u, Z, aa, ab, c, v, w, x, y, z, d, ac, j, A, ad int32
	var k, ae, B, af, C, ag, ah, ai, l, aj, D, ak, n, al, E, am int32
	var F, an, G, ao, ap, H, aq, ar, as, at, au, av, o, aw, p, I int32
	var ax, q, ay, J, az, aA, aB, r, aC, K, aD, s, aE, L, aF, N int32
	var aG, O, aH, aI, aJ, aK, aL, aM int32
	P = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	base.MemoryFill(m, b+28, P, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95912
	e = Fn14967(m, l0, l2, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95913
	f = Fn22911(m, 82765360)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95915
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	t = Fn17649(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95916
	h = Fn22911(m, 82921800)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95917
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	W = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if W&1 != 0 {
		goto d
	}
	Fn9614(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95918
	i = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn9642(m, h, i, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95919
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	u = Fn5938(m, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95920
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	Fn5904(m, f, l1, l0, t, l2, l3, h, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = f
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if v != 0 {
		goto f
	}
	w = 24
g:
	x = *(*int32)(unsafe.Add(a, uint32(c+w)))
	if v != 0 {
		goto h
	}
	y = 28
i:
	z = *(*int32)(unsafe.Add(a, uint32(c+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95923
	d = Fn22911(m, 82765360)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95925
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	A = Fn17649(m, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95926
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	k = Fn5906(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95928
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	if k == 0 {
		goto b
	}
	B = Fn9657(m, k)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95929
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	C = Fn5912(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95931
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	ah = Fn5913(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = Fn5936(m, C, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95932
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	D = Fn5915(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95934
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	if l == 0 {
		goto b
	}
	n = Fn5939(m, l, D, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95935
	E = Fn5908(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95936
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = Fn5909(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95938
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	if n == 0 {
		goto b
	}
	G = Fn5942(m, n, E, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95939
	Fn5904(m, d, l1, l0, A, x, l4, B, G)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95940
	aq = Fn5923(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = base.I32_div_s(d-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95941
	o = Fn22911(m, 82765360)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95943
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if p == 0 {
		goto b
	}
	I = Fn17649(m, p)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95944
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	q = Fn5906(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95946
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	if q == 0 {
		goto b
	}
	J = Fn9656(m, q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95948
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	aA = Fn5913(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = Fn5938(m, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95949
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	K = Fn5916(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95951
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	if r == 0 {
		goto b
	}
	s = Fn5939(m, r, 0, K)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95952
	L = Fn5908(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95953
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = Fn5909(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95955
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if s == 0 {
		goto b
	}
	O = Fn5942(m, s, L, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95956
	Fn5904(m, o, l1, l0, I, l4, z, J, O)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95958
	Fn5580(m, l0, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95959
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn5580(m, l0, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aL
	m.G0 = b + 64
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95922
	if l0 == 0 {
		goto b
	}
	Fn5545(m, l0, e)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		c = e
		goto e
	}
a:
	return
f:
	w = 28
	goto g
h:
	y = 24
	goto i
}
func Fn15117(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, C, b, D, E, F, G, H, I, e, J, K, L, N, O, c int32
	var d, P, f, Q, R, n, g, S, T, U, v, V, W, X, o, Y int32
	var p, Z, w, aa, ab, h, ac, ad, ae, af, q, ag, i, ah, ai, aj int32
	var j, r, s, ak, al, am, x, t, an, ao, u, k, ap, y, aq, ar int32
	var as int32
	var z int64
	var at, au, av, aw, ax, ay, az, A, B, aA, aB float64
	var aC, aD float32
	l = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 396876452986884
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if l1 == l {
		e = l
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if G&-2 == 4364 {
		e = l1
		goto e
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92406
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if l6 == 0 {
		c = l
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(l6)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if 4294967293 < uint32(L+-4507) {
		c = l6
		goto f
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92408
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if e == 0 {
		goto b
	}
	d = Fn13881(m, e, l2, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92409
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92414
	if l5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92415
	f = Fn12968(m, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92416
	if d == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R < 1 {
		goto g
	}
	n = 0
	g = (d + 19) & -8
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92418
	at = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92419
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S <= n+1 {
		goto c
	}
	au = *(*float64)(unsafe.Add(a, uint32(g+8)))
	T = Fn12116(m, f, at, au)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92416
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	v = n + 2
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v < V {
		n = v
		g = g + 16
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92420
	Fn15118(m, c, l4, l5)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92421
	Fn15119(m, c, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92422
	o = Fn12970(m, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92423
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92424
	av = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = Fn12970(m, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92426
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if p == 0 {
		goto b
	}
	w = Fn12183(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92427
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92428
	Fn15120(m, c, av, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 92429
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h < 4 {
		goto d
	}
	if h&1 != 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if ac != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92430
	Fn15121(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92431
	Fn15122(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92432
	Fn15123(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92434
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92435
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag <= 0 {
		goto c
	}
	i = (d + 19) & -8
	aw = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92437
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah <= 1 {
		goto c
	}
	ax = *(*float64)(unsafe.Add(a, uint32(i)+8))
	aC = Fn15124(m, ax)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn21597(m, q, base.F32_demote_f64(aw), aC)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = i + 16
	r = 2
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92440
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if s == 0 {
		goto b
	}
	ay = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92442
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak <= r+1 {
		goto c
	}
	az = *(*float64)(unsafe.Add(a, uint32(j+8)))
	aD = Fn15124(m, az)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn21598(m, s, base.F32_demote_f64(ay), aD)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = r + 2
	if uint32(x) < uint32(h) {
		j = j + 16
		r = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92444
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if t == 0 {
		goto b
	}
	Fn21611(m, t)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 92445
	Fn15125(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	u = 0
	k = i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92447
	A = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92448
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap <= u+1 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(k+8)))
	aA = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.F64_gt(A, aA) == 0 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_add(A, float64(1))
k:
	aB = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_gt(B, aB) == 0 {
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(B, float64(1))
l:
	y = u + 2
	if uint32(y) < uint32(h) {
		u = y
		k = k + 16
		goto j
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn15132(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, U, b, V, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, c int32
	var ag, ah, u, ai, v, aj, B, ak, al, w, am, i, an, j, ao, C int32
	var ap, aq, ar, as, d, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH int32
	var D, E, aI, aJ, aK, F, aL, aM, aN, r, x, q, k, g, l, G float64
	var H, I, y, J, z, K, aO, aP float64
	var f, L, n, h, A, o, N, s, O, P, Q, p, R, S, T, aQ float32
	t = 0
	U = m.G0
	b = U - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 92220
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l1 == t {
		e = t
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if Y&-2 == 4360 {
		e = l1
		goto e
	}
	Z = Fn25607(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Z
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92221
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l6 == 0 {
		c = t
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(l6)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+16))
	if 4294967293 < uint32(ad+-4507) {
		c = l6
		goto f
	}
	ae = Fn25607(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = ae
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92222
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if e == 0 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 92223
	E = *(*float64)(unsafe.Add(a, uint32(e)+24))
	aI = *(*float64)(unsafe.Add(a, uint32(e)+40))
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+32))
	Fn15118(m, c, l4, l5)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92224
	Fn15119(m, c, l4, l5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92225
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	if l5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92226
	u = Fn12970(m, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92227
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92228
	aK = *(*float64)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	v = Fn12970(m, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92230
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == 0 {
		goto b
	}
	B = Fn12183(m, v)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92231
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92232
	Fn15120(m, c, aK, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92233
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn12968(m, l5)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if w == 0 {
		r = l2
		x = l3
		q = D
		k = E
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92234
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	i = Fn22911(m, 83108928)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = E
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = D
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92236
	j = Fn12117(m, w, i)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92237
	if j == C {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(j)+32))
	if base.F64_le(F, float64(0)) != 0 {
		goto c
	}
	aL = *(*float64)(unsafe.Add(a, uint32(j)+24))
	aM = *(*float64)(unsafe.Add(a, uint32(j)+16))
	aN = *(*float64)(unsafe.Add(a, uint32(j)+8))
	r = aN
	x = aM
	q = aL
	k = F
i:
	if base.F64_le(q, float64(0)) != 0 {
		goto c
	}
	if base.F64_le(k, float64(0)) != 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if ap != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 92238
	Fn15121(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92239
	Fn15122(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92240
	Fn15123(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = base.F64_mul(aJ, float64(0.5))
	if base.F64_gt(g, float64(0)) == 0 {
		goto g
	}
	l = base.F64_mul(aI, float64(0.5))
	if base.F64_gt(l, float64(0)) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92241
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	G = base.F64_add(k, x)
	f = Fn15124(m, G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if base.F64_ne(g, g) != 0 {
		I = g
		goto h
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), l), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	y = l
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92242
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92243
	L = base.F32_demote_f64(y)
	if base.F64_lt(y, float64(-7.006492321624085e-46)) != 0 {
		goto k
	}
	n = L
l:
	h = base.F32_demote_f64(r)
	A = base.F32_add(n, h)
	Fn21597(m, d, A, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92244
	o = base.F32_add(base.F32_demote_f64(q), h)
	N = base.F32_sub(o, n)
	Fn21598(m, d, N, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92245
	s = base.F32_mul(n, float32(0.4477))
	O = base.F32_sub(o, s)
	P = base.F32_add(f, s)
	Q = base.F32_add(f, n)
	Fn21599(m, d, O, f, o, P, o, Q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92246
	p = base.F32_add(f, base.F32_demote_f64(k))
	R = base.F32_sub(p, n)
	Fn21598(m, d, o, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92247
	S = base.F32_sub(p, s)
	Fn21599(m, d, o, S, O, p, N, p)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92248
	Fn21598(m, d, A, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92249
	T = base.F32_add(s, h)
	Fn21599(m, d, T, p, h, S, h, R)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92250
	Fn21598(m, d, h, Q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92251
	Fn21599(m, d, h, P, T, f, A, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	z = G
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92255
	Fn15125(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	K = base.F64_add(q, r)
	aO = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.F64_gt(K, aO) == 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_add(K, float64(1))
n:
	aP = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_gt(z, aP) == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(z, float64(1))
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aG
	m.G0 = b + 32
	return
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92253
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92254
	J = base.F64_add(k, x)
	aQ = Fn15124(m, J)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn21600(m, d, base.F32_demote_f64(r), aQ, base.F32_demote_f64(q), base.F32_demote_f64(k))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	z = J
	goto m
h:
	y = I
	goto j
d:
	if base.F64_le(g, l) != 0 {
		goto o
	}
	H = l
p:
	I = H
	goto h
o:
	H = g
	goto p
k:
	n = base.F32_neg(L)
	goto l
}
func Fn15193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, ag, b, ah, s, t, f, ai, aj, ak, l, al, am, an, ao, E int32
	var ap, F, u, aq, v, G, ar, as, w, x, g, at, au, av, n, aw int32
	var ax, ay, az, H, aA, y, aB, aC, aD, c, aE, I, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, o, aO, aP, aQ, aR, aS, aT, p, q, J, z int32
	var aU, r, aV, aW, aX, aY, aZ, a0, a1, a2, a3, A, a4, a5, a6, a7 int32
	var K, L, i, N, a8, h, O, P, B, Q, R, d, S, T, e, U float64
	var V, W, a9, ba, bb, bc, X, j, Y, Z, aa, C, ab, k, ac, ad float64
	var ae, af float64
	D = 0
	ag = m.G0
	b = ag - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 531532267651076
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if s == D {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123759
	t = *(*int32)(unsafe.Add(a, uint32(s)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if t == 0 {
		goto a
	}
	f = Fn3477(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123760
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123761
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aj < ak {
		goto j
	}
	K = float64(0)
	R = K
	d = K
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123768
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if w == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123770
	x = *(*int32)(unsafe.Add(a, uint32(w)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if x == 0 {
		goto a
	}
	g = Fn3477(m, x)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123771
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123772
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if au < av {
		goto l
	}
	S = float64(0)
	k = S
	ac = S
m:
	if base.F64_ne(d, d) != 0 {
		ae = d
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto c
	}
	af = k
n:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 123787
	A = Fn22911(m, 83101624)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123788
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn13485(m, A, af, base.F64_add(R, ac))
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = a6
	m.G0 = b + 32
	return A
a:
	Fn22909(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
j:
	L = float64(0)
	i = L
	N = L
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123762
	l = Fn3478(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123765
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+16))
	if ao&-2 == 1942 {
		F = l
		goto p
	}
	E = Fn25607(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if E == 0 {
		goto a
	}
	F = E
p:
	u = Fn13616(m, F, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123766
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if v == 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123767
	if u == G {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(v)+80))
	h = *(*float64)(unsafe.Add(a, uint32(u)+16))
	if base.F64_ne(h, h) != 0 {
		P = h
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), h), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto d
	}
	B = i
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123761
	Q = base.F64_add(N, a8)
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ar < as {
		i = B
		N = Q
		goto o
	}
	R = B
	d = Q
	goto k
g:
	B = P
	goto q
d:
	if base.F64_ge(h, i) != 0 {
		goto r
	}
	O = i
s:
	P = O
	goto g
r:
	O = h
	goto s
l:
	T = float64(0)
	e = T
	U = T
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123773
	n = Fn3478(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123774
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123776
	goto a
v:
	k = C
	ac = ab
	goto m
u:
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+16))
	if base.B2i32(uint32(az+-862) < 26) == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123776
	y = n
x:
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	aD = *(*int32)(unsafe.Add(a, uint32(aB+aC<<3)+224))
	c = m.T0[aD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123777
	if c == I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123778
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(aF+aG<<3)+108))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto y
	}
	V = float64(0)
	j = V
	Y = V
z:
	if base.F64_ne(e, e) != 0 {
		aa = e
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto e
	}
	C = j
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123772
	ab = base.F64_add(U, Y)
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a2 < a3 {
		e = C
		U = ab
		goto t
	}
	goto v
w:
	H = Fn25607(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123776
	if H == 0 {
		goto a
	}
	y = H
	goto x
y:
	W = float64(0)
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123779
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(aL+aM<<3)+104))
	o = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123780
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		p = aK
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = *(*int32)(unsafe.Add(a, uint32(aP+aQ<<3)+16))
	if 4294967293 < uint32(aR+-6525) {
		p = o
		goto i
	}
	aS = Fn25607(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	p = aS
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123781
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123783
	if p == J {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(q)+80))
	ba = *(*float64)(unsafe.Add(a, uint32(q)+88))
	z = Fn15173(m, p, l1, a9, ba)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123785
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if z == 0 {
		goto a
	}
	r = Fn15177(m, z, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123786
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if r == 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(r)+16))
	bc = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123778
	X = base.F64_add(W, bc)
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+aY<<3)+108))
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 != 0 {
		W = X
		goto B
	}
	j = X
	Y = bb
	goto z
h:
	C = aa
	goto A
e:
	if base.F64_ge(e, j) != 0 {
		goto C
	}
	Z = j
D:
	aa = Z
	goto h
C:
	Z = e
	goto D
f:
	af = ae
	goto n
c:
	if base.F64_ge(d, k) != 0 {
		goto E
	}
	ad = k
F:
	ae = ad
	goto f
E:
	ad = d
	goto F
}
func Fn16664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, D, b, E, c, F, G, H, s, I, f, J, K, t, L, N int32
	var O, g, P, Q, u, R, S, T, h, U, V, v, W, X, Y, i int32
	var Z, aa, w, ab, ac, ad, j, ae, x, af, ag, ah, k, ai, d, aj int32
	var ak, al, l, am, an, n, ao, ap, aq, o, ar, as, y, at, au, av int32
	var p, aw, z, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var e, aK, q, aL, aM, A, aN, aO, B, aP, aQ, aR, aS, r, aT, aU int32
	var aV, aW, aX, aY, aZ int32
	_ = C
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4933
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	c = Fn22911(m, 83248088)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4934
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	G = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if G&1 != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4935
	s = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	Fn5500(m, c, l2, s, l3, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4936
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 82646704)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4937
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn3419(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4938
	g = Fn22911(m, 82646704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4939
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn3419(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = base.I32_div_s(c-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4940
	h = Fn22911(m, 82646704)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4941
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn3419(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4942
	i = Fn22911(m, 82645600)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4943
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn3393(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 0
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = base.I32_div_s(c-ac, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4944
	j = Fn22911(m, 83285864)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4945
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4617315517961601024
	x = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = base.I32_div_s(c-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4946
	k = Fn22911(m, 82687176)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4947
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	d = 0
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	al = base.I32_div_s(c-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4948
	l = Fn22911(m, 82679552)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4949
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn4225(m, l)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = 0
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = base.I32_div_s(c-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4950
	o = Fn22911(m, 82646704)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4951
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn3419(m, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = 0
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = base.I32_div_s(c-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4952
	p = Fn22911(m, 83241024)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(z)
	ax = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = base.I32_div_s(c-az, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ay+aA))) = uint8(z)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4953
	aC = Fn25522(m, 82749344)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn3849(m, aC)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	aJ = base.I32_div_s(c-aI, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aH+aJ))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4954
	e = Fn22911(m, 83252952)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4955
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	q = Fn22911(m, 82646704)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4956
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	Fn3419(m, q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	A = 0
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	B = 2048
	aP = base.I32_div_s(e-aO, B)
	*(*uint8)(unsafe.Add(a, uint32(aN+aP))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	aS = base.I32_div_s(c-aR, B)
	*(*uint8)(unsafe.Add(a, uint32(aQ+aS))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4957
	r = Fn22911(m, 82646704)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4958
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Fn3419(m, r)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[5]))
		aX = *(*int32)(unsafe.Add(a, _consts[6]))
		aY = base.I32_div_s(c-aX, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(aW+aY))) = uint8(aV)
		*(*int32)(unsafe.Add(a, uint32(c)+160)) = r
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aZ
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn16875(m *base.Module) {
	a := m.M
	var u, v, b, w, x, y, e, z, A, B, C, D, E, n, F, G int32
	var H, c, I, J, K, L, N, O, P, d, f, Q, R, S, o, T int32
	var U, V, g, W, X, Y, Z, p, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, h, aj, ak, al, q, am, an, ao, ap, aq, ar, as, at, au, i int32
	var av, aw, ax, ay, r, az, aA, aB, aC, aD, aE, aF, aG, aH, j, aI int32
	var k, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var l, aY, aZ, a0, a1, s, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd int32
	var t int64
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 267748261232644
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = Fn25510(m, 82575928)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = Fn22907(m, x, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62341
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	B = Fn3469(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = B
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 62342
	D = Fn25522(m, 83258672)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = Fn1569(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62343
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	G = Fn25510(m, 83183456)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = Fn22907(m, G, 12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62344
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	J = Fn15630(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62345
	f = Fn22911(m, 83202184)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62346
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	R = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn15622(m, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62347
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	g = Fn22911(m, 83202184)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62348
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	X = *(*int32)(unsafe.Add(a, _consts[152]))
	Y = *(*int32)(unsafe.Add(a, _consts[153]))
	Fn15624(m, g, 1, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62349
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	ad = Fn15629(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62350
	h = Fn22911(m, 83202184)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62351
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	ak = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn15622(m, h, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = 0
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = base.I32_div_s(c-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62352
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	ap = Fn15629(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	au = base.I32_div_s(c-at, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(as+au))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62353
	i = Fn22911(m, 83202184)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62354
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	aw = *(*int32)(unsafe.Add(a, _consts[155]))
	ax = *(*int32)(unsafe.Add(a, _consts[156]))
	Fn15624(m, i, 1, aw, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	r = 0
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = base.I32_div_s(c-aA, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62355
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	aC = Fn15626(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = base.I32_div_s(c-aG, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aF+aH))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62356
	j = Fn22911(m, 83202440)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62357
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn22911(m, 83202184)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62358
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	aK = *(*int32)(unsafe.Add(a, _consts[157]))
	aL = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn15624(m, k, 1, aK, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62359
	Fn15628(m, j, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = base.I32_div_s(c-aQ, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aP+aR))) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62360
	aS = Fn15626(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	aX = base.I32_div_s(c-aW, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aV+aX))) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62361
	l = Fn22911(m, 83202184)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62362
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	aZ = *(*int32)(unsafe.Add(a, _consts[159]))
	a0 = *(*int32)(unsafe.Add(a, _consts[153]))
	Fn15624(m, l, 1, aZ, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	s = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	a4 = base.I32_div_s(c-a3, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a2+a4))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62363
	a5 = Fn15631(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ba = base.I32_div_s(c-a9, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a8+ba))) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 62364
	bb = Fn15228(m, n, c)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		*(*int32)(unsafe.Add(a, _consts[160])) = bb
		bd = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = bd
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, U, b, V, g, h, i, j, W, X, z, A, f, Y, Z, aa int32
	var ab, k, ac, l, ad, B, C, n, o, ae, p, af, ag, D, E, F int32
	var G, ah, ai, H, I, q, r, J, aj, s, ak, K, al, am, L, an int32
	var t, ao, ap, aq, ar, N, as, at, O, au, u, av, P, v, aw, Q int32
	var ax, ay, R, az, w, aA, S, x, aB, aC, aD, T, aE, aF, aG, aH int32
	var c, d, e float64
	y = 0
	U = m.G0
	b = U - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 643983101394946
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149941
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = Fn16991(m, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149943
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	c = Fn15477(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto d
	}
	f = base.I32_trunc_sat_f64_s(c)
e:
	Y = *(*int32)(unsafe.Add(a, _consts[161]))
	if h == Y {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Z = *(*int32)(unsafe.Add(a, _consts[162]))
	if h == Z {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149944
	aa = Fn17389(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149945
	k = Fn17390(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149946
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149948
	l = *(*int32)(unsafe.Add(a, uint32(k)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	d = Fn15477(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto i
	}
	n = base.I32_trunc_sat_f64_s(d)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149949
	o = Fn17391(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149951
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	p = Fn16990(m, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149953
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	e = Fn15477(m, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto k
	}
	F = base.I32_trunc_sat_f64_s(e)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149955
	G = 0
	ah = Fn17387(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = F - (n + ah)
	if H < G {
		goto m
	}
	I = H
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149956
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149958
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto b
	}
	J = Fn7860(m, r, 1, I+3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149959
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149960
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = Fn7887(m, l1, J)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149961
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	K = Fn7812(m, l1, n, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149963
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	if s == 0 {
		goto b
	}
	Fn7840(m, s, K)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aG
	m.G0 = b + 32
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
a:
	return
d:
	if base.F64_gt(c, float64(0)) != 0 {
		goto o
	}
	z = -2147483648
p:
	if base.F64_ne(c, c) != 0 {
		goto q
	}
	A = z
r:
	f = A
	goto e
o:
	z = 2147483647
	goto p
q:
	A = 0
	goto r
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149979
	R = Fn17386(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149980
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149981
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	w = Fn7887(m, l1, R)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149983
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if w == 0 {
		goto b
	}
	S = 2
	x = Fn7860(m, w, S, S)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149985
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	aC = Fn17388(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = Fn7812(m, l1, f+(aC^-1), 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149987
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	if x == 0 {
		goto b
	}
	Fn7844(m, x, T)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149971
	O = Fn17386(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149973
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	u = Fn7887(m, l1, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149975
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if u == 0 {
		goto b
	}
	P = 2
	v = Fn7860(m, u, P, P)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149976
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	Q = Fn7812(m, l1, f+2, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149978
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	if v == 0 {
		goto b
	}
	Fn7844(m, v, Q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149964
	L = Fn17386(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149965
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149966
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = Fn7887(m, l1, L)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149968
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	ap = Fn17387(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = base.I32_div_s(ap, int32(-2))
	N = Fn7812(m, l1, ar+f, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149970
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	if t == 0 {
		goto b
	}
	Fn7840(m, t, N)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto s
	}
	B = -2147483648
t:
	if base.F64_ne(d, d) != 0 {
		goto u
	}
	C = B
v:
	n = C
	goto j
s:
	B = 2147483647
	goto t
u:
	C = 0
	goto v
k:
	if base.F64_gt(e, float64(0)) != 0 {
		goto w
	}
	D = -2147483648
x:
	if base.F64_ne(e, e) != 0 {
		goto y
	}
	E = D
z:
	F = E
	goto l
w:
	D = 2147483647
	goto x
y:
	E = 0
	goto z
m:
	I = G
	goto n
}
func Fn17509(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, d, A, B, C, D, E, c, F, G, H, I, J int32
	var K, L, N, O, P, Q, f, e, R, g, S, T, U, V, W, h int32
	var X, Y, Z, aa, ab, i, ac, ad, ae, af, ag, j, ah, o, ai, aj int32
	var ak, al, am, an int32
	var p int64
	var q, r, k, s, t, u, v, l, n, w, ao, ap, aq, ar float64
	_, _ = x, B
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 803962043236356
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	q = float64(32)
	d = Fn13622(m, q, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187188
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 804108072124416
	r = Fn17510(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187189
	c = Fn12007(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187190
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187191
	Fn12013(m, c, float64(0), float64(4))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187192
	k = float64(4)
	Fn12016(m, c, k, k, float64(7), k, float64(11), float64(0))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187193
	s = float64(27)
	Fn12016(m, c, float64(19), float64(0), s, float64(8), s, float64(16))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187194
	Fn12015(m, c, float64(27), float64(20))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187195
	t = float64(28)
	Fn12016(m, c, float64(27), float64(24), float64(23), t, float64(19), t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187196
	Fn12015(m, c, float64(-19), float64(28))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187197
	u = float64(-27)
	Fn12016(m, c, float64(-23), float64(28), u, float64(24), u, float64(20))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187198
	Fn12015(m, c, float64(-27), float64(16))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187199
	v = float64(0)
	Fn12016(m, c, float64(-27), float64(8), float64(-19), v, float64(-11), v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187200
	l = float64(4)
	Fn12016(m, c, float64(-7), l, float64(-4), l, float64(0), l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187201
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	n = *(*float64)(unsafe.Add(a, uint32(f)+24))
	if base.F64_eq(n, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187202
	if d == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187204
	e = Fn12079(m, f, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187205
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = Fn22911(m, 83039216)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187208
	w = base.F64_mul(base.F64_add(base.F64_add(r, r), float64(54)), float64(0.5))
	ao = *(*float64)(unsafe.Add(a, uint32(d)+16))
	ap = Fn17510(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = ap
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(w, base.F64_mul(ao, float64(-0.5)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187209
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187210
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+192))
	h = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187212
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+120))
	m.T0[aa].(func(*base.Module, int32, int32))(m, h, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187213
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn22911(m, 83039216)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187215
	aq = *(*float64)(unsafe.Add(a, uint32(d)+24))
	ar = Fn17510(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_add(aq, ar)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187216
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+192))
	j = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187218
	if j == o {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+120))
	m.T0[ak].(func(*base.Module, int32, int32))(m, j, c)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		am = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = am
		m.G0 = b + 48
		return
	}
a:
	return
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
func Fn17893(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, G, b, H, d, l, p, I, J, K, L, c, N, O, f, P int32
	var Q, R, n, S, T, U, q, V, W, X, Y, r, Z, aa, s, ab int32
	var ac, ad, g, ae, t, af, ag, ah, e, ai, o, aj, h, ak, i, al int32
	var am, an, ao, j, ap, aq, ar, as, at, k, au, av, aw, ax, ay, u int32
	var az, v, aA, aB, aC, aD, w, aE, aF, aG, aH, x, aI, aJ, aK, aL int32
	var y int64
	var z, A, aM, B, aN, aO, aP, C, D, E, aQ, aR, aS float64
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 761587895894020
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if l2 == F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177323
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l == 0 {
		goto b
	}
	p = Fn12321(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 177324
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177325
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	c = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 177327
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177328
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+184))
	n = m.T0[R].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177329
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	z = Fn17503(m, l0, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177330
	A = Fn17505(m, l0, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 177331
	if d == 0 {
		goto b
	}
	aM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177332
	B = *(*float64)(unsafe.Add(a, uint32(d)+16))
	q = Fn12062(m, base.F64_mul(B, float64(0.5)))
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177333
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+192))
	r = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177334
	Fn17894(m, l0, r, aN)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177335
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+192))
	g = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177337
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if g == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+192))
	e = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177338
	o = Fn13684(m, base.F64_add(z, float64(6)), A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177340
	if o == 0 {
		goto b
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	h = Fn13685(m, o, aO)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177341
	if h == 0 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177342
	i = Fn22911(m, 83039216)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177343
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = float64(0.5)
	D = base.F64_mul(base.F64_add(base.F64_sub(aM, z), float64(-6)), C)
	E = base.F64_mul(base.F64_sub(B, A), C)
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = E
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177344
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177345
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+192))
	j = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177347
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+120))
	m.T0[as].(func(*base.Module, int32, int32))(m, j, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177348
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	k = Fn22911(m, 83039216)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177350
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	aQ = Fn17506(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_add(E, aQ)
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_add(D, float64(6))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177351
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(aw+ax<<3)+192))
	u = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177353
	if f == v {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB<<3)+148))
	m.T0[aC].(func(*base.Module, int32, int32))(m, f, u)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aK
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 177354
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177355
	aR = *(*float64)(unsafe.Add(a, uint32(d)+16))
	w = Fn12062(m, base.F64_mul(aR, float64(0.5)))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177357
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if c == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(aF+aG<<3)+192))
	x = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 177358
	Fn17894(m, l0, x, aS)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17958(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, b, A, s, B, C, i, j, D, E, F, G, k, t, H int32
	var e, I, u, g, c, J, h, l, n, K, v, w, L, N, O, x int32
	var P, d, o, Q, R, S, T, U, V, p, W, X, Y, Z, aa, ab int32
	var q, ac, ad, ae, af, ag, ah, r, ai, aj, ak, al, am, an, ao, ap int32
	var f, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI float64
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18352
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	s = *(*int32)(unsafe.Add(a, _consts[163]))
	if s&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = s | 1
	Fn17728(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18354
	C = 0
	i = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == C {
		goto c
	}
	j = Fn5061(m, i, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18356
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto c
	}
	E = Fn5022(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18357
	G = 0
	k = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if l0 == G {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18358
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	t = Fn2179(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18360
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if k == 0 {
		goto c
	}
	e = Fn5063(m, k, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18361
	if e == u {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 4 < g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18362
	c = Fn22907(m, 82492040, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g < 1 {
		goto i
	}
	h = 0
	l = (c + 19) & -8
	n = (e + 15) & -4
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18387
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K <= h {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18388
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = Fn21101(m, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if w == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18389
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= h {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_s(N)
	x = h + 1
	if g != x {
		h = x
		l = l + 8
		n = n + 4
		goto j
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = (c + 19) & -8
	switch P + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18375
	q = Fn22911(m, 83299536)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18376
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= 0 {
		goto b
	}
	aB = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18377
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae <= 1 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18378
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af <= 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18379
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag <= 3 {
		goto b
	}
	aD = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18380
	aE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	Fn17729(m, q, aB, aC, aD, aE)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = q
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	m.G0 = b + 32
	return f
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	ao = Fn18204(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = ao
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18392
	goto e
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18391
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 18390
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18381
	r = Fn22911(m, 83299536)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18382
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj <= 0 {
		goto b
	}
	aF = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18383
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak <= 0 {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18384
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al <= 0 {
		goto b
	}
	aH = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18385
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am <= 0 {
		goto b
	}
	aI = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18386
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn17729(m, r, aF, aG, aH, aI)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = r
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18369
	p = Fn22911(m, 83299536)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18370
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X <= 0 {
		goto b
	}
	ax = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18371
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y <= 1 {
		goto b
	}
	ay = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18372
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z <= 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18373
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa <= 1 {
		goto b
	}
	az = *(*float64)(unsafe.Add(a, uint32(d)+16))
	aA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18374
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn17729(m, p, ax, ay, az, aA)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = p
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18363
	o = Fn22911(m, 83299536)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18364
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R <= 0 {
		goto b
	}
	at = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18365
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S <= 1 {
		goto b
	}
	au = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18366
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T <= 0 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18367
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U <= 1 {
		goto b
	}
	aw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18368
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn17729(m, o, at, au, av, aw)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = o
	goto d
}
func Fn18138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, D, b, E, r, F, s, G, H, c, g, I, J, K, L, h int32
	var N, t, O, d, P, Q, R, i, S, T, U, u, v, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, e, am int32
	var an, ao, ap, aq, ar, j, k, as, at, au, w, av, aw, ax, ay, l int32
	var az, x, aA, f, aB, aC, aD, n, aE, o, aF, y, aG, p, aH, q int32
	var aI, z, aJ, aK, aL, A, aM, aN, aO, aP, aQ, aR, aS int32
	var B int64
	_, _, _ = T, at, aK
	C = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 350636835078149
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	r = *(*int32)(unsafe.Add(a, _consts[166]))
	if r&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = r | 1
	Fn18130(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81640
	s = *(*int32)(unsafe.Add(a, _consts[167]))
	if s&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = s | 1
	Fn18299(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81641
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81642
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81643
	if g < 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I <= g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+g<<2)))
	if uint32(J+-8) < 4294967289 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81644
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81645
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	K = Fn1709(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81646
	h = Fn22911(m, 83306392)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81647
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	t = Fn1583(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81648
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	d = Fn22911(m, 82569200)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81649
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn1584(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81650
	R = *(*int32)(unsafe.Add(a, _consts[169]))
	i = Fn1572(m, d, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81652
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto b
	}
	T = Fn1572(m, i, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81653
	v = Fn1573(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81654
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn18134(m, h, v, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81655
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn22925(m, h)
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
	Fn22930(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aQ
	m.G0 = b + 48
	return
g:
	Z = *(*int32)(unsafe.Add(a, _consts[170]))
	if l1 != Z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81656
	aa = *(*int32)(unsafe.Add(a, _consts[140]))
	ab = Fn1736(m, l2, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81657
	ad = *(*int32)(unsafe.Add(a, _consts[171]))
	ae = Fn1736(m, l2, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81658
	ag = *(*int32)(unsafe.Add(a, _consts[172]))
	ah = Fn1736(m, l2, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81659
	aj = *(*int32)(unsafe.Add(a, _consts[173]))
	ak = Fn1736(m, l2, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81660
	e = Fn22911(m, 82569200)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81662
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	an = Fn1709(m, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn1571(m, e, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81663
	aq = Fn1709(m, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 1 {
		goto i
	}
	j = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81664
	k = Fn1702(m, l2, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k == 46 {
		goto k
	}
	if uint32(k+-58) < 4294967286 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81665
	at = Fn1586(m, e, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81663
	w = j + 1
	av = Fn1709(m, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if w < av {
		j = w
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81666
	ax = Fn21105(m, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81667
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	l = Fn22911(m, 83306392)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81668
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	x = Fn1583(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	f = Fn22911(m, 82569200)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81670
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	Fn1584(m, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81671
	aD = *(*int32)(unsafe.Add(a, _consts[174]))
	n = Fn1572(m, f, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81673
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if n == 0 {
		goto b
	}
	o = Fn1572(m, n, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81675
	if o == y {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[175]))
	p = Fn1572(m, o, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81677
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	q = Fn1572(m, p, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81679
	if q == z {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[176]))
	aK = Fn1572(m, q, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81680
	A = Fn1573(m, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81681
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn18134(m, l, A, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81682
	Fn22925(m, l)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, aa, b, z, A, s, ab, g, t, h, ac, ad, ae, af, B, ag int32
	var u, ah, i, ai, c, aj, d, ak, j, al, am, an, C, ao, D, ap int32
	var aq, k, E, ar, as, at, F, au, G, l, H, av, aw, ax, I, ay int32
	var J, v, az, n, aA, aB, aC, K, aD, L, o, N, aE, aF, aG, O int32
	var aH, P, w, aI, x, aJ, p, Q, aK, aL, aM, R, aN, S, T, e int32
	var aO, q, aP, aQ, r, aR, aS, aT, aU, aV, aW, aX, U, V, aY int32
	var W, X, aZ, Y, Z, a0, a1, a2, f, a3, a4 float64
	y = 0
	aa = m.G0
	b = aa - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if l2 == y {
		U = z
		V = y
		goto e
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180530
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if s == A {
		goto a
	}
	W = Fn20590(m, s, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180531
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180533
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == 0 {
		goto a
	}
	h = Fn4287(m, t, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180534
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+16))
	if af&-2 == 750 {
		T = h
		goto d
	}
	B = Fn25607(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if B != 0 {
		T = B
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180535
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	u = Fn20567(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180537
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if u == 0 {
		goto a
	}
	i = Fn4323(m, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180538
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto a
	}
	c = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180539
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if base.B2i32(0 < aj) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180540
	d = Fn4319(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180541
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180544
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+16))
	if 4294967293 < uint32(an+-5107) {
		D = j
		goto i
	}
	C = Fn25607(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if C == 0 {
		goto a
	}
	D = C
i:
	ap = Fn20521(m, D, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap < 1 {
		c = d
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180546
	if k == E {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+16))
	if at&-2 == 750 {
		G = k
		goto j
	}
	F = Fn25607(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if F == 0 {
		goto a
	}
	G = F
j:
	X = *(*float64)(unsafe.Add(a, uint32(G)+8))
	if c == 0 {
		f = X
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180548
	if l == H {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(av+aw<<3)+16))
	if 4294967293 < uint32(ax+-5107) {
		J = l
		goto k
	}
	I = Fn25607(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if I == 0 {
		goto a
	}
	J = I
k:
	v = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180550
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if v == 0 {
		goto a
	}
	aZ = Fn2380(m, v)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 180551
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180553
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB<<3)+16))
	if aC&-2 == 750 {
		L = n
		goto l
	}
	K = Fn25607(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if K == 0 {
		goto a
	}
	L = K
l:
	Y = *(*float64)(unsafe.Add(a, uint32(L)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180555
	if o == N {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = *(*int32)(unsafe.Add(a, uint32(aE+aF<<3)+16))
	if 4294967293 < uint32(aG+-5107) {
		P = o
		goto m
	}
	O = Fn25607(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if O == 0 {
		goto a
	}
	P = O
m:
	w = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180557
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if w == 0 {
		goto a
	}
	Z = Fn2380(m, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180559
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if x == 0 {
		goto a
	}
	a0 = Fn2380(m, x)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	f = base.F64_add(Y, base.F64_mul(base.F64_sub(X, Y), base.F64_div(base.F64_sub(a0, Z), base.F64_sub(aZ, Z))))
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 180563
	e = Fn22911(m, 83429568)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180564
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	q = Fn22911(m, 83102656)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180566
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	a3 = Fn20878(m, l0, l1, f)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = a3
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180567
	r = Fn22911(m, 83102656)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180569
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	a4 = Fn20878(m, l0, l1, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = a4
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = W
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	aW = base.I32_div_s(e-aV, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aU+aW))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	U = aX
	V = e
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return V
a:
	Fn22909(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	a2 = *(*float64)(unsafe.Add(a, uint32(T)+8))
	f = a2
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 180560
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180562
	if p == Q {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = *(*int32)(unsafe.Add(a, uint32(aK+aL<<3)+16))
	if aM&-2 == 750 {
		S = p
		goto n
	}
	R = Fn25607(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if R == 0 {
		goto a
	}
	S = R
n:
	a1 = *(*float64)(unsafe.Add(a, uint32(S)+8))
	f = a1
	goto c
}
func Fn20897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, b, H, i, I, e, J, K, L, N, O, P, Q, d, R int32
	var w, S, T, U, V, c, W, j, X, x, y, Y, Z, aa, ab, z int32
	var ac, k, ad, ae, l, af, ag, n, ah, ai, aj, o, ak, p, al, q int32
	var am, r, an, A, ao, ap, s, aq, ar, as, B, at, au, av, aw, C int32
	var ax, ay, az, t, aA, aB, aC, D, aD, aE int32
	var E int64
	var aF, aG, aH, aI, g, aJ, aK, aL, aM, aN, aO, u, aP, v, f, aQ float64
	var aR, aS, aT, h, aU, aV, aW float64
	_, _ = F, O
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 756090337755140
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	i = Fn20866(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176043
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto b
	}
	e = Fn12079(m, i, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176044
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176045
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+184))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176047
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn13861(m, base.F64_add(base.F64_convert_i32_s(Q), float64(-16)))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176048
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	w = Fn12062(m, float64(8))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176049
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+192))
	c = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176051
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	aF = Fn2380(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if base.F64_eq(aF, float64(0)) != 0 {
		g = float64(0)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176052
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if d == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176053
	aG = *(*float64)(unsafe.Add(a, uint32(d)+24))
	y = Fn12062(m, aG)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176054
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176055
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+192))
	z = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176057
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	aH = Fn2380(m, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176058
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn20869(m, l0, z, float64(0), aH)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176060
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	aI = Fn2380(m, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = base.F64_add(aI, float64(0))
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 176061
	aJ = Fn20870(m, l0, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176063
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n == 0 {
		goto b
	}
	aK = Fn20601(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if base.F64_gt(aJ, aK) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 176065
	aL = Fn20870(m, l0, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn20871(m, b, c, aL, float64(0), d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176067
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if o == 0 {
		goto b
	}
	aM = Fn2380(m, o)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if base.F64_ne(aM, float64(0)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176069
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if p == 0 {
		goto b
	}
	aN = Fn2380(m, p)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = base.F64_mul(aN, float64(0.5))
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176073
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if r == 0 {
		goto b
	}
	aP = Fn2380(m, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = g
	A = 1000
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 176074
	f = base.F64_add(u, v)
	Fn20869(m, l0, c, v, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176075
	aQ = Fn20870(m, l0, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176077
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if s == 0 {
		goto b
	}
	aR = Fn20601(m, s)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if base.F64_gt(aQ, aR) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 176079
	aS = Fn20870(m, l0, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn20871(m, b, c, aS, float64(0), d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176080
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176081
	aT = *(*float64)(unsafe.Add(a, uint32(d)+24))
	B = Fn12062(m, aT)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176082
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176083
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<3)+192))
	C = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176084
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	h = base.F64_add(base.F64_sub(aP, u), f)
	Fn20869(m, l0, C, f, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 176085
	aU = Fn20870(m, l0, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176087
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if t == 0 {
		goto b
	}
	aV = Fn20601(m, t)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if base.F64_gt(aU, aV) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 176089
	aW = Fn20870(m, l0, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn20871(m, b, c, aW, float64(0), d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	D = A + -1
	if D != 0 {
		v = h
		A = D
		goto g
	}
c:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aD
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176071
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if q == 0 {
		goto b
	}
	aO = Fn2380(m, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = aO
	goto f
}
func Fn21170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, c, w, x, l, y, e, z, A, B, f, C, D int32
	var g, E, F, h, G, i, H, n, I, J, o, K, L, N, O, p int32
	var P, Q, q, R, d, S, T, U, V, j, W, X, Y, Z, r, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, k, aK, aL, aM, aN int32
	var s int64
	_, _, _, _, _ = t, I, N, U, Y
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 179791625977860
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	c = Fn22911(m, 82646704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41862
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3419(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41863
	l = Fn21169(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41864
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	e = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41865
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41866
	B = *(*int32)(unsafe.Add(a, _consts[177]))
	f = Fn1572(m, e, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41868
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[178]))
	g = Fn1572(m, f, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41870
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[179]))
	h = Fn1572(m, g, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41872
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41874
	if i == n {
		goto b
	}
	I = Fn1586(m, i, 41)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 41875
	o = Fn1573(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41876
	Fn21171(m, c, o, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 41877
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 380534102425600
	p = Fn22911(m, 83439376)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41878
	q = Fn1583(m, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41879
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	d = Fn22911(m, 82569200)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41880
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41881
	U = Fn1586(m, d, 40)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41882
	j = Fn1572(m, d, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41884
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[180]))
	Y = Fn1572(m, j, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 41885
	r = Fn1573(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41886
	Fn21171(m, c, r, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 41887
	ac = *(*int32)(unsafe.Add(a, _consts[133]))
	Fn21171(m, c, ac, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41888
	ae = *(*int32)(unsafe.Add(a, _consts[181]))
	Fn21171(m, c, ae, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41889
	ag = *(*int32)(unsafe.Add(a, _consts[182]))
	Fn21171(m, c, ag, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41890
	ai = *(*int32)(unsafe.Add(a, _consts[183]))
	Fn21171(m, c, ai, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41891
	ak = *(*int32)(unsafe.Add(a, _consts[184]))
	Fn21171(m, c, ak, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41892
	am = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn21171(m, c, am, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41893
	ao = *(*int32)(unsafe.Add(a, _consts[186]))
	Fn21171(m, c, ao, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41894
	aq = *(*int32)(unsafe.Add(a, _consts[187]))
	Fn21171(m, c, aq, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41895
	as = *(*int32)(unsafe.Add(a, _consts[188]))
	Fn21171(m, c, as, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41896
	au = *(*int32)(unsafe.Add(a, _consts[189]))
	Fn21171(m, c, au, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41897
	aw = *(*int32)(unsafe.Add(a, _consts[190]))
	Fn21171(m, c, aw, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41898
	ay = *(*int32)(unsafe.Add(a, _consts[191]))
	Fn21171(m, c, ay, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41899
	aA = *(*int32)(unsafe.Add(a, _consts[192]))
	Fn21171(m, c, aA, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41900
	aC = *(*int32)(unsafe.Add(a, _consts[193]))
	Fn21171(m, c, aC, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41901
	aE = *(*int32)(unsafe.Add(a, _consts[133]))
	Fn21171(m, c, aE, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41902
	aG = *(*int32)(unsafe.Add(a, _consts[194]))
	Fn21171(m, c, aG, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41903
	aI = *(*int32)(unsafe.Add(a, _consts[133]))
	Fn21171(m, c, aI, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41904
	k = Fn22911(m, 83440848)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41905
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn21167(m, k, l0, b, c, l1)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aM
		m.G0 = b + 48
		return k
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
}
func Fn21211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, U, b, V, e, W, X, Y, Z, aa, c, l, n, ab, o, ac int32
	var w, d, ad, x, ae, p, af, y, f, ag, z, ah, A, ai, g, aj int32
	var B, h, ak, C, al, am, an, D, ao, E, i, ap, aq, ar, as, at int32
	var au, q, av, aw, F, j, G, ax, H, ay, az, r, aA, s, t, I int32
	var aB, aC, aD, u, aE, J, aF, K, aG, L, aH, aI, aJ, aK, N, O int32
	var aL, P, aM, Q, aN, R, aO, S, aP, aQ, aR, T, aS, aT int32
	var v int64
	k = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	e = b + 28
	base.MemoryFill(m, e, k, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76637
	if l1 == k {
		c = k
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if Y&-2 == 1462 {
		c = l1
		goto c
	}
	Z = Fn25607(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76638
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	n = Fn20799(m, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76641
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	o = Fn19197(m, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76642
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if l == 0 {
		goto b
	}
	d = Fn15613(m, l, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76646
	x = Fn8733(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76647
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	p = Fn21021(m, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76648
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if p == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76649
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	f = Fn5744(m, x, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76650
	if d == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76651
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	A = Fn15667(m, d, ah, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76652
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	g = Fn21025(m, l2, A, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76653
	if f == B {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76654
	h = Fn3618(m, f, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76655
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	C = 0
	if h == C {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+16))
	if uint32(an+-1) < 2 {
		E = h
		goto d
	}
	D = Fn25607(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if D != 0 {
		E = D
		goto d
	}
g:
	F = 0
	j = g
h:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76660
	ax = *(*int32)(unsafe.Add(a, _consts[195]))
	H = Fn15667(m, d, ax, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76661
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	az = *(*int32)(unsafe.Add(a, _consts[196]))
	r = Fn15668(m, d, az, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if r == 0 {
		u = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76662
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76663
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76665
	t = *(*int32)(unsafe.Add(a, uint32(s)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	if t == 0 {
		goto b
	}
	I = Fn12281(m, t, r)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if I != 0 {
		u = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76666
	aC = Fn8461(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = aC
i:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aS
	m.G0 = b + 64
	return T
a:
	return 0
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76656
	i = Fn3618(m, f, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76658
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76659
	if i != 0 {
		goto j
	}
	q = 0
f:
	av = Fn21026(m, g, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = E
	j = av
	goto h
j:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+16))
	if uint32(as+-1) < 2 {
		q = i
		goto f
	}
	at = Fn25607(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = at
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76667
	aE = *(*int32)(unsafe.Add(a, _consts[197]))
	J = Fn15668(m, d, aE, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76668
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = Fn21051(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76669
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	L = Fn21212(m, d, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76671
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if c == 0 {
		goto b
	}
	Fn5778(m, c, L)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76673
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aJ = Fn21196(m, c, H)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76675
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	if j == N {
		goto b
	}
	O = Fn20805(m, j)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76676
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	P = Fn18063(m, F)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76677
	aN = *(*int32)(unsafe.Add(a, _consts[198]))
	R = Fn15668(m, d, aN, Q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76678
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = Fn14136(m, R)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 76679
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	aQ = Fn21197(m, c, J, u, aJ, O, P, K, S)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	T = aQ
	goto i
}
func Fn21848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, S, b, T, U, l, V, W, g, X, n, Y, c, o, Z, aa int32
	var ab, ac, p, q, r, ad, ae, af, s, t, u, ag, ah, ai, v, w int32
	var x, aj, ak, al, y, z, A, am, an, ao, B, C, D, ap, aq, ar int32
	var as, E, F, G, at, au, h, av, H, aw, ax, ay, az, I, J, K int32
	var aA, L, N, e, f, aB, d, j, k, aC, O, aD, P, aE, aF, aG int32
	var i, aH, Q, aI, aJ, aK, aL, aM int32
	_ = R
	R = 0
	S = m.G0
	b = S - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if U != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93950
	l = *(*int32)(unsafe.Add(a, _consts[199]))
	if l&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[199])) = l | 1
	Fn21774(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93951
	W = 0
	g = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == W {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93952
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X <= 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32((g+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93953
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93954
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn21552(m, l1, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93955
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93956
	o = Fn1741(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	switch o + -48565 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
	if o == 49524 {
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93970
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	L = 89448624
	N = *(*int32)(unsafe.Add(a, _consts[201]))
	if N&1 != 0 {
		d = L
		goto c
	}
	e = L
	f = N
e:
	*(*int32)(unsafe.Add(a, _consts[201])) = f | 1
	Fn21773(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = e
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93973
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	k = Fn21701(m, j)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93975
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	O = Fn1703(m, k, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93976
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	P = Fn21396(m, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93977
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	Fn21552(m, l1, P)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93978
	aG = 0
	i = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == aG {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93979
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aH <= 2 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32((i+15)&-4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93980
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	Fn21552(m, l1, Q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aJ)
p:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aK
	m.G0 = b + 32
	return
f:
	Fn22930(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93963
	ax = *(*int32)(unsafe.Add(a, _consts[202]))
	ay = Fn1714(m, c, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93969
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = 89448624
	K = *(*int32)(unsafe.Add(a, _consts[201]))
	if K&1 == I {
		e = J
		f = K
		goto e
	}
	d = J
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93981
	G = *(*int32)(unsafe.Add(a, _consts[199]))
	if G&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[199])) = G | 1
	Fn21774(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93982
	au = 0
	h = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == au {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93983
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if av <= 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32((h+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93984
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93985
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn21552(m, l1, H)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto p
	}
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93957
	ap = *(*int32)(unsafe.Add(a, _consts[203]))
	aq = Fn1714(m, c, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93971
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	E = 89448600
	F = *(*int32)(unsafe.Add(a, _consts[201]))
	if F&1 != 0 {
		d = E
		goto c
	}
	e = E
	f = F
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93962
	am = *(*int32)(unsafe.Add(a, _consts[204]))
	an = Fn1714(m, c, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93968
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = 89448620
	D = *(*int32)(unsafe.Add(a, _consts[201]))
	if D&1 == B {
		e = C
		f = D
		goto e
	}
	d = C
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93961
	aj = *(*int32)(unsafe.Add(a, _consts[205]))
	ak = Fn1714(m, c, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93967
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	z = 89448616
	A = *(*int32)(unsafe.Add(a, _consts[201]))
	if A&1 == y {
		e = z
		f = A
		goto e
	}
	d = z
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93960
	ag = *(*int32)(unsafe.Add(a, _consts[206]))
	ah = Fn1714(m, c, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93966
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = 89448612
	x = *(*int32)(unsafe.Add(a, _consts[201]))
	if x&1 == v {
		e = w
		f = x
		goto e
	}
	d = w
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93959
	ad = *(*int32)(unsafe.Add(a, _consts[207]))
	ae = Fn1714(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93965
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	t = 89448608
	u = *(*int32)(unsafe.Add(a, _consts[201]))
	if u&1 == s {
		e = t
		f = u
		goto e
	}
	d = t
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93958
	aa = *(*int32)(unsafe.Add(a, _consts[208]))
	ab = Fn1714(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93964
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = 89448604
	r = *(*int32)(unsafe.Add(a, _consts[201]))
	if r&1 == p {
		e = q
		f = r
		goto e
	}
	d = q
	goto c
}
func Fn23459(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	return
}
func Fn23757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, b, y, t, z, A, B, C, c, D, E, F, d, G, H int32
	var I, e, J, K, L, f, N, O, P, g, Q, R, S, h, T, U int32
	var V, i, W, X, Y, j, Z, aa, ab, k, ac, ad, ae, l, af, ag int32
	var ah, n, ai, aj, ak, o, al, am, an, p, ao, ap, aq, q, ar, as int32
	var at, r, au, av, aw, u, ax, ay, az, aA, aB, v, aC, aD, aE, aF int32
	var aG int32
	var s int64
	_, _ = aA, aE
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33280
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	t = Fn22911(m, 83660912)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33281
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	A = *(*int32)(unsafe.Add(a, _consts[209]))
	Fn23753(m, b, l1, A, t)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33282
	Fn23756(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33283
	c = Fn22911(m, 83661168)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	E = *(*int32)(unsafe.Add(a, _consts[210]))
	Fn23752(m, b, l1, E, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33285
	d = Fn22911(m, 83661424)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33286
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	H = *(*int32)(unsafe.Add(a, _consts[211]))
	Fn23752(m, b, l1, H, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33287
	e = Fn22911(m, 83661680)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33288
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	K = *(*int32)(unsafe.Add(a, _consts[212]))
	Fn23752(m, b, l1, K, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33289
	f = Fn22911(m, 83661936)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	O = *(*int32)(unsafe.Add(a, _consts[213]))
	Fn23752(m, b, l1, O, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33291
	g = Fn22911(m, 83662192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33292
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	R = *(*int32)(unsafe.Add(a, _consts[214]))
	Fn23752(m, b, l1, R, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33293
	h = Fn22911(m, 83662448)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33294
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	U = *(*int32)(unsafe.Add(a, _consts[215]))
	Fn23752(m, b, l1, U, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33295
	i = Fn22911(m, 83662704)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	X = *(*int32)(unsafe.Add(a, _consts[216]))
	Fn23752(m, b, l1, X, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33297
	j = Fn22911(m, 83662960)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33298
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aa = *(*int32)(unsafe.Add(a, _consts[217]))
	Fn23752(m, b, l1, aa, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33299
	k = Fn22911(m, 83663216)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33300
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	ad = *(*int32)(unsafe.Add(a, _consts[218]))
	Fn23752(m, b, l1, ad, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33301
	l = Fn22911(m, 83663472)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33302
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	ag = *(*int32)(unsafe.Add(a, _consts[219]))
	Fn23752(m, b, l1, ag, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33303
	n = Fn22911(m, 83663728)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33304
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	aj = *(*int32)(unsafe.Add(a, _consts[220]))
	Fn23753(m, b, l1, aj, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33305
	o = Fn22911(m, 83663984)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33306
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	am = *(*int32)(unsafe.Add(a, _consts[221]))
	Fn23754(m, b, l1, am, o)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33307
	p = Fn22911(m, 83664240)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33308
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	ap = *(*int32)(unsafe.Add(a, _consts[222]))
	Fn23754(m, b, l1, ap, p)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33309
	q = Fn22911(m, 83664496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33310
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	as = *(*int32)(unsafe.Add(a, _consts[223]))
	Fn23754(m, b, l1, as, q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33311
	r = Fn22911(m, 83664752)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	av = *(*int32)(unsafe.Add(a, _consts[224]))
	Fn23754(m, b, l1, av, r)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33313
	s = 1
	u = Fn23732(m, l0, s, s, s)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33314
	if l1 != 0 {
		goto b
	}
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33315
	az = *(*int32)(unsafe.Add(a, _consts[225]))
	aA = Fn4068(m, l1, az, u)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	v = Fn23732(m, l0, 9999, 12, 31)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33317
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	aD = *(*int32)(unsafe.Add(a, _consts[226]))
	aE = Fn4068(m, l1, aD, v)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aG
	m.G0 = b + 32
	return
}
func Fn24371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, b, y, z, A, B, C, D, E, l, F, d, G, H, I int32
	var J, K, L, n, o, p, N, O, e, P, Q, f, R, S, q, r int32
	var T, U, V, W, X, Y, Z, aa, s, ab, g, ac, ad, ae, af, h int32
	var ag, ah, ai, aj, t, ak, i, al, am, an, ao, ap, aq, u, ar, j int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, c, aC, aD int32
	var v, k int64
	var aE float64
	_ = w
	w = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	switch l0 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38224
	ay = Fn2054(m, l2^l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = ay
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aC
	m.G0 = b + 48
	return c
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38225
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 163951786590208
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	aA = Fn24367(m, base.I64_extend_i32_s(l2)+base.I64_extend_i32_s(l1))
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = aA
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38223
	aw = Fn2054(m, l2|l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = aw
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38222
	au = Fn2054(m, l2&l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = au
	goto b
l:
	if l2 < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if uint32(l2) < 32 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38217
	an = Fn2054(m, l1>>31)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = an
	goto b
k:
	if l2 < 0 {
		goto q
	}
	if l1 == 0 {
		goto r
	}
	if 31 < uint32(l2) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38209
	ae = Fn24367(m, base.I64_extend_i32_s(l1)<<(uint(base.I64_extend_i32_u(l2))%64))
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = ae
	goto b
j:
	if l2 < 0 {
		goto t
	}
	switch l1 + 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	if 31 < uint32(l2) {
		goto x
	}
	if l2 != 0 {
		goto y
	}
	p = 1
z:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38194
	N = Fn2054(m, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38193
	K = Fn24370(m, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38192
	I = Fn24369(m, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto b
g:
	if l2 == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38188
	D = Fn1980(m, base.F64_div(base.F64_convert_i32_s(l1), base.F64_convert_i32_s(l2)))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38187
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 163960376524800
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	B = Fn24367(m, base.I64_extend_i32_s(l2)*base.I64_extend_i32_s(l1))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38186
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 163956081557504
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	z = Fn24367(m, base.I64_extend_i32_s(l1)-base.I64_extend_i32_s(l2))
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto b
	}
a:
	return 0
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38189
	l = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	F = *(*int32)(unsafe.Add(a, _consts[228]))
	d = Fn24163(m, l, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38191
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	Fn22925(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if l1 == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38205
	aE = Fn1564(m, base.F64_convert_i32_s(l1), base.F64_convert_i32_s(l2))
	a = m.M
	Z = Fn1980(m, aE)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38203
	X = Fn2054(m, base.B2i32(l2 == 0))
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38202
	V = Fn2054(m, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38201
	q = 1
	if l2&q != 0 {
		goto C
	}
	r = q
D:
	T = Fn2054(m, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = T
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38198
	f = Fn24364(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	Fn22925(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38195
	e = Fn24364(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	Fn22925(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	n = l2
	v = 1
F:
	k = v * base.I64_extend_i32_s(l1)
	if 4294967296 <= uint64(k+2147483648) {
		goto E
	}
	o = n + -1
	if o != 0 {
		n = o
		v = k
		goto F
	}
	p = base.I32_wrap_i64(k)
	goto z
C:
	r = -1
	goto D
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38206
	s = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	ab = *(*int32)(unsafe.Add(a, _consts[229]))
	g = Fn24163(m, s, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38208
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	Fn22925(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38214
	t = *(*int32)(unsafe.Add(a, _consts[230]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	ak = *(*int32)(unsafe.Add(a, _consts[231]))
	i = Fn24163(m, t, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto c
	}
	Fn22925(m, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38213
	ai = Fn2054(m, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38210
	h = Fn24364(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38212
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto c
	}
	Fn22925(m, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38219
	u = *(*int32)(unsafe.Add(a, _consts[230]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	ar = *(*int32)(unsafe.Add(a, _consts[231]))
	j = Fn24163(m, u, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38221
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto c
	}
	Fn22925(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38218
	ap = Fn2054(m, l1>>(uint(l2)%32))
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = ap
	goto b
}
func Fn25412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bt, c, Z, aa, ab, t, ac, e, ad, ae, af, ag, G, ah, u, ai int32
	var aj, ak, al, bu, bv, bw, p, bx, by, bz, am, bA, s, bB, bC, an int32
	var bD, ao, f, bE, bF, bG, bH, bI, H, ap, aq, I, J, ar, as, at int32
	var g, au, av, aw, ax, i, bJ, bK, bL, bM, bN, ay, az, K, bO, bP int32
	var bQ, L, aA, aB, N, O, aC, aD, aE, b, aF, aG, aH, aI, bR, bS int32
	var v, bT, bU, j, bV, bW, bX, bY, w, x, aJ, aK, aL, aM, bZ, b0 int32
	var aN, b1, b2, b3, b4, b5, aO, aP, b6, b7, aQ, aR, b8, b9, y, z int32
	var aS, aT, aU, aV, ca, cb, aW, cc, cd, ce, cf, cg, A, B, aX, aY int32
	var aZ, a0, ch, ci, a1, cj, ck, cl, cm, cn, co, a2, cp, cq, cr, cs int32
	var ct, cu, cv, a3, cw, cx, cy, cz, cA, cB, P, cC, cD, a4, cE, cF int32
	var Q, a5, a6, R, a7, cG, a8, cH, cI, cJ, cK, cL, cM, a9, cN, cO int32
	var ba, cP, cQ, cR, S int32
	var cS, cT, bb, bc, bd, be, cU, cV, bf, cW, bg, cX, cY, cZ, c0, c1 float32
	var c2, c3, c4, c5, bh, c6, bi, c7, c8, c9, da, db, dc, dd, de, df float32
	var bj, dg, bk, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt float32
	var du, dv, dw float32
	var T, U, V, C, D, bl, d, h, W, q, E, dx, k, bm, dy, bn float64
	var dz, dA, X, r, F, dB, l, bo, dC, bp, dD, dE, dF, n, bq, dG float64
	var br, dH, dI, o, Y float64
	var bs, dJ, dK, dL, dM int64
	_ = bC
	bt = m.G0
	c = bt - 48
	m.G0 = c
	if l2 == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cS = *(*float32)(unsafe.Add(a, uint32(l2)+12))
	cT = *(*float32)(unsafe.Add(a, uint32(l2)))
	bb = *(*float32)(unsafe.Add(a, uint32(l1)))
	bc = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	T = base.F64_sqrt(base.F64_promote_f32(base.F32_add(base.F32_mul(bb, bb), base.F32_mul(bc, bc))))
	bd = *(*float32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*float32)(unsafe.Add(a, uint32(l1)+12))
	U = base.F64_sqrt(base.F64_promote_f32(base.F32_add(base.F32_mul(bd, bd), base.F32_mul(be, be))))
	V = math.Float64frombits(uint64(0x7ff0000000000000))
	C = base.F64_abs(T)
	if base.F64_eq(C, V) != 0 {
		o = V
		goto a
	}
	D = base.F64_abs(U)
	if base.F64_eq(D, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		o = V
		goto a
	}
	bl = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ne(T, T) != 0 {
		o = bl
		goto a
	}
	if base.F64_ne(U, U) != 0 {
		o = bl
		goto a
	}
	ab = base.F64_gt(D, C)
	if ab != 0 {
		goto j
	}
	d = C
k:
	if ab != 0 {
		goto l
	}
	h = D
m:
	if base.F64_eq(h, float64(0)) != 0 {
		o = d
		goto a
	}
	if base.F64_eq(base.F64_sub(d, h), d) != 0 {
		o = d
		goto a
	}
	if base.F64_gt(d, float64(9.480751908109176e+153)) == 0 {
		goto n
	}
	W = float64(4.6841138145405905e-170)
	q = base.F64_mul(d, W)
	E = base.F64_mul(h, W)
	dx = Fn40(m, q, q, base.F64_mul(E, E))
	a = m.M
	k = base.F64_sqrt(dx)
	bm = base.F64_mul(k, k)
	dy = Fn40(m, k, k, base.F64_neg(bm))
	a = m.M
	bn = base.F64_mul(q, q)
	dz = Fn40(m, base.F64_neg(E), E, base.F64_sub(bm, bn))
	a = m.M
	dA = Fn40(m, q, q, base.F64_neg(bn))
	a = m.M
	Y = base.F64_div(base.F64_sub(k, base.F64_div(base.F64_sub(base.F64_add(dy, dz), dA), base.F64_add(k, k))), W)
d:
	t = Fn90(m, 1, 120)
	a = m.M
	if t == 0 {
		goto o
	}
	ac = -1
	*(*int32)(unsafe.Add(a, uint32(t)+112)) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = ac
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = 2
	if Z == ad {
		goto p
	}
	ae = base.B2i32(Z == 1)
q:
	af = 1
	if aa == af {
		goto r
	}
	ag = 3
s:
	if aa == 2 {
		goto t
	}
	G = ag
u:
	ah = base.I32_trunc_sat_f32_s(base.F32_mul(cS, float32(65536)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_div(Y, float64(1.4142135381698608)), base.F64_promote_f32(cT)), float64(0.5)), float64(64)))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+116)) = uint8(u)
	ai = -1
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = u
	*(*uint8)(unsafe.Add(a, uint32(e)+88)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = G
	aj = 65536
	if aj < ah {
		goto v
	}
	ak = aj
w:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if al != 0 {
		goto x
	}
	bu = Fn25412(m, l0, l1, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	s = bu
y:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = Fn25371(m, bB, s)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = m.G0
	ao = 16
	f = bD - ao
	m.G0 = f
	Fn25367(m, an+64, f+12, f+8)
	a = m.M
	Fn25367(m, an+92, f+4, f)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bE + bF
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c+44))) = bG + bH
	m.G0 = f + ao
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = H + bI
	aq = ap << 3
	I = 7
	J = -8
	ar = (ap + I) & J
	as = (H<<2 + I) & J
	at = 28
	g = Fn83(m, aq+(H+I)&J+ar+as+at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	au = g + at
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = au
	av = au + aq
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	aw = av + ar
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aw + as
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25369(m, ax, 0, g)
	a = m.M
	Fn25369(m, ax, 1, g)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+72))
	Fn88(m, bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(i)+76))
	Fn88(m, bK)
	a = m.M
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+88)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(i)+100))
	Fn88(m, bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(i)+104))
	Fn88(m, bN)
	a = m.M
	Fn88(m, i)
	a = m.M
z:
	if s == 0 {
		goto A
	}
	bs = *(*int64)(unsafe.Add(a, uint32(s+-8)))
	ay = base.I32_wrap_i64(bs)
	az = int32(1) << (uint(ay) % 32)
	Fn86(m, s-az, int32(int64(az)+int64(base.I32_wrap_i64(int64(uint64(bs)>>5)))), ay)
	a = m.M
A:
	S = g
e:
	m.G0 = c + 48
	return S
i:
	K = c + 32
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = L + bQ
	aB = aA << 3
	N = 7
	O = -8
	aC = (aA + N) & O
	aD = (L<<2 + N) & O
	aE = 28
	b = Fn83(m, aB+(L+N)&O+aC+aD+aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	aF = b + aE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = aF + aB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	aH = aG + aC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH + aD
	aI = c + 32
	bR = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if base.B2i32(bR < bS) == 0 {
		goto B
	}
C:
	v = c + 32
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	j = bT + bU<<3
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	switch bV {
	case 0, 1, 3:
		goto D
	case 2:
		goto E
	default:
	}
f:
	bW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bW + bX
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	switch bY {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
	}
g:
	a9 = c + 32
	cN = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cN < cO {
		goto C
	}
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ba == 0 {
		S = b
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(cP+cQ<<2))) = ba + -1
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR + 1
	S = b
	goto e
a:
	Y = o
	goto d
j:
	d = D
	goto k
l:
	h = C
	goto m
n:
	if base.F64_lt(h, float64(1.4916681462400413e-154)) != 0 {
		X = float64(4.6841138145405905e-170)
		r = base.F64_div(d, X)
		F = base.F64_div(h, X)
		dB = Fn40(m, r, r, base.F64_mul(F, F))
		a = m.M
		l = base.F64_sqrt(dB)
		bo = base.F64_mul(l, l)
		dC = Fn40(m, l, l, base.F64_neg(bo))
		a = m.M
		bp = base.F64_mul(r, r)
		dD = Fn40(m, base.F64_neg(F), F, base.F64_sub(bo, bp))
		a = m.M
		dE = Fn40(m, r, r, base.F64_neg(bp))
		a = m.M
		Y = base.F64_mul(base.F64_sub(l, base.F64_div(base.F64_sub(base.F64_add(dC, dD), dE), base.F64_add(l, l))), X)
		goto d
	}
	dF = Fn40(m, d, d, base.F64_mul(h, h))
	a = m.M
	n = base.F64_sqrt(dF)
	bq = base.F64_mul(n, n)
	dG = Fn40(m, n, n, base.F64_neg(bq))
	a = m.M
	br = base.F64_mul(d, d)
	dH = Fn40(m, base.F64_neg(h), h, base.F64_sub(bq, br))
	a = m.M
	dI = Fn40(m, d, d, base.F64_neg(br))
	a = m.M
	o = base.F64_sub(n, base.F64_div(base.F64_sub(base.F64_add(dG, dH), dI), base.F64_add(n, n)))
	goto a
p:
	ae = ad
	goto q
r:
	ag = 0
	goto s
t:
	G = af
	goto u
v:
	ak = ah
	goto w
x:
	cU = *(*float32)(unsafe.Add(a, uint32(l2)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	p = Fn25405(m, l0, cU, bw, al)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	by = Fn25412(m, p, l1, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	if p == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = am + -1
	if am != 1 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)+24))
	Fn88(m, bA)
	a = m.M
	Fn88(m, p)
	a = m.M
h:
	s = by
	goto y
c:
	return 0
b:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM + 1
	goto g
I:
	P = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(cC+cD))) = uint8(P)
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a4 == P {
		Q = P
		goto J
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+a4<<2+-4)))
	Q = cF + 1
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q == a5 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = 3
	a7 = Q << (uint(R) % 32)
	cG = *(*int32)(unsafe.Add(a, uint32(a6+a7)))
	*(*int32)(unsafe.Add(a, uint32(a6+a5<<(uint(R)%32)))) = cG
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(a8+a7)+4))
	*(*int32)(unsafe.Add(a, uint32(a8+cH<<(uint(R)%32))+4)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ+cK))) = uint8(cL)
	goto b
H:
	A = c
	B = c
	aX = 3
K:
	df = *(*float32)(unsafe.Add(a, uint32(l1)+16))
	bj = *(*float32)(unsafe.Add(a, uint32(A)))
	dg = *(*float32)(unsafe.Add(a, uint32(l1)))
	aY = 4
	bk = *(*float32)(unsafe.Add(a, uint32(A+aY)))
	dh = *(*float32)(unsafe.Add(a, uint32(l1)+8))
	*(*float32)(unsafe.Add(a, uint32(B))) = base.F32_add(df, base.F32_add(base.F32_mul(bj, dg), base.F32_mul(bk, dh)))
	di = *(*float32)(unsafe.Add(a, uint32(l1)+20))
	dj = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*float32)(unsafe.Add(a, uint32(l1)+12))
	*(*float32)(unsafe.Add(a, uint32(B+aY))) = base.F32_add(di, base.F32_add(base.F32_mul(bj, dj), base.F32_mul(bk, dk)))
	aZ = 8
	a0 = aX + -1
	if a0 != 0 {
		A = A + aZ
		B = B + aZ
		aX = a0
		goto K
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dl = *(*float32)(unsafe.Add(a, uint32(c)))
	dm = Fn25652(m, base.F32_mul(dl, float32(64)))
	a = m.M
	dn = *(*float32)(unsafe.Add(a, uint32(c)+20))
	do = *(*float32)(unsafe.Add(a, uint32(c)+16))
	dp = *(*float32)(unsafe.Add(a, uint32(c)+12))
	dq = *(*float32)(unsafe.Add(a, uint32(c)+8))
	dr = *(*float32)(unsafe.Add(a, uint32(c)+4))
	a1 = 3
	*(*int32)(unsafe.Add(a, uint32(ci+ch<<(uint(a1)%32)))) = base.I32_trunc_sat_f32_s(dm)
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ds = Fn25652(m, base.F32_mul(dr, float32(64)))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj+ck<<(uint(a1)%32))+4)) = base.I32_trunc_sat_f32_s(ds)
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = 2
	*(*uint8)(unsafe.Add(a, uint32(cl+cm))) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = co + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	cp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dt = Fn25652(m, base.F32_mul(dq, float32(64)))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp+a2<<3))) = base.I32_trunc_sat_f32_s(dt)
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	du = Fn25652(m, base.F32_mul(dp, float32(64)))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq+cr<<3)+4)) = base.I32_trunc_sat_f32_s(du)
	cs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cu = 2
	*(*uint8)(unsafe.Add(a, uint32(cs+ct))) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = cv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dv = Fn25652(m, base.F32_mul(do, float32(64)))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw+a3<<3))) = base.I32_trunc_sat_f32_s(dv)
	cx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dw = Fn25652(m, base.F32_mul(dn, float32(64)))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx+cy<<3)+4)) = base.I32_trunc_sat_f32_s(dw)
	cz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(cz+cA))) = uint8(cB)
	goto b
G:
	y = c
	z = c
	aS = 1
L:
	c5 = *(*float32)(unsafe.Add(a, uint32(l1)+16))
	bh = *(*float32)(unsafe.Add(a, uint32(y)))
	c6 = *(*float32)(unsafe.Add(a, uint32(l1)))
	aT = 4
	bi = *(*float32)(unsafe.Add(a, uint32(y+aT)))
	c7 = *(*float32)(unsafe.Add(a, uint32(l1)+8))
	*(*float32)(unsafe.Add(a, uint32(z))) = base.F32_add(c5, base.F32_add(base.F32_mul(bh, c6), base.F32_mul(bi, c7)))
	c8 = *(*float32)(unsafe.Add(a, uint32(l1)+20))
	c9 = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	da = *(*float32)(unsafe.Add(a, uint32(l1)+12))
	*(*float32)(unsafe.Add(a, uint32(z+aT))) = base.F32_add(c8, base.F32_add(base.F32_mul(bh, c9), base.F32_mul(bi, da)))
	aU = 8
	aV = aS + -1
	if aV != 0 {
		y = y + aU
		z = z + aU
		aS = aV
		goto L
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	db = *(*float32)(unsafe.Add(a, uint32(c)))
	dc = Fn25652(m, base.F32_mul(db, float32(64)))
	a = m.M
	dd = *(*float32)(unsafe.Add(a, uint32(c)+4))
	aW = 3
	*(*int32)(unsafe.Add(a, uint32(cb+ca<<(uint(aW)%32)))) = base.I32_trunc_sat_f32_s(dc)
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	de = Fn25652(m, base.F32_mul(dd, float32(64)))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc+cd<<(uint(aW)%32))+4)) = base.I32_trunc_sat_f32_s(de)
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(ce+cf))) = uint8(cg)
	goto b
F:
	w = c
	x = c
	aJ = 1
M:
	cV = *(*float32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*float32)(unsafe.Add(a, uint32(w)))
	cW = *(*float32)(unsafe.Add(a, uint32(l1)))
	aK = 4
	bg = *(*float32)(unsafe.Add(a, uint32(w+aK)))
	cX = *(*float32)(unsafe.Add(a, uint32(l1)+8))
	*(*float32)(unsafe.Add(a, uint32(x))) = base.F32_add(cV, base.F32_add(base.F32_mul(bf, cW), base.F32_mul(bg, cX)))
	cY = *(*float32)(unsafe.Add(a, uint32(l1)+20))
	cZ = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*float32)(unsafe.Add(a, uint32(l1)+12))
	*(*float32)(unsafe.Add(a, uint32(x+aK))) = base.F32_add(cY, base.F32_add(base.F32_mul(bf, cZ), base.F32_mul(bg, c0)))
	aL = 8
	aM = aJ + -1
	if aM != 0 {
		w = w + aL
		x = x + aL
		aJ = aM
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c1 = *(*float32)(unsafe.Add(a, uint32(c)))
	c2 = Fn25652(m, base.F32_mul(c1, float32(64)))
	a = m.M
	c3 = *(*float32)(unsafe.Add(a, uint32(c)+4))
	aN = 3
	*(*int32)(unsafe.Add(a, uint32(b0+bZ<<(uint(aN)%32)))) = base.I32_trunc_sat_f32_s(c2)
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c4 = Fn25652(m, base.F32_mul(c3, float32(64)))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1+b2<<(uint(aN)%32))+4)) = base.I32_trunc_sat_f32_s(c4)
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b3+b4))) = uint8(b5)
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP == 0 {
		aR = aO
		goto N
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b6+aO<<2))) = aP + -1
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = aQ
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b8+aR))) = uint8(b9)
	goto b
E:
	dK = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dM
	goto f
D:
	dJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = dJ
	goto f
}
