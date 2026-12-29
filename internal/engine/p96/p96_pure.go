package p96

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p95"
	"math"
	"unsafe"
)

func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, c, d, e, i, u, f, g, j, h, v int32
	var k, l, n, w, x, o, y int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 111096
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if s&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111097
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111098
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if c == d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111099
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111100
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111101
	if d == i {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+24))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111102
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
		k = f
		l = u
		goto c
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
b:
	return 0
c:
	n = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	x = *(*int32)(unsafe.Add(a, uint32(k)+24))
	m.G0 = b + 32
	o = l - x
	return base.B2i32(n < o) - base.B2i32(o < n)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111103
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 111104
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == j {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	k = h
	l = v
	goto c
}
func Fn761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, U, V, W, j, X, D, k, l, d, Y, Z, aa, ab int32
	var E, ac, n, ad, F, o, p, e, ae, af, ag, ah, G, ai, f, H int32
	var aj, ak, q, al, g, I, am, an, r, ao, J, ap, aq, ar, as, at int32
	var au, av, c, s, t, aw, K, u, L, v, w, h, ax, ay, az, aA int32
	var N, aB, x, aC, y, O, z, A, i, aD, aE, aF, aG, P, aH, Q int32
	var aI, aJ, B, aK, aL, R, aM, aN, C, aO, aP, aQ int32
	S = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146514
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	V = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if V&1 != 0 {
		goto h
	}
	Fn25031(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146515
	j = Fn24937(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146516
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	D = j
	k = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146518
	l = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	d = Fn24729(m, l, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146519
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+16))
	if uint32(ab+-5335) < 2 {
		g = d
		goto c
	}
	E = Fn25607(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if E != 0 {
		g = E
		goto c
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146522
	n = Fn24936(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146523
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	F = n
	o = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146525
	p = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	e = Fn24729(m, p, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146526
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+16))
	if uint32(ah+-5335) < 2 {
		f = e
		goto l
	}
	G = Fn25607(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	f = G
l:
	if f == l1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146527
	H = Fn536(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146528
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	Fn761(m, H, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146522
	q = Fn24936(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146523
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q != 0 {
		F = q
		o = o + 1
		goto k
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
a:
	return
n:
	if l1 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146529
	J = Fn536(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146530
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	aq = Fn24918(m, J)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aq != l1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146531
	as = Fn536(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
	s = 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146533
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	t = Fn24916(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146534
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if t == 0 {
		goto b
	}
	K = 0
	u = K
	L = t
	v = K
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146536
	w = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if w == 0 {
		goto b
	}
	h = Fn24729(m, w, v)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146537
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+16))
	if uint32(aA+-5335) < 2 {
		R = h
		goto f
	}
	N = Fn25607(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if N != 0 {
		R = N
		goto f
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146539
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = Fn24891(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146540
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if x == 0 {
		goto b
	}
	y = u
	O = x
	z = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146542
	A = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if A == 0 {
		goto b
	}
	i = Fn24729(m, A, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146543
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(aE+aF<<3)+16))
	if uint32(aG+-5335) < 2 {
		Q = i
		goto t
	}
	P = Fn25607(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if P == 0 {
		goto g
	}
	Q = P
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146544
	aI = Fn762(m, Q, c, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146539
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	B = Fn24891(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146540
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	if B == 0 {
		goto b
	}
	y = aI + y
	O = B
	z = z + 1
	goto s
d:
	goto n
c:
	if g == l1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146520
	I = Fn537(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146521
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	Fn761(m, I, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146515
	r = Fn24937(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146516
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r != 0 {
		D = r
		k = k + 1
		goto i
	}
	goto b
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aP
	m.G0 = b + 32
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146532
	au = Fn537(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = au
	s = -1
	goto p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146538
	aM = Fn762(m, R, c, s)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146533
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	C = Fn24916(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146534
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if C == 0 {
		goto b
	}
	u = aM + u
	L = C
	v = v + 1
	goto q
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146545
	Fn24945(m, l1, y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
g:
	goto v
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, d, i, j, e, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 116432
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = d | 1
	Fn820(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116433
	if l1 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116434
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	e = Fn1247(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116435
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn831(m, l0, e, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	m.G0 = b + 32
	return
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, K, b, L, r, N, O, P, d, Q, j, R, f, S, s, t int32
	var u, e, l, T, v, g, w, n, k, U, V, W, X, Y, Z, c int32
	var x, y, z, A, B, C, D, aa, o, ab, ac, p, ad, ae, q, E int32
	var af, ag, F, ah, ai, aj, G int32
	var H int64
	var ak, al, am, an, ao, ap, aq, ar, as, I, h, i, at, au, av, aw float64
	J = 0
	K = m.G0
	b = K - 48
	m.G0 = b
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 500088812077061
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if r&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = r | 1
	Fn820(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116437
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116438
	d = Fn22911(m, 82545344)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116440
	j = Fn22911(m, 82545344)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116441
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116442
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116443
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	if l0 == 0 {
		goto b
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116444
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	al = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_sub(ak, al)
	am = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	an = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_sub(am, an)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116445
	Fn1220(m, f, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = d + 24
	t = d + 16
	if l2 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116446
	e = *(*int32)(unsafe.Add(a, uint32(u)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	ao = *(*float64)(unsafe.Add(a, uint32(e)+16))
	ap = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_add(ao, ap)
	aq = *(*float64)(unsafe.Add(a, uint32(e)+24))
	ar = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_add(aq, ar)
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto d
	}
	if l < 1 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if T != 0 {
		goto h
	}
	v = s
i:
	as = *(*float64)(unsafe.Add(a, uint32(v)))
	I = base.F64_div(as, base.F64_convert_i32_s(l))
	g = 0
j:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116448
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if n == w {
		goto b
	}
	k = Fn24729(m, n, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116449
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k != 0 {
		goto k
	}
	c = 0
e:
	h = base.F64_mul(I, base.F64_convert_i32_u(g+1))
	if base.F64_lt(base.F64_abs(h), float64(2.147483648e+09)) == 0 {
		goto l
	}
	z = base.I32_trunc_sat_f64_s(h)
m:
	G = 0
	i = base.F64_mul(I, base.F64_convert_i32_u(g+G))
	if base.F64_lt(base.F64_abs(i), float64(2.147483648e+09)) == G {
		goto n
	}
	C = base.I32_trunc_sat_f64_s(i)
o:
	D = z - C
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if aa == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116450
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116451
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116452
	at = *(*float64)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	au = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	ab = Fn1529(m, base.F64_add(at, base.F64_convert_i32_s(D)), au)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = ab
	E = 116453
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	Fn1220(m, j, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn830(m, c, j, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = g + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F < ah {
		g = F
		goto j
	}
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 48
	return
a:
	return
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
	v = t
	goto i
k:
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if X&-2 == 5362 {
		c = k
		goto e
	}
	Y = Fn25607(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto e
l:
	if base.F64_gt(h, float64(0)) != 0 {
		goto r
	}
	x = -2147483648
s:
	if base.F64_ne(h, h) != 0 {
		goto t
	}
	y = x
u:
	z = y
	goto m
r:
	x = 2147483647
	goto s
t:
	y = 0
	goto u
n:
	if base.F64_gt(i, float64(0)) != 0 {
		goto v
	}
	A = -2147483648
w:
	if base.F64_ne(i, i) != 0 {
		goto x
	}
	B = A
y:
	C = B
	goto o
v:
	A = 2147483647
	goto w
x:
	B = 0
	goto y
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116454
	if c == 0 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116455
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 116456
	aw = *(*float64)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ad = Fn1529(m, av, base.F64_add(aw, base.F64_convert_i32_s(D)))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = ad
	E = 116457
	goto q
}
func Fn933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, G, b, H, I, J, K, L, N, O, P, Q, R, o, S, T int32
	var p, U, V, q, f, W, X, d, Y, l, Z, r, aa, c, ab, s int32
	var ac, ad, t, ae, af, ag, ah, i, ai, aj, ak, u, al, v, am, w int32
	var an, ao, ap, aq, ar, as, at, n, au, av, e, aw, g, h, ax, j int32
	var x, ay, y, az, z, aA, k, A, aB, B, aC, C, aD, aE, aF, aG int32
	var aH, D, aI, aJ, aK, aL, aM int32
	var E int64
	var aN, aO, aP, aQ float64
	_ = F
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 632296495382532
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if I&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147219
	K = Fn24951(m, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	o = -1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147222
	S = Fn24810(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147223
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	p = S + 1
	U = Fn24810(m, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < p {
		goto h
	}
	q = l1
	f = p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147224
	W = Fn24810(m, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= f {
		g = l2
		goto j
	}
	if o != f {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147225
	d = Fn22911(m, 82545344)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147226
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147227
	l = Fn24951(m, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147228
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147229
	r = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Fn1220(m, d, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147230
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn934(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147231
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = Fn24951(m, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Fn24894(m, c, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147233
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn543(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147234
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	af = Fn24862(m, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn24900(m, c, base.F64_convert_i32_s(af))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147236
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147238
	i = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+16))
	if uint32(ak+-5351) < 2 {
		v = i
		goto l
	}
	u = Fn25607(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	v = u
l:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v)+56)))
	if am != 0 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147239
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn543(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147240
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	ao = Fn24847(m, w)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147241
	aN = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn24890(m, c, aN)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147242
	aO = *(*float64)(unsafe.Add(a, uint32(d)+24))
	Fn24930(m, c, aO)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147247
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn24926(m, e, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147248
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn917(m, q, g, l3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147249
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	x = Fn536(m, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	y = Fn935(m, x)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147251
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if j == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147252
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aA <= y {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32((j+15)&-4+y<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147253
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	A = Fn537(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	B = Fn935(m, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147255
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if k == C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147256
	aD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aD <= B {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32((k+15)&-4+B<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147258
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aF = Fn24968(m, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn24969(m, h, aE*aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147223
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	D = f + 1
	aI = Fn24810(m, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if D <= aI {
		q = g
		f = D
		goto i
	}
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aK
	m.G0 = b + 32
	return
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147220
	N = Fn24810(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147221
	P = Fn24810(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = base.I32_div_s(N+P, int32(2))
	o = R
	goto g
d:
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
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147245
	n = Fn934(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147246
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	Fn931(m, l0, n)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = n
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147243
	aP = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn24890(m, c, aP)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 147244
	aQ = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn24930(m, c, aQ)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = c
	goto c
}
func Fn941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, E, b, F, G, H, I, t, J, e, K, L, N, O, u, P int32
	var Q, R, v, k, l, S, g, T, U, V, W, X, Y, d, Z, aa int32
	var c, n, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, f, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, w, aF, h, x, aG, i, o, aH, aI, aJ, aK, y, aL, p, aM int32
	var q, j, aN, aO, aP, aQ, aR, aS, r, z, aT, A, aU, aV, aW, aX int32
	var s, aY, aZ, a0 int32
	var B, C int64
	_, _, _, _, _ = af, ai, al, ao, ar
	D = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 623470337589253
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + G
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	H = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if H&1 != 0 {
		goto g
	}
	Fn25031(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145164
	t = Fn626(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	e = t
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145165
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	K = Fn24927(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 7 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145166
	Fn903(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145167
	Fn24881(m, e, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145168
	u = Fn627(m, l0, l1, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u != 0 {
		e = u
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145169
	Q = Fn24857(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 1 {
		goto b
	}
	v = b + 28
	k = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145170
	l = Fn24821(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto c
	}
	g = Fn24729(m, l, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145173
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto l
	}
	d = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145174
	Z = Fn626(m, l0, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
f:
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145175
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	n = Fn627(m, l0, d, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	ac = Fn24927(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145177
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	af = Fn24794(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145178
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = Fn24794(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145179
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	al = Fn24794(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145180
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = Fn24794(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145181
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = Fn24794(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145182
	f = Fn24843(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if au != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145183
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	av = Fn901(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if c != av {
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145187
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	Fn24877(m, c, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145189
	ay = Fn24878(m, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145190
	aA = Fn24878(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn24879(m, f, ay+aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145191
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn24881(m, c, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145192
	Fn24928(m, c, 7)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145193
	w = Fn526(m, l0, d, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if w == 0 {
		c = n
		goto f
	}
	h = w
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145194
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	x = Fn24961(m, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	i = x
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145195
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	o = Fn537(m, i)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145196
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	aI = Fn24908(m, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145197
	Fn24881(m, o, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145198
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	y = Fn537(m, i)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145199
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	p = Fn24916(m, y)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145200
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145202
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if q == 0 {
		goto c
	}
	j = Fn24729(m, q, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145203
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO+aP<<3)+16))
	if uint32(aQ+-5335) < 2 {
		r = j
		goto s
	}
	aR = Fn25607(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	r = aR
s:
	if r != 0 {
		i = r
		goto r
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145204
	z = Fn528(m, l0, d, h)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if z == 0 {
		c = n
		goto f
	}
	h = z
	goto q
a:
	return
p:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(v))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145184
	s = Fn22911(m, 82582192)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145185
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Fn1610(m, s)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145186
	Fn22925(m, s)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aW
	m.G0 = b + 48
	return
l:
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if uint32(W+-5331) < 2 {
		d = g
		goto e
	}
	X = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145169
	A = k + 1
	aU = Fn24857(m, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if A <= aU {
		k = A
		goto k
	}
	goto b
	goto b
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, N, b, O, P, Q, R, S, T, U, n, o, V, f, W, X int32
	var Y, Z, aa, ab, p, ac, z, ad, ae, A, af, ag, ah, d, q, ai int32
	var B, e, g, aj, ak, al, am, C, an, D, ao, r, ap, h, aq, ar int32
	var as, at, E, au, F, s, i, av, aw, ax, ay, az, aA, c, aB, t int32
	var aC, aD, u, aE, G, j, v, k, aF, aG, aH, aI, H, aJ, l, aK int32
	var aL, aM, I, J, w, aN, x, aO, aP, aQ, K, aR, aS, y, aT, aU int32
	var aV int32
	L = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138526
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	P = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if P&1 != 0 {
		goto g
	}
	Fn25031(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138527
	if l0 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if R == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = 0
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if S == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138528
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	T = Fn24857(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 1 {
		goto j
	}
	n = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138529
	o = Fn24821(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138531
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	f = Fn24729(m, o, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138533
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		goto l
	}
	p = 0
d:
	Fn1025(m, l0, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138528
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	z = n + 1
	ad = Fn24857(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if z <= ad {
		n = z
		goto k
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138534
	A = Fn24853(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138535
	ag = Fn24849(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < A {
		goto e
	}
	d = A
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138536
	q = Fn24864(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138538
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	B = q
	e = 0
n:
	g = Fn24721(m, B, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138540
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+16))
	if am&-2 == 5442 {
		D = g
		goto o
	}
	C = Fn25607(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	D = C
o:
	ao = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if ao <= e {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138541
	r = Fn24864(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138543
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto b
	}
	h = Fn24721(m, r, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138545
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+16))
	if at&-2 == 5442 {
		F = h
		goto q
	}
	E = Fn25607(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	F = E
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138547
	s = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto b
	}
	i = Fn24729(m, s, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138548
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i != 0 {
		goto r
	}
	c = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138549
	Fn24914(m, c, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138550
	t = Fn24884(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138551
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if t == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aD == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138552
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn24884(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138553
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if u == 0 {
		goto b
	}
	G = u
	j = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138555
	v = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == 0 {
		goto b
	}
	k = Fn24729(m, v, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH<<3)+16))
	if uint32(aI+-5335) < 2 {
		l = k
		goto t
	}
	H = Fn25607(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	l = H
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138557
	aK = Fn24970(m, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 4 {
		J = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138558
	Fn1088(m, l)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138559
	I = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if I == 0 {
		goto b
	}
	J = j + -1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138552
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn24884(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138553
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if w != 0 {
		G = w
		j = J + 1
		goto s
	}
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
a:
	return
e:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aV
	m.G0 = b + 32
	return
l:
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+16))
	if uint32(Z+-5331) < 2 {
		p = f
		goto d
	}
	aa = Fn25607(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = aa
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138536
	y = Fn24864(m, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138538
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	if y != 0 {
		B = y
		e = e + 1
		goto n
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138560
	x = Fn24864(m, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138562
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if x == 0 {
		goto b
	}
	aP = Fn24721(m, x, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138535
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	K = d + 1
	aR = Fn24849(m, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if K <= aR {
		d = K
		goto m
	}
	goto e
r:
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(aw+ax<<3)+16))
	if uint32(ay+-5333) < 2 {
		c = i
		goto f
	}
	az = Fn25607(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = az
	goto f
}
func Fn1105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, U, V, W, w, X, Y, Z, e, o, aa, x, f, g int32
	var ab, ac, ad, ae, y, af, z, ag, p, ah, h, ai, aj, ak, al, A int32
	var am, B, q, i, an, ao, ap, aq, ar, as, j, r, at, C, D, E int32
	var au, s, av, F, aw, ax, G, ay, az, aA, c, H, t, aB, k, aC int32
	var aD, aE, aF, I, aG, J, u, aH, l, aI, aJ, aK, aL, K, aM, L int32
	var N, v, aN, n, aO, aP, aQ, aR, O, aS, P, aT, Q, aU, R, aV int32
	var aW, aX, aY int32
	var d float64
	_ = S
	S = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 138469
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if V&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138470
	w = Fn24853(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138471
	Y = Fn24849(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < w {
		goto c
	}
	e = w
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138472
	o = Fn24864(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138474
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		goto b
	}
	x = o
	f = 0
g:
	g = Fn24721(m, x, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138476
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+16))
	if ae&-2 == 5442 {
		z = g
		goto h
	}
	y = Fn25607(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	z = y
h:
	ag = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ag <= f {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 138477
	p = Fn24864(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138479
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		goto b
	}
	h = Fn24721(m, p, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138481
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+16))
	if al&-2 == 5442 {
		B = h
		goto j
	}
	A = Fn25607(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	B = A
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138483
	q = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == 0 {
		goto b
	}
	i = Fn24729(m, q, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138484
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i != 0 {
		goto k
	}
	j = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138485
	r = Fn24882(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138486
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(r)+16))
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto l
	}
	E = base.I32_trunc_sat_f64_s(d)
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138487
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn24914(m, j, E)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138472
	s = Fn24864(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138474
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if s != 0 {
		x = s
		f = f + 1
		goto g
	}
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
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138488
	G = Fn24853(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	az = Fn24849(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < G {
		goto n
	}
	c = G
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138490
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138491
	H = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	t = Fn24864(m, H)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138493
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == 0 {
		goto b
	}
	k = Fn24721(m, t, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138495
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD+aE<<3)+16))
	if aF&-2 == 5442 {
		J = k
		goto p
	}
	I = Fn25607(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	J = I
p:
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 138496
	u = Fn24864(m, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138498
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if u == 0 {
		goto b
	}
	l = Fn24721(m, u, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138500
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<3)+16))
	if aL&-2 == 5442 {
		L = l
		goto q
	}
	K = Fn25607(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	L = K
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138501
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	v = Fn24864(m, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138503
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if v == 0 {
		goto b
	}
	n = Fn24721(m, v, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138505
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = *(*int32)(unsafe.Add(a, uint32(aP+aQ<<3)+16))
	if aR&-2 == 5442 {
		P = n
		goto r
	}
	O = Fn25607(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	P = O
r:
	aT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138506
	Fn24786(m, l0, N, aT, Q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	R = c + 1
	aV = Fn24849(m, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if R <= aV {
		c = R
		goto o
	}
n:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aX
	m.G0 = b + 32
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 138471
	F = e + 1
	aw = Fn24849(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if F <= aw {
		e = F
		goto f
	}
	goto c
k:
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+16))
	if uint32(aq+-5333) < 2 {
		j = i
		goto d
	}
	ar = Fn25607(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = ar
	goto d
l:
	if base.F64_gt(d, float64(0)) != 0 {
		goto s
	}
	C = -2147483648
t:
	if base.F64_ne(d, d) != 0 {
		goto u
	}
	D = C
v:
	E = D
	goto m
s:
	C = 2147483647
	goto t
u:
	D = 0
	goto v
}
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aW, aX, b, aY, c, aZ, d, a0, i, a1, C, ah, D, E, F, G int32
	var H, I, J, K, L, N, ai, aj, g, a2, a3, ak, a4, al, a5, a6 int32
	var am, O, P, r, s, j, Q, an, k, e, l, t, a7, n, a8, a9 int32
	var ao, ap, aq, ar, as, R, o, ba, bb, S, at, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, au, av, ad, bc, aw, u, ae, v, w, bd, be int32
	var bf, bg, ax, ay, bh, az, x, y, bi, aA, bj, aB, z, bk, af, bl int32
	var bm, aC, bn, aD, bo, bp, bq int32
	var br, bs, p, q, ag, aE, aF, f, h, aG, aH, A, B, aI, bt, bu int64
	var aJ, aK, aL, aM, aN, aO, bv, aP, aQ, aR, aS, bw, aT, aU, bx, by int64
	var aV int64
	_, _ = aW, bl
	aW = 0
	aX = m.G0
	b = aX - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 58237
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	c = Fn22907(m, 82492552, l3+1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58238
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22907(m, 82492552, l5+1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58239
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58240
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	i = l5 + -1
	if i < 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a1 <= i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58241
	C = *(*int32)(unsafe.Add(a, uint32((l4+15)&-4+i<<2)))
	if C != 0 {
		goto g
	}
	g = 32
h:
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58242
	Fn2387(m, d, l4, 0, g)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 58243
	Fn2387(m, c, l2, 0, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 58246
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a6 <= i {
		goto a
	}
	am = l1 + -1
	if am < 0 {
		goto k
	}
	O = 15
	P = -4
	r = (d + O) & P
	s = 2
	j = *(*int32)(unsafe.Add(a, uint32(r+i<<(uint(s)%32))))
	Q = (c + O) & P
	an = l5 + -2
	k = l3 - l5
	e = l3
	l = am
	t = Q + (l3<<(uint(s)%32) - l5<<(uint(s)%32))
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58247
	if e < 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a7 <= e {
		goto a
	}
	n = Q + e<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a8 == j {
		u = -1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58248
	br = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58249
	if e == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 < e {
		goto a
	}
	ao = 0
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(n+-4))))
	p = br<<32 | bs
	q = base.I64_extend_i32_u(j)
	if -1 < p {
		goto n
	}
	ag = 1
	aE = int64(uint64(p) >> (uint(ag) % 64))
	ap = 1
	aF = base.I64_extend_i32_u(int32(uint32(j) >> (uint(ap) % 32)))
	f = base.I64_div_u_s(aE, aF)
	h = (aE-f*aF)<<(uint(ag)%64) | p&ag
	if j&ap == 0 {
		aH = h
		goto e
	}
	if uint64(f) <= uint64(h) {
		goto o
	}
	if uint64(f-h) <= uint64(q) {
		goto p
	}
	A = q<<1 - f + h
	B = f + -2
c:
	aI = A<<32 | B&4294967295
	aq = base.I32_wrap_i64(aI)
	if aq == 0 {
		z = ao
		goto d
	}
	ar = e + -2
	as = 1
	R = base.I32_wrap_i64(int64(uint64(aI) >> 32))
	o = aq
q:
	if as&1 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58250
	if uint32(l5) < 2 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba <= an {
		goto a
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(r+an<<(uint(s)%32)))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58251
	if e == 1 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bb <= ar {
		goto a
	}
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(Q+ar<<2))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58252
	aJ = base.I64_extend_i32_s(R)
	aK = aJ&4294967295 + base.I64_extend_i32_u(j)
	S = base.I32_wrap_i64(int64(uint64(aK) >> 32))
	if S != 0 {
		goto s
	}
	ad = 32
t:
	bc = base.B2i32(31 < ad)
	if 31 < ad {
		goto u
	}
	aw = R
v:
	if uint64(bu|aJ<<32) < uint64(bt*base.I64_extend_i32_u(o)) {
		as = bc
		R = aw
		o = o + -1
		goto q
	}
r:
	if o == 0 {
		z = ao
		goto d
	}
	u = o
m:
	aL = 0
	ae = r
	v = 0
	w = t
	aM = aL
	aN = aL
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58253
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bd <= v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58254
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	aO = Fn2326(m, be, u, base.I32_wrap_i64(aM), 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58255
	if k < 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg <= k+v {
		goto a
	}
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	aP = bv - aO&4294967295 + aN
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(aP)
	ax = 4
	aQ = 32
	aR = int64(uint64(aO) >> (uint(aQ) % 64))
	aS = aP >> (uint(aQ) % 64)
	ay = v + 1
	if l5 != ay {
		ae = ae + ax
		v = ay
		w = w + ax
		aM = aR
		aN = aS
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58256
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh <= e {
		goto a
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	aT = bw - aR + aS
	*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(aT)
	if 4294967296 <= uint64(aT) {
		goto x
	}
	z = u
d:
	if l0 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58259
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bk <= l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32((l0+O)&P+l<<2))) = z
y:
	af = -1
	if 0 < l {
		k = k + af
		e = e + af
		l = l + af
		t = t + -4
		goto l
	}
k:
	if g == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58260
	bl = Fn2388(m, d, l5, c, 0, g)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	aD = d
A:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = bo
	m.G0 = b + 32
	return aD
b:
	return 0
a:
	Fn22930(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn22909(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58244
	ak = 0
	Fn1608(m, l2, ak, c, ak, l3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58245
	al = 0
	Fn1608(m, l4, al, d, al, l5)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto j
g:
	ah = 16
	D = int32(uint32(C) >> (uint(ah) % 32))
	if D != 0 {
		goto B
	}
	E = 0
C:
	if D != 0 {
		goto D
	}
	F = C
E:
	G = int32(uint32(F) >> 8)
	if G != 0 {
		goto F
	}
	H = E
G:
	if G != 0 {
		goto H
	}
	I = F
I:
	J = int32(uint32(I) >> 4)
	if J != 0 {
		goto J
	}
	K = H
K:
	if J != 0 {
		goto L
	}
	L = I
M:
	N = int32(uint32(L) >> 2)
	if N != 0 {
		goto N
	}
	ai = K
O:
	if N != 0 {
		goto P
	}
	aj = L
Q:
	g = 31 - (ai | base.B2i32(1 < uint32(aj)))
	goto h
B:
	E = ah
	goto C
D:
	F = D
	goto E
F:
	H = E | 8
	goto G
H:
	I = G
	goto I
J:
	K = H | 4
	goto K
L:
	L = J
	goto M
N:
	ai = K | 2
	goto O
P:
	aj = N
	goto Q
e:
	A = aH
	B = f
	goto c
n:
	aG = base.I64_div_u_s(p, q)
	A = p - aG*q
	B = aG
	goto c
o:
	aH = h - f
	goto e
p:
	A = q - f + h
	B = f + -1
	goto c
s:
	at = 16
	T = int32(uint32(S) >> (uint(at) % 32))
	if T != 0 {
		goto R
	}
	U = 0
S:
	if T != 0 {
		goto T
	}
	V = S
U:
	W = int32(uint32(V) >> 8)
	if W != 0 {
		goto V
	}
	X = U
W:
	if W != 0 {
		goto X
	}
	Y = V
Y:
	Z = int32(uint32(Y) >> 4)
	if Z != 0 {
		goto Z
	}
	aa = X
aa:
	if Z != 0 {
		goto ab
	}
	ab = Y
ac:
	ac = int32(uint32(ab) >> 2)
	if ac != 0 {
		goto ad
	}
	au = aa
ae:
	if ac != 0 {
		goto af
	}
	av = ab
ag:
	ad = 31 - (au | base.B2i32(1 < uint32(av)))
	goto t
R:
	U = at
	goto S
T:
	V = T
	goto U
V:
	X = U | 8
	goto W
X:
	Y = W
	goto Y
Z:
	aa = X | 4
	goto aa
ab:
	ab = Z
	goto ac
ad:
	au = aa | 2
	goto ae
af:
	av = ac
	goto ag
u:
	aw = base.I32_wrap_i64(aK)
	goto v
x:
	az = 0
	x = az
	y = az
	aU = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58257
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bi <= k+y {
		goto a
	}
	aA = t + x
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(aA))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58258
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj <= y {
		goto a
	}
	by = int64(*(*uint32)(unsafe.Add(a, uint32(r+x))))
	aV = aU + bx + by
	*(*uint32)(unsafe.Add(a, uint32(aA))) = uint32(aV)
	aB = y + 1
	if l5 != aB {
		x = x + 4
		y = aB
		aU = int64(uint64(aV) >> 32)
		goto ah
	}
	z = u + -1
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58261
	aC = 0
	Fn1608(m, c, aC, d, aC, l5)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	aD = c
	goto A
}
func Fn2380(m *base.Module, l0 int32) float64 {
	a := m.M
	var aa, ab, b, ac, e, ad, ae, s, af, c, ag, t, n, ah, B, ai int32
	var aj, o, C, i, ak, al, D, u, v, am, E, an, ao, w, x, ap int32
	var aq, F, ar, as, at, au, av, aw, G, ax, ay, az, d, H, I, aA int32
	var y, aB, j, z, aC, aD, aE, aF, J, f, K, aG, aH, aI int32
	var aJ, L, N, p, g, O, P, Q, R, S, aK, q, T, U, V, k int64
	var W, X, h, Y, r, Z int64
	var A, l float64
	_, _, _ = aa, as, aF
	aa = 0
	ab = m.G0
	b = ab - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21928
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	e = Fn2365(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aJ = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = base.F64_div(base.F64_convert_i32_s(ae), float64(0.3010299956639812))
	if base.F64_gt(A, float64(0)) != 0 {
		goto g
	}
	L = int64(-9223372036854775807 - 1)
h:
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) != 0 {
		goto i
	}
	N = L
j:
	p = aJ - N
	if p < -1074 {
		goto e
	}
	if e == 0 {
		goto e
	}
	if 1025 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21929
	s = Fn2336(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21931
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if s == 0 {
		goto b
	}
	c = Fn2357(m, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t < 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21932
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	n = Fn2341(m, base.I64_extend_i32_u(t))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 99 < p {
		o = c
		C = 1074
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21934
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if c == 0 {
		goto b
	}
	B = base.I32_wrap_i64(p)
	ai = Fn2319(m, c, 100-B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = ai
	C = B + 974
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21936
	if o == 0 {
		goto b
	}
	i = Fn2356(m, o, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21937
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21938
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if al <= 1 {
		goto f
	}
	D = (i + 15) & -4
	u = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21940
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if u == 0 {
		goto b
	}
	v = Fn2358(m, u)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21942
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == 0 {
		goto b
	}
	E = Fn2359(m, v, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21943
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ao <= 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21945
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if w == 0 {
		goto b
	}
	x = Fn2319(m, w, 2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21946
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	aq = base.I32_div_s((E+3)*E, int32(2))
	F = Fn2315(m, base.I64_extend_i32_s(aq+1))
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21948
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if x == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 145311628525568
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	au = Fn2337(m, x, F)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = aw
	d = au
	H = C
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21952
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21953
	I = Fn2378(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21954
	y = Fn2311(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = y + -54
	if j < 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21955
	z = Fn2324(m, d, j)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21957
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if z == 0 {
		goto b
	}
	g = Fn2312(m, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = g + 2
	if I < j {
		goto p
	}
	P = g
q:
	if base.I32_wrap_i64(g)&1 != 0 {
		goto r
	}
	Q = g
s:
	R = 3
	if g&R == R {
		goto t
	}
	S = Q
u:
	V = g
	k = S
v:
	aF = base.B2i32(k&18014398509481984 == 0)
	if k&18014398509481984 == 0 {
		goto w
	}
	J = y + -53
x:
	f = J + H
	if 2046 < f {
		goto y
	}
	if f <= 0 {
		goto z
	}
	if k&18014398509481984 == 0 {
		goto A
	}
	W = 2
B:
	K = f
	Z = k >> (uint(W) % 64)
C:
	l = base.F64_reinterpret_i64(base.I64_extend_i32_u(K)<<52 | base.I64_extend_i32_s(e)&int64(-9223372036854775807-1) | Z&4503599627370495)
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aI
	m.G0 = b + 48
	return l
a:
	return float64(0)
D:
	l = base.F64_copysign(float64(0), base.F64_convert_i32_s(e))
	goto c
f:
	Fn22930(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
e:
	l = base.F64_copysign(float64(0), base.F64_convert_i32_s(e))
	goto c
g:
	L = 9223372036854775807
	goto h
i:
	N = base.I64_trunc_sat_f64_s(A)
	goto j
k:
	l = base.F64_mul(base.F64_convert_i32_s(e), math.Float64frombits(uint64(0x7ff0000000000000)))
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21949
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	G = Fn2341(m, base.I64_extend_i32_s(0-t))
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21951
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	if c == 0 {
		goto b
	}
	ay = Fn2317(m, c, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ay
	H = 1076
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21958
	aK = Fn2312(m, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	q = aK << (uint(base.I64_extend_i32_u(54-y)) % 64)
	T = 3
	if q&T == T {
		goto E
	}
	U = q
F:
	V = q
	k = U
	goto v
p:
	P = O
	goto q
r:
	Q = P
	goto s
t:
	S = O
	goto u
E:
	U = q + 2
	goto F
y:
	l = base.F64_mul(base.F64_convert_i32_s(e), math.Float64frombits(uint64(0x7ff0000000000000)))
	goto c
w:
	J = j
	goto x
z:
	if f < -53 {
		goto D
	}
	X = V >> 1
	h = X >> (uint(base.I64_extend_i32_u(0-f)) % 64)
	Y = 3
	if h&Y == Y {
		goto G
	}
	if h&1 == 0 {
		r = h
		goto d
	}
	if int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(f+63))%64))&X == 0 {
		r = h
		goto d
	}
	if j <= I {
		r = h
		goto d
	}
G:
	r = h + 1
d:
	K = 0
	Z = r >> 1
	goto C
A:
	W = 1
	goto B
}
func Fn2428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var C, D, b, E, F, G, d, H, I, e, J, K, L, N, O, c int32
	var P, Q, R, S, T, U, t, u, V, W, h, X, Y, Z, aa, ab int32
	var i, ac, ad, ae, af, ag, j, ah, ai, aj, ak, v, f, al, am, g int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, k, l, ay, w, n int32
	var az, aA, x, aB, aC, aD, o, aE, aF, aG, aH, aI, aJ, p, q, aK int32
	var r, y, aL, aM, z, aN, aO, aP, s, aQ, aR, A, aS, aT, B, aU int32
	var aV, aW, aX, aY, aZ int32
	_, _, _, _, _, _, _ = K, N, R, T, ao, aq, aQ
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	if l7 == C {
		h = l6
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34301
	F = Fn1708(m, l7)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		h = l6
		goto d
	}
	if l6 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34302
	d = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34303
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34304
	e = Fn1572(m, d, l6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34306
	K = Fn1586(m, e, 63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34307
	N = Fn1572(m, e, l7)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = d
	u = 34308
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	V = Fn1573(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 0 {
		goto i
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = base.I32_div_s(l0-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
i:
	i = 0
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	ae = base.I32_div_s(l0-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if l2 == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34314
	af = Fn1709(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = *(*int32)(unsafe.Add(a, _consts[13]))
	ak = base.I32_div_s(l0-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34315
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	f = Fn22911(m, 82569200)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1584(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34317
	g = Fn1572(m, f, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34318
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34319
	ao = Fn1586(m, g, 58)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34320
	aq = Fn1626(m, g, v)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34321
	as = Fn1573(m, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	ax = base.I32_div_s(l0-aw, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(av+ax))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = as
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34322
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn1729(m, k, 64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if l < 0 {
		goto e
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34324
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == w {
		goto b
	}
	az = Fn1706(m, n, 0, l)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	x = 0
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	aC = *(*int32)(unsafe.Add(a, _consts[13]))
	aD = base.I32_div_s(l0-aC, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aB+aD))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34326
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == x {
		goto b
	}
	aE = Fn1703(m, o, l+1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	aI = *(*int32)(unsafe.Add(a, _consts[13]))
	aJ = base.I32_div_s(l0-aI, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aH+aJ))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34327
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn1732(m, p, 63)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if q < 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34329
	if r == y {
		goto b
	}
	aL = Fn1703(m, r, q+1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	z = 0
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = *(*int32)(unsafe.Add(a, _consts[13]))
	aP = base.I32_div_s(l0-aO, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aN+aP))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34331
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == z {
		goto b
	}
	aQ = Fn1706(m, s, 0, q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
f:
	A = 0
	aS = *(*int32)(unsafe.Add(a, _consts[12]))
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	B = 2048
	aU = base.I32_div_s(l0-aT, B)
	*(*uint8)(unsafe.Add(a, uint32(aS+aU))) = uint8(A)
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	aW = *(*int32)(unsafe.Add(a, _consts[13]))
	aX = base.I32_div_s(l0-aW, B)
	*(*uint8)(unsafe.Add(a, uint32(aV+aX))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l4
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aY
	m.G0 = b + 32
	return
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
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34309
	c = Fn22911(m, 82569200)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34310
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34311
	R = Fn1586(m, c, 63)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34312
	T = Fn1572(m, c, l7)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = c
	u = 34313
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto j
}
func Fn2605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var x, X, b, Y, h, y, d, c, e, z, Z, aa, i, ab, ac, A int32
	var B, ad, ae, q, C, r, D, af, ag, j, ah, ai, E, s, aj, ak int32
	var F, al, am, t, an, ao, ap, G, H, aq, ar, k, as, at, au, I int32
	var J, av, aw, ax, u, ay, K, az, aA, L, f, g, N, O, aB, P int32
	var Q, R, S, aC, T, l, n, o, p, v, w, aD, U, V, W, aE int32
	x = 0
	X = m.G0
	b = X - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l3 <= l2 {
		l = l2
		n = l5
		o = x
		goto c
	}
	if l6 <= l5 {
		l = l2
		n = l5
		o = x
		goto c
	}
	h = l1 + 12
	y = (l4 + 13) & -2
	d = l2
	c = l5
g:
	e = d + 2
	if e <= l3 {
		goto h
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95541
	if l7 == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95542
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 65627100282881
	i = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == Z {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = base.B2i32(ab-ac < 2)
i:
	Q = P
	R = 89435420
	S = d
j:
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if Q != 0 {
		goto k
	}
	T = 0
l:
	U = T
	V = S
	W = c
m:
	*(*int32)(unsafe.Add(a, uint32(l7)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(l7)+16)) = V
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aE
	m.G0 = b + 48
	return U
b:
	Fn22909(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95562
	if l7 != 0 {
		U = p
		V = v
		W = w
		goto m
	}
	goto b
c:
	p = o
	v = l
	w = n
	goto e
n:
	Fn22930(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95543
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95544
	if d < 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A <= d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95545
	B = d + 1
	if uint32(A) <= uint32(B) {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h+d))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95546
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	q = ad | ae<<8
	C = q & 65535
	if base.B2i32(C&64512 == 55296) == 0 {
		goto o
	}
	r = d + 4
	if r < l3 {
		goto p
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95547
	if l7 == D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95548
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 65627100282881
	j = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == af {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = base.B2i32(ah-ai < 4)
	goto i
a:
	goto n
f:
	*(*uint16)(unsafe.Add(a, uint32(y+L<<1))) = uint16(N)
	O = 0
	if l3 <= f {
		p = O
		v = f
		w = g
		goto e
	}
	if g < l6 {
		d = f
		c = g
		goto g
	}
	p = O
	v = f
	w = g
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95558
	if base.B2i32(C&64512 == 56320) == 0 {
		goto q
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95559
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 8094
	u = Fn22911(m, 82604520)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	K = 2
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(K)
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = az
	l = d
	n = c
	o = u
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95549
	if e < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E <= e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95550
	s = d + 3
	if s < 0 {
		goto a
	}
	if uint32(E) <= uint32(s) {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h+e))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95551
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h+s))))
	F = aj | ak<<8
	if F&65535&64512 == 56320 {
		goto r
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95552
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 8094
	t = Fn22911(m, 82604520)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 4
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = ap
	l = d
	n = c
	o = t
	goto c
r:
	G = c + 2
	if G <= l6 {
		goto s
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95553
	if l7 == H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95554
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 65635690217473
	k = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == aq {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Q = base.B2i32(as-at < 2)
	R = 89435416
	S = r
	goto j
d:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95555
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95556
	if c < 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if au <= c {
		goto a
	}
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(y+c<<(uint(I)%32)))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95557
	J = c + I
	av = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if J < av {
		L = J
		f = r
		g = G
		N = F
		goto f
	}
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95560
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95561
	if c < 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aA <= c {
		goto a
	}
	L = c
	f = e
	g = c + 1
	N = q
	goto f
k:
	T = aC
	goto l
}
func Fn2610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var v, T, b, U, i, w, d, c, V, x, l, f, y, W, X, n int32
	var Y, Z, aa, q, ab, ac, r, ad, ae, af, z, A, ag, ah, o, ai int32
	var aj, B, C, ak, s, D, t, al, am, u, an, ao, ap, E, F, aq int32
	var ar, p, as, at, G, H, j, k, I, J, K, g, h, e, au, av int32
	var L, N, O, aw, P, Q, R, S, ax int32
	v = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l6 <= l5 {
		g = l2
		h = l5
		e = v
		goto c
	}
	if l3 <= l2 {
		g = l2
		h = l5
		e = v
		goto c
	}
	i = l4 + 12
	w = (l1 + 13) & -2
	d = l2
	c = l5
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100031
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100032
	if d < 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V <= d {
		goto a
	}
	x = 1
	l = d + x
	f = int32(*(*uint16)(unsafe.Add(a, uint32(w+d<<(uint(x)%32)))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100033
	if base.B2i32(f&64512 == 55296) == 0 {
		goto h
	}
	if l != l3 {
		goto i
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100034
	if l7 == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100035
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 172902498435073
	n = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if n == W {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	N = 89435420
	O = base.B2i32(Y-Z < 2)
j:
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 0 {
		goto k
	}
	P = 0
l:
	Q = d
	R = c
	S = P
m:
	*(*int32)(unsafe.Add(a, uint32(l7)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(l7)+16)) = Q
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ax
	m.G0 = b + 48
	return S
e:
	N = 89435416
	O = L
	goto j
a:
	Fn22930(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100053
	if l7 != 0 {
		Q = g
		R = h
		S = e
		goto m
	}
	goto b
n:
	g = j
	h = k
	e = K
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(i+J))) = uint8(I)
	K = 0
	if l6 <= k {
		g = j
		h = k
		e = K
		goto c
	}
	if j < l3 {
		d = j
		c = k
		goto g
	}
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100046
	if base.B2i32(f&64512 == 56320) == 0 {
		goto o
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100047
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 8094
	u = Fn22911(m, 82604520)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = ap
	g = d
	h = c
	e = u
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100036
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa <= l {
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(w+l<<1))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100037
	if q&64512 == 56320 {
		goto p
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100038
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 8094
	r = Fn22911(m, 82604520)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	g = d
	h = c
	e = r
	goto c
p:
	z = c + 4
	if z <= l6 {
		goto q
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100039
	if l7 == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100040
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 172911088369665
	o = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	if o == ag {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	L = base.B2i32(ai-aj < 4)
	goto e
d:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100041
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100042
	if c < 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B <= c {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100043
	C = c + 1
	if uint32(B) <= uint32(C) {
		goto a
	}
	ak = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i+C))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100044
	s = c + 2
	if s < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if D <= s {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100045
	t = c + 3
	if t < 0 {
		goto a
	}
	if uint32(D) <= uint32(t) {
		goto a
	}
	j = d + 2
	k = z
	I = int32(uint32(q) >> 8)
	J = t
	goto f
o:
	E = c + 2
	if E <= l6 {
		goto r
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100048
	if l7 == F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100049
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 172911088369665
	p = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if p == aq {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)+16))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	L = base.B2i32(as-at < 2)
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100050
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100051
	if c < 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if G <= c {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100052
	H = c + 1
	if uint32(G) <= uint32(H) {
		goto a
	}
	j = l
	k = E
	I = int32(uint32(f) >> 8)
	J = H
	goto f
k:
	P = aw
	goto l
}
func Fn2611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var v, T, b, U, i, w, d, c, V, x, l, f, y, W, X, n int32
	var Y, Z, aa, q, ab, ac, r, ad, ae, af, z, A, ag, ah, o, ai int32
	var aj, B, ak, C, s, D, al, t, am, an, u, ao, ap, aq, E, F int32
	var ar, as, p, at, au, G, av, H, j, k, I, J, K, g, h, e int32
	var aw, ax, L, N, O, ay, P, Q, R, S, az int32
	v = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l6 <= l5 {
		g = l2
		h = l5
		e = v
		goto c
	}
	if l3 <= l2 {
		g = l2
		h = l5
		e = v
		goto c
	}
	i = l4 + 12
	w = (l1 + 13) & -2
	d = l2
	c = l5
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100054
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100055
	if d < 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V <= d {
		goto a
	}
	x = 1
	l = d + x
	f = int32(*(*uint16)(unsafe.Add(a, uint32(w+d<<(uint(x)%32)))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100056
	if base.B2i32(f&64512 == 55296) == 0 {
		goto h
	}
	if l != l3 {
		goto i
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100057
	if l7 == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100058
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 172902498435073
	n = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if n == W {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	N = 89435420
	O = base.B2i32(Y-Z < 2)
j:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 0 {
		goto k
	}
	P = 0
l:
	Q = d
	R = c
	S = P
m:
	*(*int32)(unsafe.Add(a, uint32(l7)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(l7)+16)) = Q
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = az
	m.G0 = b + 48
	return S
e:
	N = 89435416
	O = L
	goto j
a:
	Fn22930(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100076
	if l7 != 0 {
		Q = g
		R = h
		S = e
		goto m
	}
	goto b
n:
	g = j
	h = k
	e = K
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(i+J))) = uint8(I)
	K = 0
	if l6 <= k {
		g = j
		h = k
		e = K
		goto c
	}
	if j < l3 {
		d = j
		c = k
		goto g
	}
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100069
	if base.B2i32(f&64512 == 56320) == 0 {
		goto o
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100070
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 8094
	u = Fn22911(m, 82604520)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1
	ap = 2
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	g = d
	h = c
	e = u
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100059
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa <= l {
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(w+l<<1))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100060
	if q&64512 == 56320 {
		goto p
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100061
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 8094
	r = Fn22911(m, 82604520)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	g = d
	h = c
	e = r
	goto c
p:
	z = c + 4
	if z <= l6 {
		goto q
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100062
	if l7 == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100063
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 172911088369665
	o = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	if o == ag {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	L = base.B2i32(ai-aj < 4)
	goto e
d:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100064
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100065
	if c < 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B <= c {
		goto a
	}
	ak = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100066
	C = c + 1
	if uint32(B) <= uint32(C) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(i+C))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100067
	s = c + 2
	if s < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if D <= s {
		goto a
	}
	al = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100068
	t = c + 3
	if t < 0 {
		goto a
	}
	if uint32(D) <= uint32(t) {
		goto a
	}
	j = d + 2
	k = z
	I = q
	J = t
	goto f
o:
	E = c + 2
	if E <= l6 {
		goto r
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 100071
	if l7 == F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100072
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 172911088369665
	p = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if p == ar {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)+16))
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	L = base.B2i32(at-au < 2)
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100073
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100074
	if c < 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if G <= c {
		goto a
	}
	av = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 100075
	H = c + 1
	if uint32(G) <= uint32(H) {
		goto a
	}
	j = l
	k = E
	I = f
	J = H
	goto f
k:
	P = ay
	goto l
}
func Fn4237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, N, b, t, u, v, w, l, x, y, z, A, O, P, Q, R int32
	var B, C, f, i, c, e, d, D, g, S, T, U, j, n, E, V int32
	var W, o, X, p, Y, Z, aa, ab, F, ac, G, ad, ae, af, k, q int32
	var ag, ah, H, ai, aj, ak, I, J, r, K, L, al, s, am, an, ao int32
	var ap, aq, ar int32
	var as int64
	h = 0
	N = m.G0
	b = N - 224
	m.G0 = b
	t = b + 196
	u = b + 204
	v = b + 200
	w = -1
	l = h
	x = h
	y = h
	z = h
	A = h
f:
	if w == 1 {
		f = l
		i = x
		c = y
		e = z
		d = A
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 101844
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = v
	Fn1612(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 16
	B = b + 16
	C = b + 12
	if C == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	f = b + 188
	i = 0
	c = t
	e = u
	d = v
g:
	if i != 0 {
		goto i
	}
	if l1 < h {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if D <= l1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = 101845
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, _consts[0])) = ar
	m.G0 = b + 224
	return j
a:
	ak = int32(m.ExcTag)
	as = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ak == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return 0
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 101849
	if k < 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if k < ag {
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22930(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
i:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if i != 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	ac = 0
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ac
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = 101854
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn1614(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 101855
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22925(m, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 101851
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	p = Fn22911(m, 82572448)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = 101852
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn1866(m, p, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 101853
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22925(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 101846
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l1 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22930(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
q:
	j = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+l1<<2)))
	n = D + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	E = n - l1
	if !(0 < E) {
		*(*int32)(unsafe.Add(a, uint32(d))) = g
		*(*int32)(unsafe.Add(a, uint32(e))) = j
		k = n
		q = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 101847
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn1608(m, g, l1+1, g, l1, E)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 101848
	if o != 0 {
		k = W
		q = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn22909(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn95(m, F, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
o:
	H = 0
	*(*int32)(unsafe.Add(a, uint32((q+15)&-4+k<<2))) = H
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = 101850
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn1614(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto k
l:
	I = int32(as)
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	K = b + 12
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if L == 0 {
		goto e
	}
	if K == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == K {
		goto r
	}
	s = 0
s:
	if s != 0 {
		am = *(*int32)(unsafe.Add(a, uint32(b)+220))
		an = *(*int32)(unsafe.Add(a, uint32(b)+216))
		ao = *(*int32)(unsafe.Add(a, uint32(b)+212))
		ap = *(*int32)(unsafe.Add(a, uint32(b)+208))
		w = s
		l = ap
		x = J
		y = ao
		z = an
		A = am
		goto f
	}
	Fn95(m, r, J)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	s = L
	goto s
}
func Fn4748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, b, E, F, G, H, x, I, J, c, i, p, K, L, y int32
	var q, N, O, P, Q, R, S, T, e, d, r, U, V, z, s, W int32
	var X, t, Y, Z, aa, ab, ac, j, k, ad, u, ae, A, v, af, w int32
	var ag, l, ah, n, ai, aj, o, h, ak, al, am, an, ao, ap, f, aq int32
	var ar, as, at, au, av, g, aw, B, ax, ay, az, aA, aB, aC, aD int32
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if F != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4544
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l1 == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if G == 0 {
		goto i
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(H)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if I == 0 {
		goto k
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(J)
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if p == K {
		goto l
	}
	if p != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4549
	if c == 0 {
		goto b
	}
	Fn3676(m, c, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4551
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == 0 {
		goto b
	}
	Fn3673(m, q, y)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(O)
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if S != 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if T != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == U {
		goto n
	}
	if r != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4565
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	Fn3676(m, d, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if W != 0 {
		t = z
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = X
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4568
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if s == 0 {
		goto b
	}
	Fn3673(m, s, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
c:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aC
	m.G0 = b + 32
	return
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
h:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4545
	if l1 == x {
		goto b
	}
	goto j
l:
	if p == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4557
	if c == 0 {
		goto b
	}
	Fn3673(m, c, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4554
	if c == 0 {
		goto b
	}
	Fn3674(m, c, i)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto d
	}
a:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4560
	if c == 0 {
		goto b
	}
	Fn3675(m, c, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto r
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ad != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4579
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if u == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if base.B2i32(ae == 0) == 0 {
		goto g
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if j&255 == A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4580
	v = Fn22911(m, 82709968)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = l0
	o = 4581
	h = v
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Fn4466(m, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = base.I32_div_s(l0-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(al)
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if r == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4574
	if d == 0 {
		goto b
	}
	Fn3673(m, d, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4571
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == 0 {
		goto b
	}
	Fn3674(m, d, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4577
	if d == 0 {
		goto b
	}
	Fn3675(m, d, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if j&255 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4588
	f = Fn22911(m, 82710736)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4589
	Fn4466(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	av = base.I32_div_s(l0-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	goto c
g:
	if j&255 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4584
	l = Fn22911(m, 82710480)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = l0
	o = 4585
	h = l
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4582
	w = Fn22911(m, 82710224)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = l0
	o = 4583
	h = w
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4586
	n = Fn22911(m, 82712904)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = l0
	o = 4587
	h = n
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4590
	g = Fn22911(m, 82710992)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = k
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4591
	Fn4466(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = base.I32_div_s(l0-aA, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	goto c
}
func Fn4750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, b, E, F, G, H, x, I, J, c, i, p, K, L, y int32
	var q, N, O, P, Q, R, S, T, e, d, r, U, V, z, s, W int32
	var X, t, Y, Z, aa, ab, ac, j, k, ad, u, ae, A, v, af, w int32
	var ag, l, ah, n, ai, aj, o, h, ak, al, am, an, ao, ap, f, aq int32
	var ar, as, at, au, av, g, aw, B, ax, ay, az, aA, aB, aC, aD int32
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if F != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4592
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l1 == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if G == 0 {
		goto i
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(H)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if I == 0 {
		goto k
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(J)
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if p == K {
		goto l
	}
	if p == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4597
	if c == 0 {
		goto b
	}
	Fn3676(m, c, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4599
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == 0 {
		goto b
	}
	Fn3673(m, q, y)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(O)
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if S != 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if T != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == U {
		goto n
	}
	if r == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4613
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	Fn3676(m, d, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if W != 0 {
		t = z
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = X
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4616
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if s == 0 {
		goto b
	}
	Fn3673(m, s, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
c:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aC
	m.G0 = b + 32
	return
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
h:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4593
	if l1 == x {
		goto b
	}
	goto j
l:
	if p == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4605
	if c == 0 {
		goto b
	}
	Fn3675(m, c, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4602
	if c == 0 {
		goto b
	}
	Fn3674(m, c, i)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto d
	}
a:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4608
	if c == 0 {
		goto b
	}
	Fn3673(m, c, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto r
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ad != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4627
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if u == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if base.B2i32(ae == 0) == 0 {
		goto g
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if j&255 == A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4628
	v = Fn22911(m, 82711248)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = l0
	o = 4629
	h = v
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Fn4466(m, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = base.I32_div_s(l0-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(al)
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if r == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4622
	if d == 0 {
		goto b
	}
	Fn3675(m, d, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4619
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == 0 {
		goto b
	}
	Fn3674(m, d, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4625
	if d == 0 {
		goto b
	}
	Fn3673(m, d, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if j&255 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4636
	f = Fn22911(m, 82712272)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4637
	Fn4466(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	av = base.I32_div_s(l0-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	goto c
g:
	if j&255 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4632
	l = Fn22911(m, 82711760)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = l0
	o = 4633
	h = l
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4630
	w = Fn22911(m, 82711504)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = l0
	o = 4631
	h = w
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4634
	n = Fn22911(m, 82712016)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = l0
	o = 4635
	h = n
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4638
	g = Fn22911(m, 82712528)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = k
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4639
	Fn4466(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = base.I32_div_s(l0-aA, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	goto c
}
func Fn4937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, ak, b, al, o, d, F, am, p, an, ao, ap, q, aq, r, G int32
	var H, I, J, K, L, ar, N, O, s, as, P, at, Q, t, au, u int32
	var v, R, S, T, av, U, w, aw, ax, V, x, ay, y, z, W, X int32
	var Y, az, Z, f, e, aA, aB, aC, aa, aD, A, aE, aF, aG, ab, aH int32
	var aI, aJ, g, aK, B, aL, aM, aN, aO, aP, aQ, aR, ac, i, ad, aS int32
	var aT, aU, aV, aW, aX, aY, h, aZ, ae, a0, a1, a2, a3, af, j, a4 int32
	var a5, a6, a7, a8, C, a9, ag, k, D, E, ba, bb, l, bc, bd, ah int32
	var n, be, bf, bg, bh, bi, c, bj, bk, bl int32
	var ai int64
	aj = 0
	ak = m.G0
	b = ak - 64
	m.G0 = b
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 166378443112452
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	if l3 == aj {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38739
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	o = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	d = -1
	F = Fn22907(m, 82492552, 3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if o <= l1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38740
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	if l2 == 0 {
		goto c
	}
	p = l1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38741
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<3)+104))
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	r = q + -44032
	if 11171 < uint32(r) {
		goto f
	}
	G = 65535
	H = r & G
	I = 588
	J = base.I32_div_u_s(H, I)
	K = J | 4352
	L = 28
	ar = base.I32_div_u_s((r-J*I)&G, L)
	N = ar + 4449
	O = base.I32_rem_u_s(H, L)
	if O == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38742
	s = Fn22907(m, 82492552, 3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O + 4519
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	P = 16
	at = m.G0
	Q = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = at - P
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + P
	if Q < 1 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = (s + 15) & -4
	v = au
	R = Q
i:
	S = 4
	T = v + S
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = T
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	U = R + -1
	if U != 0 {
		u = u + S
		v = T
		R = U
		goto i
	}
h:
	f = s
j:
	if f != 0 {
		goto k
	}
f:
	e = (F + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if 18 < uint32(q+-4352) {
		c = d
		goto a
	}
	if o <= p {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38744
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB<<3)+104))
	aa = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l2, p)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if 20 < uint32(aa+-4449) {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	A = l1 + 2
	if o <= A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38745
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	aG = *(*int32)(unsafe.Add(a, uint32(aE+aF<<3)+104))
	ab = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, l2, A)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if 27 < uint32(ab+-4519) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aI != 3 {
		c = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38746
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38747
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aK <= 0 {
		goto d
	}
	B = (g + 13) & -2
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if aJ != aL {
		c = d
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38748
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aN <= 1 {
		goto d
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	if aM != aO {
		c = d
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38749
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aQ <= 2 {
		goto d
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if aP != aR {
		c = d
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38751
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if i == ac {
		goto c
	}
	ad = 3
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(aS+aT<<(uint(ad)%32))+116))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l1+ad, l2, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	c = aV
a:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = bj
	m.G0 = b + 64
	return c
d:
	Fn22930(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if C != a9 {
		c = d
		goto a
	}
	if C < 1 {
		goto l
	}
	ag = 0
	k = ag
	D = (f + 15) & -4
	E = ag
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38759
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ba <= k {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38760
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38761
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bc <= k {
		goto d
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32((l+13)&-2+E))))
	if bb != bd {
		c = d
		goto a
	}
	ah = k + 1
	if C != ah {
		k = ah
		D = D + 4
		E = E + 2
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38758
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	if n == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	bg = *(*int32)(unsafe.Add(a, uint32(be+bf<<3)+116))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, p, l2, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	c = bh
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38743
	w = Fn22907(m, 82492552, 2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	ax = m.G0
	V = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = ax - 16
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	if V < 1 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = (w + 15) & -4
	z = ay
	W = V
o:
	X = 4
	Y = z + X
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Y
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	Z = W + -1
	if Z != 0 {
		y = y + X
		z = Y
		W = Z
		goto o
	}
n:
	f = w
	goto j
e:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aX != 2 {
		c = d
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38752
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38753
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aZ <= 0 {
		goto d
	}
	ae = (h + 13) & -2
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if aY != a0 {
		c = d
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38754
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a2 <= 1 {
		goto d
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+2)))
	if a1 != a3 {
		c = d
		goto a
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 38756
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if j == af {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4+a5<<3)+116))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, A, l2, l3)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	c = a7
	goto a
}
func Fn6286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, W, b, X, z, Y, Z, A, B, C, D, aa, E, i, ab, F int32
	var f, ac, G, H, ad, ae, g, j, I, af, J, h, ag, ah, k, ai int32
	var aj, l, ak, al, am, an, ao, n, o, p, q, r, s, t, u, v int32
	var K, d, ap, L, aq, ar, as, at, N, au, O, av, aw, w, P, Q int32
	var R, e, ax, S, c, ay, az, aA, aB, T, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, U, x, aM, aN, V, aO, aP int32
	y = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	base.MemoryFill(m, b+24, y, int32(56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157772
	Y = Fn12477(m, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		g = y
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 157773
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	D = Fn12279(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157774
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157775
	i = Fn6741(m, l1, C, B, A, D, E, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157776
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == F {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ac < 1 {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157777
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	ad = Fn6742(m, l1, i, H, f, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = ad
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157779
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	I = Fn6198(m, j, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157780
	J = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157781
	h = Fn6745(m, l1, I, J)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ah != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157783
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto b
	}
	ai = Fn6071(m, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157784
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+40))
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = base.I32_div_s(l0-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ak
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	K = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == K {
		w = K
		goto e
	}
	ap = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(L+aq<<3)+16))
	if uint32(ar+-5029) < 4294967294 {
		w = ap
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157787
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(L+as<<3)+16))
	if 4294967293 < uint32(at+-5029) {
		O = d
		goto f
	}
	N = Fn25607(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	O = N
f:
	av = Fn6054(m, O)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = base.B2i32(av == l0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157788
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	e = Fn6747(m, l1, v, u, t, s, r, q, h, p, o, n, g, w, R, Q, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	base.MemoryFill(m, b+28, int32(0), int32(52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157789
	c = Fn22911(m, 82801688)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157790
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157791
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(az+aA<<3)+124))
	T = m.T0[aB].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157792
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	aG = base.I32_div_s(c-aF, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aE+aG))) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	aJ = *(*int32)(unsafe.Add(a, _consts[13]))
	aK = base.I32_div_s(c-aJ, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aI+aK))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if aL != 0 {
		goto g
	}
	V = c
h:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	m.G0 = b + 80
	return V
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
g:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 157793
	x = Fn22911(m, 82799344)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157794
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	Fn6800(m, x, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	V = x
	goto h
}
func Fn6459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, F, b, G, H, I, J, K, L, d, j, N, k, v, l, O int32
	var P, Q, R, S, T, U, c, V, W, w, e, X, x, y, n, Y int32
	var o, Z, aa, f, ab, ac, ad, ae, g, af, p, ag, ah, ai, aj, ak int32
	var q, z, al, am, an, r, A, ao, ap, aq, s, B, t, ar, h, as int32
	var at, au, av, aw, ax, ay, C, az, D, aA, aB, aC, aD, aE, aF, aG int32
	var aH, E, aI, aJ int32
	var u int64
	_, _ = ap, av
	i = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 318630738788359
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if l1 == i {
		d = i
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if J&-2 == 1454 {
		d = l1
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74188
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	j = Fn18072(m, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74189
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74190
	k = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74192
	v = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if j == 0 {
		goto b
	}
	l = Fn18079(m, j, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	P = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if P != 0 {
		goto f
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[16]))
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = base.I32_div_s(d-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = R
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74194
	c = Fn22911(m, 82787400)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74195
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	W = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416435734052865
	e = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e == W {
		goto b
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	y = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74198
	n = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Fn6048(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74199
	o = Fn22911(m, 82646704)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	Fn3419(m, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = 0
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = base.I32_div_s(c-ac, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ae
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	g = Fn4163(m, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74202
	if g == p {
		q = p
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+16))
	if 4294967293 < uint32(ai+-5065) {
		q = g
		goto d
	}
	aj = Fn25607(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = aj
d:
	z = 0
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	an = base.I32_div_s(c-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74203
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	A = Fn6185(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74205
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if r == 0 {
		goto b
	}
	ap = Fn3413(m, r, A)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74206
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416435734052865
	t = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	if t == s {
		goto b
	}
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74208
	h = *(*int32)(unsafe.Add(a, uint32(t)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == ar {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(as+at<<3)+128))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74209
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 106054
	C = Fn9665(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 106055
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	D = Fn6049(m, C)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74210
	Fn6050(m, d, D)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74211
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn6044(m, d, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 74212
	aE = Fn8460(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = aE
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aI
	m.G0 = b + 64
	return E
a:
	return 0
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
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 74213
	aG = Fn8461(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	E = aG
	goto g
}
func Fn7031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, K, b, L, d, N, v, O, w, h, i, P, Q, R, x, y int32
	var z, S, T, U, A, V, W, X, j, Y, Z, B, aa, ab, ac, C int32
	var ad, c, e, ae, D, af, ag, k, ah, ai, l, n, aj, f, ak, al int32
	var am, o, an, ao, p, ap, q, g, aq, ar, as, at, E, au, F, G int32
	var av, H, aw, ax, I, ay, J, az, aA, aB, r, aC, aD, aE, aF, aG int32
	var aH, s, aI, aJ, aK, aL, aM, aN, aO, t, aP, aQ, aR, aS int32
	var aT float64
	_ = aw
	u = 0
	K = m.G0
	b = K - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201878
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	if l3 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201879
	d = Fn3618(m, l3, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201882
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	w = O << 3
	h = *(*int32)(unsafe.Add(a, uint32(v+w)+16))
	if uint32(h+-7665) < 168 {
		goto c
	}
	if uint32(h+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(h+-5855) {
		x = d
		y = v
		z = w
		goto h
	}
c:
	i = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	x = i
	y = R
	z = Q << 3
h:
	S = *(*int32)(unsafe.Add(a, uint32(y+z)+204))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(A)
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	X = base.I32_div_s(l0-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4626322717216342016
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201884
	j = Fn22911(m, 82646704)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201885
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn3419(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = 0
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = base.I32_div_s(l0-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201886
	if l1 == B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if C != ad {
		goto i
	}
	if C < 1 {
		goto j
	}
	c = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201887
	e = Fn3618(m, l1, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201888
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	D = 0
	if e == D {
		l = D
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+16))
	if uint32(k+-7665) < 168 {
		goto e
	}
	if uint32(k+-7835) < 4294965232 {
		goto e
	}
	if 1785 < uint32(k+-5855) {
		l = e
		goto d
	}
e:
	ah = Fn25607(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = ah
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201889
	n = Fn22911(m, 82796664)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201890
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	f = Fn3618(m, l3, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201892
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f != 0 {
		goto l
	}
	p = 0
f:
	Fn6690(m, n, l, p)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201894
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	if l2 == 0 {
		goto b
	}
	g = Fn3618(m, l2, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201896
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+16))
	if at&-2 == 750 {
		F = g
		goto m
	}
	E = Fn25607(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	F = E
m:
	aT = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201897
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	G = Fn6857(m, n, aT, float64(0))
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201899
	if q == H {
		goto b
	}
	aw = Fn3413(m, q, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	I = c + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if I < ay {
		c = I
		goto k
	}
j:
	J = 0
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = base.I32_div_s(l0-aA, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201900
	r = Fn22911(m, 82646704)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201901
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	Fn3617(m, r, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	aH = base.I32_div_s(l0-aG, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aF+aH))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201902
	s = Fn22911(m, 82646704)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201903
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Fn3617(m, s, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	aN = base.I32_div_s(l0-aM, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aL+aN))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	m.G0 = b + 48
	return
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
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201904
	t = Fn22911(m, 82573472)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201905
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Fn1610(m, t)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201906
	Fn22925(m, t)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+16))
	if uint32(o+-7665) < 168 {
		goto g
	}
	if uint32(o+-7835) < 4294965232 {
		goto g
	}
	if 1785 < uint32(o+-5855) {
		p = f
		goto f
	}
g:
	an = Fn25607(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = an
	goto f
}
func Fn8656(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, J, b, K, c, L, N, O, P, Q, s, R, S, T, e, U int32
	var t, u, j, k, v, V, f, W, X, Y, l, Z, aa, ab, w, x int32
	var ac, ad, ae, y, af, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq, ar, as, at, au, z, av, g, aw, ax, ay, n, az, aA, aB, A int32
	var B, aC, aD, aE, h, aF, C, D, o, p, E, aG, i, aH, aI, aJ int32
	var q, aK, aL, aM, F, G, aN, aO, aP, H, aQ, aR int32
	var r int64
	_, _, _, _, _, _, _, _, _ = I, S, aa, ad, aq, aA, aD, aL, aO
	I = 0
	J = m.G0
	b = J - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 77786152697862
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	c = Fn22911(m, 82646704)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18113
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18114
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+68))
	s = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18115
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18116
	S = Fn3413(m, c, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18117
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = Fn2271(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18118
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if t < 1 {
		goto d
	}
	u = t
	j = (e + 15) & -4
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18119
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k == 0 {
		goto b
	}
	v = Fn2156(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	f = Fn22911(m, 82569200)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18123
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	Fn1584(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18124
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	l = Fn1572(m, f, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18126
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if l == 0 {
		goto b
	}
	aa = Fn1572(m, l, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18127
	x = Fn1573(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18128
	ad = Fn3413(m, c, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = u + -1
	if y != 0 {
		u = y
		j = j + 4
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18129
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+af<<3)+132))
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18130
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+132))
	d = m.T0[an].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18131
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	ap = *(*int32)(unsafe.Add(a, _consts[18]))
	aq = Fn3413(m, c, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18132
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18133
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(as+at<<3)+68))
	z = m.T0[au].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18134
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	g = Fn22911(m, 82569200)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18135
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	Fn1584(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18136
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	n = Fn1572(m, g, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18138
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n == 0 {
		goto b
	}
	aA = Fn1572(m, n, z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18139
	B = Fn1573(m, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18140
	aD = Fn3413(m, c, B)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18141
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	h = Fn2271(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18142
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if C < 1 {
		goto c
	}
	D = C
	o = (h + 15) & -4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18143
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18145
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	if p == 0 {
		goto b
	}
	E = Fn2156(m, p)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18146
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	i = Fn22911(m, 82569200)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	Fn1584(m, i)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18148
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	q = Fn1572(m, i, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18150
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if q == 0 {
		goto b
	}
	aL = Fn1572(m, q, E)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18151
	G = Fn1573(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18152
	aO = Fn3413(m, c, G)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	H = D + -1
	if H != 0 {
		D = H
		o = o + 4
		goto f
	}
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aQ
	m.G0 = b + 48
	return c
a:
	return 0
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
}
func Fn8716(m *base.Module) {
	a := m.M
	var y, z, b, A, B, C, h, D, E, F, G, i, H, r, I, J int32
	var K, s, L, N, O, c, P, Q, R, S, T, U, V, e, j, W int32
	var X, Y, t, Z, aa, ab, k, ac, ad, ae, f, af, l, ag, ah, ai int32
	var d, aj, ak, al, am, an, ao, ap, n, o, aq, ar, as, u, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, p, aD, aE, aF, v, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, q, aR, aS, aT, aU, w, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, x, a4, a5, a6, a7 int32
	var g int64
	_, _ = y, a6
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 359067855880200
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = Fn25510(m, 82575928)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = Fn22907(m, B, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32((h+15)&-4))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83603
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	F = Fn3469(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = F
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 83604
	i = Fn22911(m, 82881288)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83605
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	if r&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = r | 1
	Fn8716(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83606
	J = Fn25522(m, 82881288)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = Fn1569(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83607
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	N = Fn25510(m, 83183456)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = Fn22907(m, N, 5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83608
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Q = Fn15630(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83609
	j = Fn22911(m, 83202184)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83610
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	X = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn15622(m, j, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = base.I32_div_s(c-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83611
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	k = Fn22911(m, 83202992)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83612
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	ad = Fn25510(m, 83183456)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = Fn22907(m, ad, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83613
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	l = Fn22911(m, 83201928)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83614
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	ah = Fn25510(m, 83183456)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = Fn22907(m, ah, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83615
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	ak = Fn15626(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = base.I32_div_s(d-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(am)
	n = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83616
	o = Fn22911(m, 83202184)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83617
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn15622(m, o, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	u = 0
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	av = base.I32_div_s(d-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83618
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	aw = Fn15626(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = base.I32_div_s(d-aA, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83619
	Fn15239(m, l, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	p = 0
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	aE = *(*int32)(unsafe.Add(a, _consts[13]))
	aF = base.I32_div_s(f-aE, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aD+aF))) = uint8(p)
	v = (f + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83620
	aG = Fn15629(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = *(*int32)(unsafe.Add(a, _consts[13]))
	aL = base.I32_div_s(f-aK, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aJ+aL))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83621
	Fn15648(m, k, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	aQ = base.I32_div_s(c-aP, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aO+aQ))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83622
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	q = Fn22911(m, 83202184)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83623
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	aS = *(*int32)(unsafe.Add(a, _consts[24]))
	aT = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn15624(m, q, 1, aS, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	w = 0
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	aW = *(*int32)(unsafe.Add(a, _consts[13]))
	aX = base.I32_div_s(c-aW, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aV+aX))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83624
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	aY = Fn15631(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[12]))
	a2 = *(*int32)(unsafe.Add(a, _consts[13]))
	a3 = base.I32_div_s(c-a2, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a1+a3))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83625
	x = Fn15228(m, s, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83626
	Fn9042(m, i, x)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		a6 = 0
		*(*int32)(unsafe.Add(a, _consts[26])) = i
		a7 = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = a7
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn8788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, N, b, O, P, Q, R, S, T, c, U, w, V, x, W, e int32
	var X, Y, f, Z, i, y, aa, j, z, ab, k, A, ac, l, ad, B int32
	var ae, C, D, af, E, g, ag, ah, d, ai, F, aj, ak, al, am, an int32
	var ao, n, ap, o, aq, p, ar, G, as, H, at, I, au, J, av, aw int32
	var ax, ay, K, az, q, aA, r, s, t, aB, aC, L, aD, aE, aF, aG int32
	var aH, aI, u, aJ int32
	var v int64
	h = 0
	N = m.G0
	b = N - 48
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 281814279127047
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l1 == h {
		c = h
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if uint32(R+-1441) < 2 {
		c = l1
		goto c
	}
	S = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = S
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65616
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65617
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	w = Fn15667(m, l3, U, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65619
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if c == 0 {
		goto b
	}
	x = Fn5511(m, c, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	e = Fn5521(m, c, 0, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	f = Fn15667(m, l3, Y, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65624
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	y = Fn17735(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65626
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto b
	}
	z = Fn17706(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65628
	k = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == 0 {
		goto b
	}
	A = Fn17705(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65629
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	l = Fn10055(m, f, y, z, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65630
	B = Fn5530(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65631
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65632
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	D = Fn12457(m, B, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65633
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	g = Fn5532(m, c, l2, e, D, E, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65634
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65635
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ah != 0 {
		u = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn5507(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65637
	F = Fn18063(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65638
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if d == 0 {
		goto b
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	an = base.I32_div_s(d-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = F
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65639
	ao = *(*int32)(unsafe.Add(a, _consts[30]))
	n = Fn15667(m, l3, ao, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65640
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = Fn22911(m, 83433288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65642
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if p == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[31]))
	G = Fn17676(m, p, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65643
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	Fn20993(m, o, G, H)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65644
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	I = Fn20994(m, o, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65645
	if d == J {
		goto b
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	ax = *(*int32)(unsafe.Add(a, _consts[13]))
	ay = base.I32_div_s(d-ax, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aw+ay))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
f:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65646
	az = *(*int32)(unsafe.Add(a, _consts[33]))
	q = Fn15667(m, l3, az, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65647
	r = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65649
	s = *(*int32)(unsafe.Add(a, uint32(r)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto b
	}
	t = Fn12281(m, s, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65651
	aC = 0
	L = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if d == aC {
		goto b
	}
	Fn5819(m, d, L, t)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65653
	aE = Fn8460(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = aE
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aJ
	m.G0 = b + 48
	return u
a:
	return 0
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65652
	aH = Fn8461(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	u = aH
	goto d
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
}
func Fn9251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, b, z, c, A, B, C, g, D, d, E, F, G, H, I int32
	var h, J, i, j, k, l, K, L, N, n, O, o, P, e, Q, R int32
	var p, S, q, T, U, V, W, X, Y, Z, aa, ab, r, s, t, u int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, f, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, v, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var w int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x, L, Y, aa, ad, af, ai, an, ap, as, ax, az, aF, aJ, aP, aV
	_ = a1
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 261859861069828
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	c = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60970
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60971
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60972
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	C = *(*int32)(unsafe.Add(a, _consts[35]))
	g = Fn15667(m, l1, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60973
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = Fn5742(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60974
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	G = Fn1714(m, F, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60975
	I = *(*int32)(unsafe.Add(a, _consts[37]))
	h = Fn1714(m, I, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if h != 0 {
		goto e
	}
	i = 89351540
f:
	if h != 0 {
		goto g
	}
	j = 60977
h:
	k = i
	l = j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	L = Fn1723(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60979
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	o = Fn15667(m, l1, O, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	e = Fn5742(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60981
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	R = *(*int32)(unsafe.Add(a, _consts[39]))
	p = Fn15667(m, l1, R, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60982
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = Fn5512(m, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60983
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	U = *(*int32)(unsafe.Add(a, _consts[40]))
	V = Fn1714(m, U, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto j
	}
	r = 89351560
	s = 60991
	t = 60990
	u = 60989
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = Fn1723(m, c, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	af = Fn1723(m, c, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, _consts[41]))
	ai = Fn1723(m, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60992
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	ak = Fn1708(m, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60993
	am = *(*int32)(unsafe.Add(a, _consts[42]))
	an = Fn1723(m, c, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60994
	ap = Fn1723(m, c, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60995
	ar = *(*int32)(unsafe.Add(a, _consts[43]))
	as = Fn1723(m, c, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60996
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	au = *(*int32)(unsafe.Add(a, _consts[44]))
	f = Fn15668(m, l1, au, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60997
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	aw = *(*int32)(unsafe.Add(a, _consts[45]))
	ax = Fn1723(m, c, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60998
	az = Fn1723(m, c, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60999
	aB = *(*int32)(unsafe.Add(a, _consts[33]))
	aC = Fn15667(m, l1, aB, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 61000
	aE = *(*int32)(unsafe.Add(a, _consts[46]))
	aF = Fn1723(m, c, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 61001
	aH = *(*int32)(unsafe.Add(a, _consts[33]))
	v = Fn15667(m, l1, aH, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 61002
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	aJ = Fn1723(m, c, v)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 61003
	aL = *(*int32)(unsafe.Add(a, _consts[30]))
	aM = Fn15667(m, l1, aL, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 61004
	aO = *(*int32)(unsafe.Add(a, _consts[47]))
	aP = Fn1723(m, c, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 61005
	aR = *(*int32)(unsafe.Add(a, _consts[48]))
	aS = Fn15667(m, l1, aR, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 61006
	aU = *(*int32)(unsafe.Add(a, _consts[49]))
	aV = Fn1723(m, c, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 61007
	aX = *(*int32)(unsafe.Add(a, _consts[50]))
	aY = Fn15667(m, l1, aX, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 61008
	a0 = *(*int32)(unsafe.Add(a, _consts[51]))
	a1 = Fn1723(m, c, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 61009
	a3 = Fn1573(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = a5
		m.G0 = b + 32
		return a3
	}
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	k = 89351544
	l = 60978
	goto i
e:
	i = 89351536
	goto f
g:
	j = 60976
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60984
	X = *(*int32)(unsafe.Add(a, _consts[52]))
	Y = Fn1723(m, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60985
	aa = Fn1723(m, c, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = 89351556
	s = 60988
	t = 60987
	u = 60986
	goto k
}
func Fn9425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, X, b, Y, Z, aa, t, e, ab, E, ac, ad, g, j, k, ae int32
	var af, ag, f, F, ah, c, ai, aj, ak, al, am, u, an, G, ao, H int32
	var d, ap, aq, ar, I, as, l, at, n, au, av, aw, ax, ay, az, aA int32
	var J, aB, aC, aD, aE, aF, aG, aH, K, L, v, N, aI, aJ, aK, w int32
	var aL, x, aM, aN, aO, aP, o, O, h, aQ, aR, y, aS, z, aT, aU int32
	var aV, A, aW, aX, aY, aZ, a0, B, a1, a2, a3, a4, C, a5, a6, a7 int32
	var i, p, P, Q, D, q, R, r, s, S, T, U, V int64
	W = 0
	X = m.G0
	b = X - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if l1 == W {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110157
	Z = Fn1709(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110159
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == 0 {
		goto g
	}
	e = Fn3477(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110160
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110161
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(ac < ad) == 0 {
		y = E
		goto d
	}
	g = b + 16
	j = 0
	i = 9223372036854775807
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110162
	k = Fn3478(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110163
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	f = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+16))
	if base.B2i32(uint32(f+-1) < 7076)&base.B2i32(uint32(f+-841) < 4294966458)&(base.B2i32(uint32(f+-964) < 4294967179)&base.B2i32(uint32(f+-3637) < 4294964629))&base.B2i32(uint32(f+-3983) < 4294966952)&(base.B2i32(uint32(f+-6483) < 4294964798)&base.B2i32(uint32(f+-7075) < 4294966706)) != 0 {
		c = k
		goto k
	}
	F = Fn25607(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
	c = F
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110164
	ai = Fn1709(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110168
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+100))
	u = m.T0[am].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110169
	G = Fn1709(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	H = u - G
	if H < 0 {
		h = j
		s = i
		goto b
	}
	p = 0
	d = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110170
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+100))
	I = m.T0[ar].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110171
	l = Fn1709(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	if d < 0 {
		goto c
	}
	if I < d {
		goto c
	}
	if I < l+d {
		goto c
	}
	if l < 1 {
		goto i
	}
	n = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110175
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<3)+104))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, d+n)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110176
	az = Fn1702(m, l1, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if ax != az {
		goto c
	}
	J = n + 1
	if l == J {
		goto i
	}
	n = J
	goto o
n:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110172
	C = Fn22911(m, 82573472)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110173
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	Fn1610(m, C)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110174
	Fn22925(m, C)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110165
	B = Fn22911(m, 82573472)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110166
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	a2 = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1605(m, B, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110167
	Fn22925(m, B)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn22909(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110185
	A = Fn22911(m, 82573472)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110186
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	aX = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn1605(m, A, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110187
	Fn22925(m, A)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110182
	z = Fn22911(m, 82573472)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110183
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn1610(m, z)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110184
	Fn22925(m, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aS
	m.G0 = b + 32
	return y
p:
	y = h
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110161
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aQ < aR {
		j = h
		i = s
		goto j
	}
	goto p
q:
	L = d + G
	if u <= L {
		r = p
		goto r
	}
	v = L
	Q = p
	N = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110177
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(aI+aJ<<3)+104))
	w = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if N != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110178
	x = 0
	D = 1000000
	aM = Fn1934(m, w)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		o = x
		q = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110179
	aO = Fn1924(m, w)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		o = x
		q = D
		goto e
	}
	if w == 95 {
		o = x
		q = D
		goto e
	}
t:
	o = 1
	q = 1000
e:
	R = Q + q
	O = v + 1
	if O < u {
		v = O
		Q = R
		N = o
		goto s
	}
	r = R
r:
	if i <= r {
		h = j
		s = i
		goto b
	}
	if r == 0 {
		y = c
		goto d
	}
	h = c
	s = r
	goto b
i:
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110181
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(aB+aC<<3)+104))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn1934(m, aE)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto u
	}
	P = 1
v:
	K = d + 1
	if K <= H {
		p = P + p
		d = K
		goto m
	}
	h = j
	s = i
	goto b
u:
	P = 1000000000
	goto v
}
func Fn9949(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, J, b, K, L, N, O, r, P, s, Q, R, S, T, t, U int32
	var d, V, u, W, n, c, X, o, Y, v, Z, p, w, f, aa, q int32
	var ab, g, ac, x, ad, ae, af, ag, h, ah, ai, aj, ak, al, y, am int32
	var an, ao, ap, i, aq, ar, as, at, au, z, A, B, j, av, C, D int32
	var k, aw, l, ax, ay, az, aA, E, aB, F, aC, aD, aE, aF, aG, aH int32
	var G int64
	var aI, aJ, H, e, aK, aL, aM float64
	I = 0
	J = m.G0
	b = J - 48
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 755111085211652
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if l1 == I {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175814
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+184))
	r = m.T0[O].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175815
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = Fn9950(m, l0, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175816
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+184))
	t = m.T0[T].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175817
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	d = Fn9951(m, l0, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175818
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	u = Fn13052(m, l1, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175820
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto b
	}
	c = Fn12079(m, n, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175822
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 582728277819392
	Y = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	if d == Y {
		goto b
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	aI = *(*float64)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175823
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == Z {
		goto b
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175825
	H = *(*float64)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	e = base.F64_mul(base.F64_sqrt(base.F64_mul(aJ, aI)), float64(0.42))
	f = Fn13622(m, e, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175826
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	q = Fn13826(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175828
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == 0 {
		goto b
	}
	g = Fn13685(m, q, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175829
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175830
	if f == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175831
	aK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175832
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	x = Fn12063(m, base.F64_mul(base.F64_sub(aK, e), float64(0.5)))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175833
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175834
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+192))
	h = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175836
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+120))
	m.T0[ak].(func(*base.Module, int32, int32))(m, h, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175837
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	y = Fn12062(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175838
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<3)+192))
	i = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175840
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+120))
	m.T0[at].(func(*base.Module, int32, int32))(m, i, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175841
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	j = Fn13751(m, B, A, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175843
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	if D == 0 {
		goto b
	}
	k = Fn9944(m, b, C)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175844
	l = Fn22911(m, 83039216)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if k == 0 {
		goto b
	}
	aL = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175846
	aM = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_add(e, aM)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175847
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)+192))
	E = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 175849
	if j == F {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)+148))
	m.T0[aE].(func(*base.Module, int32, int32))(m, j, E)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aG
	m.G0 = b + 48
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
}
func Fn10127(m *base.Module) int32 {
	a := m.M
	var r, s, b, t, j, u, v, w, k, x, y, z, c, A, B, C int32
	var D, E, F, G, d, e, H, I, J, l, K, L, N, O, P, Q int32
	var R, S, T, f, U, V, n, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var g, af, ag, ah, ai, o, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, h, aS, aT, aU, p, aV, aW int32
	var aX, i, aY, aZ, a0, a1, q, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 70205
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	j = *(*int32)(unsafe.Add(a, _consts[54]))
	if j&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = j | 1
	Fn10128(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70206
	v = Fn25522(m, 82946328)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = Fn1569(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70207
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	y = Fn25510(m, 83183456)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn22907(m, y, 14)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70208
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	B = Fn15630(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70209
	e = Fn22911(m, 83202184)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70210
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn15622(m, e, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70211
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	O = Fn15629(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	T = base.I32_div_s(c-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70212
	f = Fn10129(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70213
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = 0
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70214
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Z = Fn15629(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	ae = base.I32_div_s(c-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70215
	g = Fn22911(m, 83202184)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ag = *(*int32)(unsafe.Add(a, _consts[56]))
	ah = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn15624(m, g, 1, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 0
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	al = base.I32_div_s(c-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70217
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	am = *(*int32)(unsafe.Add(a, _consts[28]))
	an = Fn18184(m, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	as = base.I32_div_s(c-ar, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aq+as))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70218
	at = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if at&1 != 0 {
		goto d
	}
	Fn20997(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[59]))
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	az = base.I32_div_s(c-ay, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ax+az))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70219
	aA = Fn15626(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	aE = *(*int32)(unsafe.Add(a, _consts[13]))
	aF = base.I32_div_s(c-aE, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aD+aF))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70220
	aG = Fn12284(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = *(*int32)(unsafe.Add(a, _consts[13]))
	aL = base.I32_div_s(c-aK, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aJ+aL))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70221
	aM = Fn15626(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	aQ = *(*int32)(unsafe.Add(a, _consts[13]))
	aR = base.I32_div_s(c-aQ, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aP+aR))) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70222
	h = Fn22911(m, 83202184)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70223
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	aT = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn15622(m, h, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	p = 0
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	aW = *(*int32)(unsafe.Add(a, _consts[13]))
	aX = base.I32_div_s(c-aW, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aV+aX))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70224
	i = Fn22911(m, 83202184)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	aZ = *(*int32)(unsafe.Add(a, _consts[61]))
	a0 = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn15624(m, i, 1, aZ, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	q = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[12]))
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	a4 = base.I32_div_s(c-a3, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a2+a4))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70226
	a5 = Fn15631(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[12]))
	a9 = *(*int32)(unsafe.Add(a, _consts[13]))
	ba = base.I32_div_s(c-a9, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(a8+ba))) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70227
	bb = Fn15228(m, k, c)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = bd
		m.G0 = b + 32
		return bb
	}
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, P, b, Q, R, S, T, U, V, W, X, Y, l, Z, aa, g int32
	var ab, ac, ad, w, x, ae, y, z, h, af, ag, n, ah, o, ai, A int32
	var aj, ak, B, al, i, am, an, ao, p, ap, q, aq, C, ar, as, D int32
	var E, at, F, G, j, au, av, r, aw, s, ax, H, I, ay, J, az int32
	var K, aA, k, aB, aC, aD, t, aE, u, aF, L, N, aG, c, aH, aI int32
	var aJ, aK, v, aL, d, e, f, aM, aN, aO, aP, aQ, aR int32
	_, _, _ = X, aJ, aM
	O = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69502
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l1 == O {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69503
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	R = *(*int32)(unsafe.Add(a, _consts[63]))
	S = Fn1952(m, l1, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69504
	U = Fn1709(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 2 < U {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69506
	W = *(*int32)(unsafe.Add(a, _consts[64]))
	X = Fn2169(m, l1, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69527
	N = Fn5512(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69528
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	c = Fn22911(m, 82569200)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69529
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69530
	aJ = Fn1586(m, c, 39)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69531
	v = Fn1572(m, c, N)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69533
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if v == 0 {
		goto b
	}
	d = c
	e = v
	f = 69534
c:
	aM = Fn1586(m, e, 39)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aO = Fn1573(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aQ
	m.G0 = b + 32
	return aO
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69545
	I = Fn1703(m, l1, 2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69546
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	J = Fn5754(m, I)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = Fn5512(m, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69548
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	k = Fn22911(m, 82569200)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69549
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1584(m, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69550
	aD = *(*int32)(unsafe.Add(a, _consts[65]))
	t = Fn1572(m, k, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69552
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if t == 0 {
		goto b
	}
	u = Fn1572(m, t, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69554
	if u == L {
		goto b
	}
	d = k
	e = u
	f = 69555
	goto c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69505
	l = Fn1702(m, l1, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69506
	aa = *(*int32)(unsafe.Add(a, _consts[64]))
	g = Fn2169(m, l1, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l == 40 {
		goto g
	}
	if l == 91 {
		goto h
	}
	if l != 58 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69508
	ac = Fn1709(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	w = -1
j:
	x = Fn1706(m, l1, 1, ac+w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69509
	if g != 0 {
		goto k
	}
	y = 43844
l:
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	h = Fn22911(m, 82569200)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1584(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69511
	n = Fn1572(m, h, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69513
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	o = Fn1572(m, n, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69515
	if o == A {
		goto b
	}
	d = h
	e = o
	f = 69516
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69536
	ar = Fn1709(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g != 0 {
		goto m
	}
	D = -1
n:
	E = Fn1706(m, l1, 1, ar+D)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69537
	if g != 0 {
		goto o
	}
	F = 43856
p:
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	j = Fn22911(m, 82569200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69538
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn1584(m, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69539
	r = Fn1572(m, j, G)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69541
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto b
	}
	s = Fn1572(m, r, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69543
	if s == H {
		goto b
	}
	d = j
	e = s
	f = 69544
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69518
	aj = Fn1709(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = Fn1706(m, l1, 1, aj+-1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69519
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	i = Fn22911(m, 82569200)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1584(m, i)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69521
	ao = *(*int32)(unsafe.Add(a, _consts[67]))
	p = Fn1572(m, i, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69523
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	q = Fn1572(m, p, B)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69525
	if q == C {
		goto b
	}
	d = i
	e = q
	f = 69526
	goto c
i:
	w = -2
	goto j
k:
	y = 43840
	goto l
m:
	D = -2
	goto n
o:
	F = 43852
	goto p
}
func Fn11219(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var L, N, b, O, P, Q, R, t, S, T, U, V, W, u, o, f int32
	var v, w, c, x, y, g, X, z, Y, Z, d, aa, j, ab, ac, ad int32
	var ae, k, af, ag, ah, ai, l, aj, ak, al, am, A, an, B, ao, C int32
	var ap, p, aq, ar, as, at, au, D, av, h, n, E, aw, ax, ay, az int32
	var aA, aB, i, aC, F, G, aD, e, H, aE, aF, I, q, aG, J, aH int32
	var aI int32
	var r int64
	var aJ, s, aK, aL, aM, K float64
	_ = aF
	L = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 664435735658502
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l1 == L {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154702
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+184))
	t = m.T0[R].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154703
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+112))
	aJ = m.T0[V].(func(*base.Module, int32, int32) float64)(m, l0, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154704
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 664186627555329
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if f == u {
		goto b
	}
	s = base.F64_sub(l2, aJ)
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154705
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 664190922522625
	c = w
	x = o
	y = f
	g = v
e:
	X = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154706
	if g == X {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154707
	Y = Fn2923(m, g, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 < Y {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154708
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	d = Fn11777(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154710
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+100))
	aK = m.T0[ad].(func(*base.Module, int32, int32) float64)(m, j, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154712
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+100))
	aL = m.T0[ah].(func(*base.Module, int32, int32) float64)(m, k, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154714
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+104))
	aM = m.T0[al].(func(*base.Module, int32, int32) float64)(m, l, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	A = Fn11207(m, l0, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154717
	B = Fn11783(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154718
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = Fn11208(m, l0, B)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if C != 0 {
		goto g
	}
	p = A
h:
	if p != 0 {
		h = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154719
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+136))
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154720
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	D = Fn11212(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	h = D
i:
	K = base.F64_add(aL, aM)
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154722
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if n == E {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = *(*int32)(unsafe.Add(a, uint32(aw+ax<<3)+80))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, n, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn11220(m, c, l1, s)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154724
	i = Fn22911(m, 82996096)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = K
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = l0
	e = i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154726
	H = Fn2906(m, g, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154705
	aF = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 664190922522625
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	if q != 0 {
		c = e
		x = I
		y = q
		g = H
		goto e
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
f:
	if c == 0 {
		goto l
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154727
	Fn11220(m, c, l1, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aI
	m.G0 = b + 64
	return
a:
	return
d:
	F = 0
	if c == F {
		e = F
		goto c
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 154725
	Fn11220(m, c, l1, s)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = G
	goto c
g:
	p = C
	goto h
k:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = K
	e = c
	goto c
}
func Fn11762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, T, b, U, n, g, V, W, X, B, C, Y, o, Z, p, h int32
	var aa, q, ab, ac, ad, ae, af, d, ag, D, r, i, ah, E, ai, aj int32
	var ak, al, am, s, F, c, an, t, ao, ap, aq, ar, e, as, u, at int32
	var au, G, av, aw, ax, H, v, ay, I, az, aA, aB, aC, aD, J, aE int32
	var aF, aG, w, aH, K, j, aI, x, aJ, aK, aL, aM, aN, k, aO, L int32
	var y, l, aP, N, aQ, aR, aS, aT, aU, z, O, A, aV, P, Q, aW int32
	var aX, f, aY, aZ int32
	var R int64
	S = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 698898553241605
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == S {
		goto b
	}
	g = Fn4067(m, n, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162726
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if base.B2i32(uint32(B+-5067) < 1708)&base.B2i32(uint32(B+-6773) < 4294965592) != 0 {
		f = g
		goto c
	}
	C = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if C != 0 {
		f = C
		goto c
	}
h:
	o = *(*int32)(unsafe.Add(a, _consts[68]))
	if l2 == o {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[69]))
	if l2 != Z {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162728
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	if p == 0 {
		goto b
	}
	h = Fn4067(m, p, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162729
	if h == q {
		d = q
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+16))
	if 4294967293 < uint32(ad+-5069) {
		d = h
		goto d
	}
	ae = Fn25607(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162731
	ag = 0
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if r == ag {
		goto b
	}
	i = Fn4067(m, r, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162732
	if i == E {
		s = 0
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+16))
	if uint32(ak+-6773) < 2 {
		s = i
		goto e
	}
	al = Fn25607(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = al
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162733
	if d == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	c = Fn11682(m, l1, F, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162735
	if c == 0 {
		goto b
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = *(*int32)(unsafe.Add(a, _consts[13]))
	ar = base.I32_div_s(c-aq, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ap+ar))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162736
	e = Fn22911(m, 83026448)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162737
	if u == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	ax = base.I32_div_s(e-aw, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(av+ax))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162739
	v = Fn11722(m, e, t, H)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	I = 0
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = base.I32_div_s(c-aA, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162740
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	aC = Fn11763(m, v)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = aC
c:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aY
	m.G0 = b + 48
	return f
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
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162744
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aH = 0
	K = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	if w == aH {
		goto b
	}
	j = Fn4067(m, w, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162745
	if j == x {
		k = x
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<3)+16))
	if 4294967293 < uint32(aL+-5069) {
		k = j
		goto f
	}
	aM = Fn25607(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	k = aM
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162747
	aO = 0
	L = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	if y == aO {
		goto b
	}
	l = Fn4067(m, y, L)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162748
	if l == N {
		z = 0
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR<<3)+16))
	if uint32(aS+-6773) < 2 {
		z = l
		goto g
	}
	aT = Fn25607(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	z = aT
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162749
	if k == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162750
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	A = Fn11682(m, l1, O, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162751
	if A == P {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162752
	Q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	aW = Fn11763(m, Q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = aW
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162741
	J = Fn2844(m, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162742
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	aF = Fn11382(m, J)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = aF
	goto c
}
func Fn11895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, N, b, n, o, p, x, k, l, s, y, z, A, B, O, P int32
	var e, Q, R, S, T, U, q, V, W, C, X, Y, Z, aa, D, E int32
	var d, h, i, c, r, g, f, ab, ac, ad, t, ae, af, ag, ah, ai int32
	var F, aj, G, u, ak, al, am, an, ao, H, I, J, v, K, L, ap int32
	var w, aq, ar, as, at, au, av, aw int32
	var ax int64
	j = 0
	N = m.G0
	b = N - 224
	m.G0 = b
	n = b + 188
	o = b + 196
	p = b + 192
	x = -1
	k = j
	l = j
	s = j
	y = j
	z = j
	A = j
	B = j
d:
	if x == 1 {
		d = k
		h = l
		i = s
		c = y
		r = z
		g = A
		f = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 13173
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = s
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	e = Fn22911(m, 82579784)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 13174
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = base.I32_div_s(e-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 13175
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	q = Fn22911(m, 82590736)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 13176
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	Fn1571(m, q, 16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = 0
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = base.I32_div_s(e-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	aa = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	D = b + 8
	E = b + 4
	if E == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	d = b + 180
	h = e + 12
	i = e
	c = n
	r = C
	g = o
	f = p
e:
	if r != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 13177
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn11982(m, l0, i, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = 13182
	if t != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn22909(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ao = int32(m.ExcTag)
	ax = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ao == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(ai)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if r != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	aj = 0
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = aj
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = 13178
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	u = Fn22911(m, 82576768)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 13179
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn1828(m, u, G)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 13180
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn22925(m, u)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	af = Fn1573(m, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 224
	return af
k:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn95(m, F, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
i:
	H = int32(ax)
	m.G0 = b
	I = 4
	J = *(*int32)(unsafe.Add(a, uint32(H+I)))
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	K = b + I
	L = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if L == 0 {
		goto c
	}
	if K == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if ap == K {
		goto l
	}
	w = 0
m:
	if w != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(b)+220))
		ar = *(*int32)(unsafe.Add(a, uint32(b)+216))
		as = *(*int32)(unsafe.Add(a, uint32(b)+212))
		at = *(*int32)(unsafe.Add(a, uint32(b)+208))
		au = *(*int32)(unsafe.Add(a, uint32(b)+204))
		av = *(*int32)(unsafe.Add(a, uint32(b)+200))
		x = w
		k = av
		l = au
		s = at
		y = as
		z = J
		A = ar
		B = aq
		goto d
	}
	Fn95(m, v, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = L
	goto m
}
func Fn13136(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, H, b, I, J, K, L, N, O, g, P, Q, R, S, T, e int32
	var U, r, l, s, V, t, u, n, W, h, X, Y, Z, aa, ab, v int32
	var w, o, x, ac, ad, y, ae, f, af, ag, i, ah, ai, aj, c, ak int32
	var al, am, an, ao, ap, z, aq, ar, as, j, at, au, av, aw, A, ax int32
	var d, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var B int64
	var C, D, E, aM, p, aN, q, aO, aP, aQ, aR, aS, F, aT, G float64
	_, _, _ = ay, aA, aC
	k = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 472025495764996
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	if l1 == k {
		g = k
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if uint32(L+-4601) < 2 {
		g = l1
		goto d
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109903
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l6 == 0 {
		e = k
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, uint32(l6)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if 4294967293 < uint32(R+-5919) {
		e = l6
		goto e
	}
	S = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109904
	if l5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109905
	U = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 672119432151041
	l = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	if l == U {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109906
	Fn13137(m, s, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109907
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 672123727118337
	n = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	if n == t {
		goto b
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109909
	h = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h == W {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+188))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109910
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 672123727118337
	o = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	if o == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109911
	x = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	ac = Fn13132(m, x, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109912
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	if e == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109913
	Fn19241(m, e, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109914
	f = Fn22911(m, 83086968)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109915
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn13138(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109917
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109919
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+224))
	c = m.T0[aj].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109920
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109921
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+108))
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto g
	}
	C = float64(0)
	z = 0
	D = C
	E = C
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109922
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+104))
	j = m.T0[as].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109924
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<3)+16))
	if uint32(aw+-6265) < 2 {
		d = j
		goto i
	}
	A = Fn25607(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	d = A
i:
	aM = *(*float64)(unsafe.Add(a, uint32(d)+16))
	p = base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l3, aM)))
	aN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	q = base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l2, aN)))
	if z&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109925
	ay = Fn13139(m, f, q, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109927
	aO = *(*float64)(unsafe.Add(a, uint32(d)+24))
	aP = *(*float64)(unsafe.Add(a, uint32(d)+32))
	aQ = *(*float64)(unsafe.Add(a, uint32(d)+40))
	aR = *(*float64)(unsafe.Add(a, uint32(d)+48))
	aS = *(*float64)(unsafe.Add(a, uint32(d)+56))
	F = base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l2, aS)))
	aT = *(*float64)(unsafe.Add(a, uint32(d)+64))
	G = base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l3, aT)))
	aC = Fn13141(m, f, base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l2, aO))), base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l3, aP))), base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l2, aQ))), base.F64_promote_f32(base.F32_demote_f64(base.F64_add(l3, aR))), F, G)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109921
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(aE+aF<<3)+108))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		z = 1
		D = F
		E = G
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109928
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn19245(m, e, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aK
	m.G0 = b + 64
	return
a:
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
j:
	if base.F64_ne(D, q) != 0 {
		goto k
	}
	if base.F64_eq(E, p) != 0 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109926
	aA = Fn13140(m, f, q, p)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, E, b, F, G, g, H, c, I, J, K, L, N, O, p, P int32
	var Q, R, q, S, d, h, r, T, i, s, U, V, t, W, e, X int32
	var Y, Z, j, aa, k, ab, u, ac, ad, v, ae, af, ag, w, ah, x int32
	var ai, aj, ak, al, y, am, an, ao, ap, aq, ar, as, z, A, at, f int32
	var au, av, aw, l, ax, n, ay, B, az, aA, C, aB, aC, aD, D, aE int32
	var aF, aG int32
	_, _ = ac, az
	o = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 488492400377860
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if l2 == o {
		goto b
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 672128022085633
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 12
	if g == G {
		goto b
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if c == H {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if K&-2 == 2180 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if base.B2i32(O&-2 == 2176) == p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113738
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if R&-2 == 2176 {
		d = c
		goto g
	}
	q = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	d = q
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	r = Fn12323(m, h, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113742
	if i == 0 {
		goto b
	}
	s = Fn12323(m, i, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113743
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113744
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	t = Fn13224(m, l0, r, s, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113745
	e = Fn22911(m, 82569200)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	Fn1584(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113747
	Z = *(*int32)(unsafe.Add(a, _consts[72]))
	j = Fn1572(m, e, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113749
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto b
	}
	k = Fn1572(m, j, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113751
	if k == u {
		goto b
	}
	ac = Fn1586(m, k, 41)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113752
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	v = Fn1573(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113753
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	w = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 459802018840577
	Fn13206(m, l0, v, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aF
	m.G0 = b + 64
	return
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113754
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113759
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+16))
	if aq&-2 == 2180 {
		z = c
		goto h
	}
	ar = Fn25607(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = ar
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113760
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113761
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	A = Fn13225(m, l0, z, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113762
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	f = Fn22911(m, 82569200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113763
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	Fn1584(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113764
	aw = *(*int32)(unsafe.Add(a, _consts[72]))
	l = Fn1572(m, f, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113766
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto b
	}
	n = Fn1572(m, l, A)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113768
	if n == B {
		goto b
	}
	az = Fn1586(m, n, 41)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113769
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	C = Fn1573(m, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113770
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	D = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 459802018840577
	Fn13206(m, l0, C, D)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113755
	x = Fn12324(m, c, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+148))
	y = m.T0[al].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113757
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113758
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	Fn13206(m, l0, x, y)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		goto c
	}
a:
	return
}
func Fn14423(m *base.Module, l0 int32) {
	a := m.M
	var s, K, b, L, k, N, c, O, P, Q, l, R, S, T, U, t int32
	var V, d, W, X, Y, Z, aa, u, n, i, ab, v, ac, ad, w, ae int32
	var af, ag, ah, o, j, ai, x, aj, ak, al, e, am, an, ao, p, ap int32
	var aq, ar, as, at, y, z, au, A, f, B, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, C, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ int32
	var D int64
	var g, q, E, F, G, h, r, H, I, J, aR, aS, aT, aU float64
	_, _, _ = W, av, aE
	s = 0
	K = m.G0
	b = K - 64
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 466205815078917
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	if l0 == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108548
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	k = Fn14421(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108549
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108550
	c = Fn3477(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108551
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108552
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(P < Q) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108553
	l = Fn3478(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108555
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if 4294967293 < uint32(U+-5567) {
		d = l
		goto k
	}
	t = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	d = t
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108556
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 491705035915264
	Y = *(*int32)(unsafe.Add(a, _consts[74]))
	Z = Fn14420(m, d, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	if Z != 1 {
		w = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108557
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108559
	if n < 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ab <= n {
		goto c
	}
	v = (i+19)&-8 + n<<3
	g = *(*float64)(unsafe.Add(a, uint32(v)))
	q = *(*float64)(unsafe.Add(a, uint32(d)+56))
	if base.F64_ne(g, g) != 0 {
		F = g
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), g), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(q, float64(0)) != 0 {
		goto d
	}
	G = q
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108558
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ac <= n {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(v))) = G
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	w = ad
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108560
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 491700740947968
	ae = *(*int32)(unsafe.Add(a, _consts[75]))
	af = Fn14420(m, d, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	if af != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108561
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108562
	if o < 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ai <= o {
		goto c
	}
	x = (j+19)&-8 + o<<3
	h = *(*float64)(unsafe.Add(a, uint32(x)))
	r = *(*float64)(unsafe.Add(a, uint32(d)+48))
	if base.F64_ne(h, h) != 0 {
		I = h
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), h), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(r, float64(0)) != 0 {
		goto e
	}
	J = r
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108563
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aj <= o {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(x))) = J
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108552
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ak < al {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	e = Fn3477(m, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108565
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108566
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(an < ao) == 0 {
		goto h
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108567
	p = Fn3478(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if p != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108569
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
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
	return
c:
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
	G = F
	goto m
d:
	if base.F64_ge(g, q) != 0 {
		goto r
	}
	E = q
s:
	F = E
	goto f
r:
	E = g
	goto s
g:
	J = I
	goto o
e:
	if base.F64_ge(h, r) != 0 {
		goto t
	}
	H = r
u:
	I = H
	goto g
t:
	H = h
	goto u
h:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	m.G0 = b + 64
	return
q:
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+16))
	if uint32(at+-5567) < 4294967294 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	f = p
	B = y
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108571
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 491705035915264
	ay = *(*int32)(unsafe.Add(a, _consts[74]))
	az = Fn14420(m, f, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	aR = *(*float64)(unsafe.Add(a, uint32(f)+56))
	aS = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	Fn14425(m, B, ax, az, aR, aS)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108572
	aD = *(*int32)(unsafe.Add(a, uint32(f)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 491700740947968
	aG = *(*int32)(unsafe.Add(a, _consts[75]))
	aH = Fn14420(m, f, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108573
	aT = *(*float64)(unsafe.Add(a, uint32(f)+48))
	aU = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	Fn14425(m, C, aD, aH, aT, aU)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108566
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aM < aN {
		goto p
	}
	goto h
v:
	z = Fn25607(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108569
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if z == 0 {
		goto b
	}
	f = z
	B = A
	goto w
}
func Fn14781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, H, b, I, c, J, K, L, N, r, O, g, P, Q, s, R int32
	var S, T, h, U, V, t, W, X, Y, i, Z, aa, u, ab, ac, ad int32
	var j, ae, af, v, ag, ah, ai, e, aj, k, ak, al, w, am, an, ao int32
	var l, ap, aq, x, ar, as, y, at, au, av, aw, f, ax, d, ay, n int32
	var az, aA, z, aB, aC, aD, o, aE, aF, A, aG, aH, aI, p, aJ, aK int32
	var B, aL, aM, C, aN, aO, aP, aQ, q, aR, aS, D, aT, aU, E, aV int32
	var aW, aX, aY, aZ int32
	var F int64
	_ = G
	G = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 28552942583812
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	c = Fn22911(m, 83157312)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6649
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	K = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if K&1 != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6650
	N = 0
	r = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Fn5500(m, c, l2, r, N, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6651
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	g = Fn22911(m, 82673568)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6652
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn4057(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	T = base.I32_div_s(c-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6653
	h = Fn22911(m, 82646704)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6654
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn3419(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6655
	i = Fn22911(m, 82646704)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6656
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn3419(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = 0
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = base.I32_div_s(c-ac, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6657
	j = Fn22911(m, 82646704)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6658
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn3419(m, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = 0
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	ah = *(*int32)(unsafe.Add(a, _consts[13]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6659
	e = Fn22911(m, 83163496)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6660
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = Fn22911(m, 82646704)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6661
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn3419(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	w = 0
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = base.I32_div_s(e-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6662
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	l = Fn22911(m, 82646704)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6663
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn3419(m, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	x = 0
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	y = 2048
	at = base.I32_div_s(e-as, y)
	*(*uint8)(unsafe.Add(a, uint32(ar+at))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	av = *(*int32)(unsafe.Add(a, _consts[13]))
	aw = base.I32_div_s(c-av, y)
	*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6664
	f = Fn22911(m, 83163752)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6665
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	d = Fn22911(m, 83164008)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	n = Fn22911(m, 82673568)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6667
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn4057(m, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	z = 0
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	aC = *(*int32)(unsafe.Add(a, _consts[13]))
	aD = base.I32_div_s(d-aC, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aB+aD))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6668
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	o = Fn22911(m, 82646704)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6669
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn3419(m, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = 0
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = *(*int32)(unsafe.Add(a, _consts[13]))
	aI = base.I32_div_s(d-aH, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aG+aI))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6670
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	p = Fn22911(m, 82646704)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6671
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	Fn3419(m, p)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	B = 0
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	C = 2048
	aN = base.I32_div_s(d-aM, C)
	*(*uint8)(unsafe.Add(a, uint32(aL+aN))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	aQ = base.I32_div_s(f-aP, C)
	*(*uint8)(unsafe.Add(a, uint32(aO+aQ))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6672
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	q = Fn22911(m, 82646704)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6673
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	Fn3419(m, q)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		D = 0
		aT = *(*int32)(unsafe.Add(a, _consts[12]))
		aU = *(*int32)(unsafe.Add(a, _consts[13]))
		E = 2048
		aV = base.I32_div_s(f-aU, E)
		*(*uint8)(unsafe.Add(a, uint32(aT+aV))) = uint8(D)
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
		aW = *(*int32)(unsafe.Add(a, _consts[12]))
		aX = *(*int32)(unsafe.Add(a, _consts[13]))
		aY = base.I32_div_s(c-aX, E)
		*(*uint8)(unsafe.Add(a, uint32(aW+aY))) = uint8(D)
		*(*int32)(unsafe.Add(a, uint32(c)+96)) = f
		aZ = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = aZ
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn15448(m *base.Module) {
	a := m.M
	var x, y, b, z, c, A, B, C, n, D, E, F, G, H, e, I int32
	var o, J, K, L, N, O, f, P, p, Q, R, S, T, U, g, V int32
	var q, W, X, Y, Z, aa, r, ab, h, ac, i, ad, s, ae, af, t int32
	var u, ag, ah, ai, v, j, aj, d, ak, w, al, am, an, ao, ap, k int32
	var aq, ar, as, at, au, av int32
	var l int64
	_, _, _, _, _, _ = x, F, L, S, Y, at
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 57720065490950
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	c = Fn22911(m, 82645600)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3393(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13441
	C = *(*int32)(unsafe.Add(a, _consts[79]))
	n = Fn5024(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13443
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if c == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[80]))
	F = Fn3462(m, c, E, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13444
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	o = Fn5024(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13446
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if e == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[82]))
	L = Fn3462(m, e, K, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13447
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	f = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	P = *(*int32)(unsafe.Add(a, _consts[83]))
	p = Fn5024(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13449
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if f == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	S = Fn3462(m, f, R, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13450
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	g = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	V = *(*int32)(unsafe.Add(a, _consts[85]))
	q = Fn5024(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13452
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if g == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[86]))
	Y = Fn3462(m, g, X, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13453
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	r = *(*int32)(unsafe.Add(a, _consts[87]))
	if r&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = r | 1
	Fn15448(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13454
	h = Fn5114(m, 37)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13455
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn5127(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13456
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	s = Fn5133(m, h, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13457
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	af = *(*int32)(unsafe.Add(a, _consts[88]))
	t = -1
	u = Fn5102(m, af, 0, s, 1, t, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13458
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	ai = *(*int32)(unsafe.Add(a, _consts[90]))
	v = 0
	j = Fn5117(m, ah, ai, 1, 4, v, v)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13459
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	d = Fn5126(m, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13460
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	w = Fn5133(m, j, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13461
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	Fn5103(m, h, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13462
	Fn5103(m, j, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13463
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn5103(m, d, i)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13464
	k = Fn22911(m, 83201128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13465
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	ar = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn15449(m, k, ar)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		at = 0
		*(*int32)(unsafe.Add(a, _consts[93])) = k
		au = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = au
		m.G0 = b + 48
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
}
func Fn15449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, e, j, k, l, n, o, p, q, c, r, d, s int32
	var f, t, u, v, w, x, y, z, A int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13397
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = e | 1
	Fn15448(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13398
	k = Fn22911(m, 82687688)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13399
	c = Fn22911(m, 82755664)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13400
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83201384)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13401
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
		t = *(*int32)(unsafe.Add(a, _consts[12]))
		u = *(*int32)(unsafe.Add(a, _consts[13]))
		v = base.I32_div_s(c-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[12]))
		y = *(*int32)(unsafe.Add(a, _consts[13]))
		z = base.I32_div_s(l0-y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15580(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, J, b, K, L, N, O, c, P, n, Q, R, x, S, T, U int32
	var o, V, W, y, X, Y, Z, aa, ab, e, f, k, ac, ad, ae, af int32
	var p, ag, ah, q, i, ai, z, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, j, g, A, az, aA, aB, aC, r, B int32
	var aD, aE, aF, C, aG, aH, aI, l, D, s, aJ, E, t, F, aK, aL int32
	var G, aM, aN, aO, aP, h, aQ, aR, aS, u, aT, aU, v, aV, aW, H int32
	var aX, d, aY int32
	var I int64
	_ = aM
	w = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 491327078793220
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if l0 == w {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114397
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	N = Fn1952(m, l0, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		d = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114398
	c = Fn22911(m, 83200336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114399
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	n = Fn22911(m, 82683728)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114400
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn4338(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 0
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114401
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	o = Fn22911(m, 82683728)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114402
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn4338(m, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = 0
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = base.I32_div_s(c-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114403
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aa = Fn1709(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 1 {
		goto j
	}
	e = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114408
	f = 0
	k = Fn1702(m, l0, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if k == 37 {
		goto l
	}
	if k == 91 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114409
	ad = *(*int32)(unsafe.Add(a, _consts[95]))
	ae = Fn1955(m, l0, ad, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		d = f
		goto b
	}
	p = e + 1
	if k == 92 {
		goto m
	}
	j = k
	g = p
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114416
	A = g + 1
	az = Fn1709(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az <= A {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114417
	aB = Fn1702(m, l0, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 45 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114418
	r = g + 2
	B = Fn1702(m, l0, A)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if B != 92 {
		l = B
		D = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114419
	aE = Fn1709(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= r {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114420
	C = Fn1702(m, l0, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114421
	aH = Fn15574(m, C)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		d = f
		goto b
	}
	l = C
	D = g + 3
o:
	if l < j {
		d = f
		goto b
	}
	if 64 < l-j {
		d = f
		goto b
	}
	s = j
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114422
	Fn15585(m, c, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	E = (s + 1) & 65535
	if E <= l {
		s = E
		goto p
	}
	h = D
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114403
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aQ = Fn1709(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if h < aQ {
		e = h
		goto k
	}
j:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aS != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114405
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if u == 0 {
		goto c
	}
	aT = Fn4341(m, u)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114407
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if v == 0 {
		goto c
	}
	aV = Fn4341(m, v)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto q
	}
	H = c
r:
	d = H
b:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aY
	m.G0 = b + 32
	return d
g:
	d = c
	goto b
c:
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114423
	Fn15585(m, c, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = g
	goto d
e:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aO)
	h = q
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114413
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	F = *(*int32)(unsafe.Add(a, _consts[96]))
	if F&1 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = F | 1
	Fn15563(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114415
	aL = 0
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	if t == aL {
		goto c
	}
	aM = Fn3482(m, t, G)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = q
	goto d
h:
	switch i + -100 {
	case 0:
		goto s
	case 1:
		goto u
	case 2:
		goto e
	default:
	}
	if i == 48 {
		goto e
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114412
	ax = Fn15574(m, i)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		d = f
		goto b
	}
	j = i
	g = q
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114424
	aj = *(*int32)(unsafe.Add(a, _consts[82]))
	ak = Fn1955(m, l0, aj, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114425
	am = *(*int32)(unsafe.Add(a, _consts[84]))
	an = Fn1955(m, l0, am, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114426
	ap = *(*int32)(unsafe.Add(a, _consts[86]))
	aq = Fn1955(m, l0, ap, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114427
	as = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn15584(m, c, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
i:
	h = e + 2
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114410
	ag = Fn1709(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag <= p {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114411
	q = e + 2
	i = Fn1702(m, l0, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	z = i + -110
	if 6 < uint32(z) {
		goto h
	}
	if int32(1)<<(uint(z)%32)&113 == 0 {
		goto h
	}
	goto e
v:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aw)
	goto i
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114428
	au = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn15584(m, c, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto i
q:
	H = 0
	goto r
}
func Fn16284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, Q, b, R, p, f, S, T, U, V, W, c, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, q, e, g, h, i, ag, j, ah, d, ai, aj int32
	var ak, al, am, r, k, an, s, t, z, A, l, ao, n, ap, o, B int32
	var aq, C, u, D, E, ar, as, at, au, F, v, G, H, av, aw, ax int32
	var w, I, ay, az, aA, x, aB int32
	var J int64
	var K, L, aC, aD, N, O, P, aE, aF, aG, aH, aI float64
	y = 0
	Q = m.G0
	b = Q - 48
	m.G0 = b
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 770418348654597
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == y {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179378
	if f == 0 {
		c = y
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if uint32(U+-5351) < 2 {
		c = f
		goto c
	}
	V = Fn25607(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179379
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179380
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	X = *(*int32)(unsafe.Add(a, _consts[98]))
	Y = Fn1714(m, l1, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179381
	aa = *(*int32)(unsafe.Add(a, _consts[99]))
	ab = Fn1714(m, l1, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179382
	if c == 0 {
		goto b
	}
	q = 36
d:
	e = *(*int32)(unsafe.Add(a, uint32(c+q)))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179386
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	g = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179387
	K = *(*float64)(unsafe.Add(a, uint32(g)+16))
	h = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	L = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179388
	aC = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aD = *(*float64)(unsafe.Add(a, uint32(h)+24))
	i = Fn22911(m, 83102656)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179389
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	N = float64(0.5)
	O = base.F64_mul(aC, N)
	P = base.F64_mul(aD, N)
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_sub(L, P)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_add(K, O)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179390
	j = Fn22911(m, 83102656)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179391
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_add(L, P)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_sub(K, O)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179392
	d = Fn22911(m, 83223408)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179393
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	am = base.I32_div_s(d-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179394
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	k = Fn22911(m, 83039216)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179395
	if s == 0 {
		goto b
	}
	aE = *(*float64)(unsafe.Add(a, uint32(s)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179396
	if t == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179397
	aF = *(*float64)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = aF
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = aE
	o = k
j:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e != aq {
		goto k
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179403
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if u == C {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179404
	D = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	E = Fn16300(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	as = Fn16279(m, l0, D, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = as
	I = 179406
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	ay = Fn12026(m, o, w)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	x = ay
f:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	m.G0 = b + 48
	return x
e:
	x = 0
	goto f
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179385
	if c == 0 {
		goto b
	}
	q = 32
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179383
	ad = *(*int32)(unsafe.Add(a, _consts[100]))
	ae = Fn1714(m, l1, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179384
	if c == 0 {
		goto b
	}
	q = 40
	goto d
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179398
	l = Fn12025(m, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = Fn22911(m, 83039216)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179400
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if l == 0 {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179401
	aI = *(*float64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_sub(aH, aI)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = aG
	o = n
	goto j
k:
	au = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if e != au {
		x = o
		goto f
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179407
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == F {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179408
	G = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	H = Fn16299(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	aw = Fn16279(m, l0, G, H)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	w = aw
	I = 179410
	goto l
}
func Fn16836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, x, b, y, c, z, A, B, h, C, D, i, E, F, d, G int32
	var H, I, r, J, j, K, L, N, s, k, O, f, e, g, t, P int32
	var Q, R, S, u, v, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, l, af, ag, ah, ai, aj, ak, al, am, an, ao, n, ap, aq, ar int32
	var as, at, au, av, o, aw, ax, ay, az, aA, aB, aC, p, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var w int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = P, U, X, Z, ac, ah, aj, am, ar, at, ay, aA, aF, aH, aN, aQ
	q = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 256031590449157
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	c = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59613
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn1584(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59614
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59615
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	h = Fn15667(m, l2, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59616
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	D = *(*int32)(unsafe.Add(a, _consts[101]))
	i = Fn15667(m, l2, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59617
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	F = *(*int32)(unsafe.Add(a, _consts[102]))
	d = Fn15667(m, l2, F, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	f = q
	e = i
	g = 89351020
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59620
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	P = Fn1723(m, c, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59621
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	R = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if R&1 != 0 {
		goto f
	}
	Fn4157(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59622
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	v = Fn2186(m, e, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59623
	U = Fn1723(m, c, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59624
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	W = *(*int32)(unsafe.Add(a, _consts[105]))
	X = Fn1723(m, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59625
	Z = Fn1723(m, c, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[41]))
	ac = Fn1723(m, c, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59627
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	ae = *(*int32)(unsafe.Add(a, _consts[106]))
	l = Fn15667(m, l2, ae, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if l == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	ag = *(*int32)(unsafe.Add(a, _consts[107]))
	ah = Fn1723(m, c, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59629
	aj = Fn1723(m, c, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	al = *(*int32)(unsafe.Add(a, _consts[43]))
	am = Fn1723(m, c, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59631
	ao = *(*int32)(unsafe.Add(a, _consts[108]))
	n = Fn15667(m, l2, ao, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if n == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59632
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	aq = *(*int32)(unsafe.Add(a, _consts[109]))
	ar = Fn1723(m, c, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59633
	at = Fn1723(m, c, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59634
	av = *(*int32)(unsafe.Add(a, _consts[44]))
	o = Fn15667(m, l2, av, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59635
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	ax = *(*int32)(unsafe.Add(a, _consts[45]))
	ay = Fn1723(m, c, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59636
	aA = Fn1723(m, c, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59637
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	p = Fn15667(m, l2, aC, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if p == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59638
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	aE = *(*int32)(unsafe.Add(a, _consts[46]))
	aF = Fn1723(m, c, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59639
	aH = Fn1723(m, c, p)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59640
	aJ = *(*int32)(unsafe.Add(a, _consts[30]))
	aK = Fn15667(m, l2, aJ, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59641
	aM = *(*int32)(unsafe.Add(a, _consts[47]))
	aN = Fn1723(m, c, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
l:
	if f != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59642
	aP = *(*int32)(unsafe.Add(a, _consts[110]))
	aQ = Fn1723(m, c, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59643
	aS = Fn1573(m, c)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aU
		m.G0 = b + 48
		return aS
	}
a:
	return 0
n:
	f = j
	e = d
	g = 89351020
	goto b
d:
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
	if d != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, _consts[111]))
	k = H
c:
	f = 1
	e = k
	g = 89351024
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59618
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	I = *(*int32)(unsafe.Add(a, _consts[112]))
	r = Fn1736(m, d, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59619
	K = *(*int32)(unsafe.Add(a, _consts[112]))
	L = Fn1736(m, d, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, _consts[111]))
	if r == 0 {
		k = s
		goto c
	}
	f = j
	e = s
	g = 89351020
	goto b
p:
	if r != 0 {
		goto n
	}
	k = d
	goto c
}
func Fn17674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, z, b, A, f, B, C, D, E, c, F, G, H, I, J, K int32
	var L, N, O, g, P, t, Q, R, S, T, U, j, u, h, V, W int32
	var k, X, Y, l, Z, n, aa, v, ab, ac, ad, w, ae, i, af, o int32
	var ag, ah, ai, aj, ak, al, am, x, an, d, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, p, aB, aC, aD, q, aE, aF, r, aG int32
	var aH, e, aI, aJ int32
	var y int64
	_ = ac
	s = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	if l2 == s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43559
	f = Fn17675(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43561
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+224))
	c = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43562
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43563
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
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43564
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+104))
	g = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43565
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	t = 0
	if g == t {
		j = t
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if uint32(S+-1) < 2 {
		j = g
		goto e
	}
	T = Fn25607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = T
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43566
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43567
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	h = Fn22911(m, 82569200)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43568
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Fn1584(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43569
	k = Fn1572(m, h, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[113]))
	l = Fn1572(m, k, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l == 0 {
		goto b
	}
	n = Fn1572(m, l, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43575
	if n == v {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[114]))
	ac = Fn1572(m, n, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43576
	w = Fn1573(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43577
	i = Fn17676(m, l0, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43579
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if o == 0 {
		goto b
	}
	ag = Fn12367(m, o, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43563
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+108))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43582
	x = Fn17677(m, b, l1, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	d = Fn17676(m, l0, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d == 0 {
		e = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43584
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if ap&1 != 0 {
		goto j
	}
	Fn17594(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
j:
	ar = *(*int32)(unsafe.Add(a, _consts[116]))
	if l1 == ar {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[117]))
	if l1 != as {
		goto f
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43585
	at = *(*int32)(unsafe.Add(a, _consts[118]))
	au = Fn1736(m, d, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43586
	aw = *(*int32)(unsafe.Add(a, _consts[119]))
	ax = Fn1736(m, d, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43587
	az = Fn12394(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = az
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aI
	m.G0 = b + 48
	return e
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
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43595
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if r == 0 {
		goto b
	}
	aG = Fn12367(m, r, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = aG
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43588
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43593
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if q == 0 {
		goto b
	}
	aE = Fn12367(m, q, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = aE
	goto c
m:
	aD = *(*int32)(unsafe.Add(a, _consts[116]))
	if l1 == aD {
		goto n
	}
	goto f
i:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43581
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	if p == 0 {
		goto b
	}
	aB = Fn12367(m, p, i)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		e = aB
		goto c
	}
a:
	return 0
}
func Fn17686(m *base.Module) {
	a := m.M
	var y, N, b, O, z, P, Q, j, R, k, S, A, T, U, B, C int32
	var V, l, W, X, D, f, Y, Z, aa, n, ab, o, ac, ad, E, c int32
	var ae, d, af, g, ag, p, ah, ai, aj, F, q, ak, al, am, r, an int32
	var ao, e, s, h, ap, aq, ar, G, H, as, I, at, J, K, au, L int32
	var av, t, aw, ax, u, ay, az, v, aA, aB, aC, w, aD, aE, aF, aG int32
	var i, aH, aI, x, aJ, aK, aL, aM, aN int32
	_ = aM
	y = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(y)
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	base.MemoryFill(m, b+28, y, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45275
	z = *(*int32)(unsafe.Add(a, _consts[121]))
	if z&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = z | 1
	Fn17686(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45276
	Q = *(*int32)(unsafe.Add(a, _consts[122]))
	j = Fn5116(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45277
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn5127(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45278
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	A = Fn5133(m, j, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	U = *(*int32)(unsafe.Add(a, _consts[123]))
	B = 0
	C = Fn5102(m, U, B, A, 1, -1, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	l = Fn5114(m, 60)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45281
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	Fn5103(m, j, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 45282
	D = 0
	f = Fn5107(m, D, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn5109(m, f, 9, 14)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45284
	Fn5109(m, f, 32, 33)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45285
	n = Fn5120(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45286
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = Fn5136(m, n, -536870849)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45287
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	Fn5103(m, l, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45288
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	c = Fn5129(m, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45289
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	d = Fn5131(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45290
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	g = Fn5126(m, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45291
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	p = Fn5133(m, d, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45292
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	Fn5103(m, n, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 45293
	Fn5103(m, o, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45294
	q = Fn5140(m, d, -1073741781)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45295
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	Fn5103(m, c, q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45296
	am = *(*int32)(unsafe.Add(a, _consts[122]))
	r = Fn5116(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45297
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	Fn5104(m, d, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45298
	e = 0
	s = 1
	h = Fn5108(m, e, e, e, e, e, s, s, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45299
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	Fn5109(m, h, 60, 61)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45300
	Fn5109(m, h, 62, 63)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45301
	G = 1
	H = Fn5111(m, h, G, G)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45302
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = Fn5121(m, H)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45303
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = 1
	K = Fn5110(m, J, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45304
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	L = Fn5113(m, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45305
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	t = Fn5112(m, I, L)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45306
	Fn5104(m, d, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45307
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	ay = *(*int32)(unsafe.Add(a, _consts[124]))
	az = *(*int32)(unsafe.Add(a, _consts[125]))
	v = Fn5117(m, ay, az, 1, 4, u, u)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45308
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	Fn5103(m, g, v)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45309
	Fn5103(m, q, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 45310
	w = Fn5114(m, 38)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45311
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	Fn5103(m, r, w)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45312
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn5103(m, t, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45313
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Fn5103(m, v, k)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45314
	aH = *(*int32)(unsafe.Add(a, _consts[126]))
	aI = *(*int32)(unsafe.Add(a, _consts[127]))
	x = Fn5117(m, aH, aI, 1, 3, i, i)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45315
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	Fn5103(m, w, x)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 45316
	Fn5103(m, x, c)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		aM = 0
		*(*int32)(unsafe.Add(a, _consts[128])) = C
		aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aN
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn18291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, O, b, P, t, u, Q, c, R, D, S, T, v, k, U, V int32
	var W, X, E, Y, f, w, x, Z, l, aa, ab, ac, ad, y, z, ae int32
	var g, af, ag, ah, n, ai, o, aj, ak, al, am, an, ao, A, p, ap int32
	var aq, ar, as, F, at, G, d, au, h, e, av, H, I, q, i, aw int32
	var ax, ay, B, az, aA, J, aB, aC, aD, aE, aF, aG, aH, aI, j, aJ int32
	var K, aK, aL, aM, aN, r, L, aO, aP, s, aQ, aR, N, aS, aT int32
	var aU int64
	_ = aF
	C = 0
	O = m.G0
	b = O - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	base.MemoryFill(m, b+24, C, int32(40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46325
	if t == C {
		goto b
	}
	u = Fn17682(m, t, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46327
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if u == 0 {
		goto b
	}
	c = Fn3477(m, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 46328
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46329
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(S < T) == 0 {
		N = D
		goto d
	}
	v = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46330
	k = Fn3478(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if 4294967293 < uint32(X+-3669) {
		f = k
		goto f
	}
	E = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	f = E
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46333
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46334
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	if x == 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	if Z != 0 {
		goto g
	}
	r = f
h:
	if v != 0 {
		goto i
	}
	s = r
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46329
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aQ < aR {
		v = s
		goto e
	}
	N = s
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aS
	m.G0 = b + 64
	return N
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46338
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	l = Fn22911(m, 82661232)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46339
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	ab = Fn25522(m, 83300312)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn3810(m, l, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y == 0 {
		goto b
	}
	z = Fn3813(m, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46343
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if z == 0 {
		goto b
	}
	g = Fn3814(m, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46345
	ag = Fn3815(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46346
	n = Fn3816(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46347
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46348
	o = Fn3817(m, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46349
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	if o != 0 {
		goto m
	}
	A = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46350
	p = Fn3818(m, n)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46352
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if p == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+16))
	if uint32(as+-4563) < 2 {
		G = p
		goto n
	}
	F = Fn25607(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	G = F
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46353
	d = Fn22911(m, 83309960)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46354
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46355
	e = Fn22911(m, 83300824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46356
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46357
	i = Fn22911(m, 83305064)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	aU = *(*int64)(unsafe.Add(a, uint32(q)+16))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aU
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(ax)
	B = 0
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	J = 2048
	aB = base.I32_div_s(e-aA, J)
	*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46360
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -9223372034707292160
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = *(*int32)(unsafe.Add(a, _consts[13]))
	aE = base.I32_div_s(d-aD, J)
	*(*uint8)(unsafe.Add(a, uint32(aC+aE))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46361
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aF = Fn3827(m, l, A, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46345
	aH = Fn3815(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	j = Fn22911(m, 83283184)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	aN = base.I32_div_s(j-aM, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aL+aN))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	r = j
	goto h
m:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+16))
	if am&-2 == 372 {
		A = o
		goto c
	}
	an = Fn25607(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = an
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 46364
	L = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	aO = Fn17659(m, v, r, L)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	s = aO
	goto j
}
func Fn18922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, I, b, J, d, K, g, s, L, e, N, O, P, h, Q, R int32
	var S, t, T, u, U, V, W, X, Y, Z, aa, i, ab, ac, ad, ae int32
	var c, af, j, v, ag, w, ah, ai, k, aj, x, y, ak, f, al, am int32
	var an, l, ao, ap, aq, z, A, ar, as, n, at, B, C, au, av, o int32
	var aw, D, E, ax, p, ay, F, q, G, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var r int64
	_, _, _ = H, R, ap
	H = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 733730738012166
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	d = Fn22911(m, 83117104)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170837
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	s = Fn5826(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170838
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	e = Fn22911(m, 82569200)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170839
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn1584(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170840
	P = *(*int32)(unsafe.Add(a, _consts[130]))
	h = Fn1572(m, e, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	R = Fn1572(m, h, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 170843
	t = Fn1573(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170844
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	W = base.I32_div_s(d-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 170845
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170846
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+120))
	m.T0[Z].(func(*base.Module, int32, int32))(m, l1, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+212))
	m.T0[ad].(func(*base.Module, int32, int32))(m, l1, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170848
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 83043768)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170849
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170850
	v = *(*int32)(unsafe.Add(a, uint32(j)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	Fn12127(m, c, v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170851
	w = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	ah = *(*int32)(unsafe.Add(a, _consts[132]))
	Fn12130(m, c, w, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170853
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	aj = 0
	x = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	if k == aj {
		goto b
	}
	y = Fn5826(m, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	f = Fn22911(m, 82569200)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170855
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	Fn1584(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170856
	an = *(*int32)(unsafe.Add(a, _consts[134]))
	l = Fn1572(m, f, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170858
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if l == 0 {
		goto b
	}
	ap = Fn1572(m, l, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170859
	A = Fn1573(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170860
	Fn12130(m, c, x, A)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170862
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	at = 0
	B = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	if n == at {
		goto b
	}
	C = Fn5826(m, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	Fn12130(m, c, B, C)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170864
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	aw = 0
	D = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	if o == aw {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170865
	E = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	Fn12130(m, c, D, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170866
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	ay = 0
	F = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if p == ay {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170867
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170868
	G = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	Fn12130(m, c, F, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170869
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB<<3)+220))
	m.T0[aC].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170870
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn18923(m, l0, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170871
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aF+aG<<3)+156))
	m.T0[aH].(func(*base.Module, int32))(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aJ == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170872
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aK+aL<<3)+216))
	m.T0[aM].(func(*base.Module, int32))(m, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	m.G0 = b + 48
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
}
func Fn19707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, I, b, v, w, x, J, K, j, y, e, d, L, z, N, k int32
	var O, f, P, Q, R, l, S, T, g, U, V, W, X, Y, Z, A int32
	var aa, ab, ac, ad, c, ae, af, ag, ah, ai, aj, ak, al, n, am, h int32
	var an, ao, ap, o, aq, ar, i, as, at, au, av, aw, ax, B, ay, az int32
	var aA, C, aB, p, aC, aD, q, aE, aF, aG, aH, D, aI, aJ, aK, E int32
	var F, r, G, H, aL, s, aM, t, aN int32
	var aO int64
	_, _, _, _ = W, Y, au, aw
	u = 0
	I = m.G0
	b = I - 208
	m.G0 = b
	v = -1
	w = u
	x = u
e:
	if v == 1 {
		e = w
		d = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 3
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	y = b + 8
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	e = J
	d = b + 184
f:
	if e == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(L)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if e == 1 {
		goto i
	}
	Fn95(m, z, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, _consts[0])) = aN
	m.G0 = b + 208
	return t
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto j
a:
	aK = int32(m.ExcTag)
	aO = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aK == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return 0
h:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 11938
	ad = *(*int32)(unsafe.Add(a, _consts[138]))
	c = Fn15341(m, l1, ad, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if c == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+16))
	if base.B2i32(uint32(aj+-2239) < 2) == 0 {
		t = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11951
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if ak != 0 {
		t = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11952
	Fn15351(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 11953
	n = Fn22911(m, 83355544)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11954
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	h = Fn22911(m, 82569200)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11955
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	Fn1584(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11956
	ap = *(*int32)(unsafe.Add(a, _consts[139]))
	o = Fn1572(m, h, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11958
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	if o != 0 {
		goto n
	}
	Fn22909(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11939
	k = Fn22911(m, 83355544)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11940
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	f = Fn22911(m, 82569200)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11941
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	Fn1584(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11942
	R = *(*int32)(unsafe.Add(a, _consts[139]))
	l = Fn1572(m, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11944
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	if l != 0 {
		goto o
	}
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
o:
	g = Fn1572(m, l, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11945
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	if g != 0 {
		goto p
	}
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11946
	W = Fn1586(m, g, 33)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11947
	Y = Fn1572(m, g, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11948
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	A = Fn1573(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11949
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = A
	Fn19355(m, k, A, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11950
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	Fn22925(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11965
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = C
	if l1 != 0 {
		goto q
	}
	Fn22909(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
n:
	i = Fn1572(m, o, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11959
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	if i != 0 {
		goto r
	}
	Fn22909(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11960
	au = Fn1586(m, i, 33)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11961
	aw = Fn1572(m, i, l3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11962
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	B = Fn1573(m, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11963
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = B
	Fn19355(m, n, B, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11964
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	Fn22925(m, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11966
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	p = Fn14589(m, l1, C)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if p == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11967
	if l4 != 0 {
		goto t
	}
	Fn22909(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11968
	D = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	aI = Fn15384(m, p, l2, D)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	t = aI
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 11969
	q = Fn22911(m, 83355544)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11970
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	aF = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn19355(m, q, aF, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11971
	Fn22925(m, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
k:
	E = int32(aO)
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(E+4)))
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	G = b + 8
	H = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if H == 0 {
		goto d
	}
	if G == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if aL == G {
		goto u
	}
	s = 0
v:
	if s != 0 {
		goto w
	}
	Fn95(m, r, F)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = s
	w = F
	x = d
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	s = H
	goto v
}
func Fn20544(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, J, b, K, c, L, w, x, l, y, N, O, z, P, A, Q int32
	var n, R, S, B, T, U, V, h, W, X, C, Y, Z, aa, ab, g int32
	var D, ac, ad, ae, o, af, ag, p, ah, ai, q, d, aj, E, ak, al int32
	var am, an, ao, ap, aq, ar, i, as, F, at, au, av, aw, ax, f, r int32
	var ay, az, G, aA, aB, s, aC, e, aD, aE, aF, j, aG, aH, aI, aJ int32
	var aK, aL, k, t, aM, aN, u, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ int32
	var v, H int64
	_, _, _, _ = I, ah, ay, aO
	I = 0
	J = m.G0
	b = J - 48
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 683385131368454
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	c = Fn22911(m, 83416472)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159115
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	y = Fn4076(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159116
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = Fn20500(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159117
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	Fn20511(m, c, w, x, O, z, 0, A)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159118
	n = Fn22911(m, 82646704)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159119
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn3419(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = 0
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159120
	h = Fn22911(m, 82646704)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159121
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn3617(m, h, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = 0
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159122
	Fn3708(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = 0
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	ae = base.I32_div_s(c-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	if g == D {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159124
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	af = Fn3475(m, o, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159126
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	ah = Fn3413(m, p, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159128
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == 0 {
		goto b
	}
	d = Fn4343(m, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159129
	if d == E {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159130
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+108))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159131
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+104))
	i = m.T0[ar].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159132
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	F = 0
	if i == F {
		f = F
		goto d
	}
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(at+au<<3)+16))
	if uint32(av+-6721) < 2 {
		f = i
		goto d
	}
	aw = Fn25607(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = aw
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159134
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if r == 0 {
		goto b
	}
	ay = Fn3413(m, r, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159135
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	if f == G {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159136
	aA = Fn20480(m, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159137
	s = Fn20477(m, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159139
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if s == 0 {
		goto b
	}
	e = Fn3477(m, s)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159141
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(aE < aF) == 0 {
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159142
	j = Fn3478(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159143
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j != 0 {
		goto j
	}
	k = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159145
	t = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t == 0 {
		goto b
	}
	aM = Fn3475(m, t, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159147
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	if u == 0 {
		goto b
	}
	aO = Fn3413(m, u, k)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159141
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aQ < aR {
		goto i
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 159130
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(aT+aU<<3)+108))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto h
	}
g:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aY
	m.G0 = b + 48
	return c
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
j:
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+aI<<3)+16))
	if uint32(aJ+-1) < 2 {
		k = j
		goto f
	}
	aK = Fn25607(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	k = aK
	goto f
}
func Fn21195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, U, b, V, W, X, Y, Z, aa, c, l, n, ab, o, ac, x int32
	var d, ad, y, ae, p, af, z, e, ag, A, ah, B, ai, f, aj, C int32
	var g, ak, D, al, am, an, E, ao, F, h, ap, aq, ar, as, at, au int32
	var q, av, aw, G, i, H, ax, I, ay, az, r, aA, s, t, J, aB int32
	var j, aC, aD, u, aE, K, aF, L, aG, aH, aI, N, O, aJ, P, aK int32
	var Q, aL, R, aM, S, aN, aO, aP, T, aQ, aR int32
	var k, v int64
	w = 0
	U = m.G0
	b = U - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 328006652395528
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if l1 == w {
		c = w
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76371
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76372
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = Fn20799(m, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76374
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n == 0 {
		goto b
	}
	o = Fn19197(m, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76375
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if o == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76377
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if l == 0 {
		goto b
	}
	d = Fn15613(m, l, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76379
	y = Fn8733(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76380
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	p = Fn21021(m, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76381
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	if p == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76382
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	e = Fn5744(m, y, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76383
	if d == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76384
	ah = *(*int32)(unsafe.Add(a, _consts[141]))
	B = Fn15667(m, d, ah, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76385
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	f = Fn21025(m, l2, B, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76386
	if e == C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76387
	g = Fn3618(m, e, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76388
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	D = 0
	if g == D {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+16))
	if uint32(an+-1) < 2 {
		F = g
		goto d
	}
	E = Fn25607(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if E != 0 {
		F = E
		goto d
	}
g:
	G = 0
	i = f
h:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76393
	ax = *(*int32)(unsafe.Add(a, _consts[102]))
	I = Fn15667(m, d, ax, H)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76394
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	az = *(*int32)(unsafe.Add(a, _consts[142]))
	r = Fn15668(m, d, az, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if r == 0 {
		u = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76396
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76398
	t = *(*int32)(unsafe.Add(a, uint32(s)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t == 0 {
		goto b
	}
	J = Fn12281(m, t, r)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if J != 0 {
		u = J
		goto e
	}
	j = b + 16
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76399
	aC = Fn8461(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = aC
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aQ
	m.G0 = b + 48
	return T
a:
	return 0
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76389
	h = Fn3618(m, e, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76391
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76392
	if h != 0 {
		goto j
	}
	q = 0
f:
	av = Fn21026(m, f, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = F
	i = av
	goto h
j:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+16))
	if uint32(as+-1) < 2 {
		q = h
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76400
	aE = *(*int32)(unsafe.Add(a, _consts[56]))
	K = Fn15668(m, d, aE, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76401
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	L = Fn21051(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76402
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76403
	aH = Fn21196(m, c, I)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76405
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	if i == N {
		goto b
	}
	O = Fn20805(m, i)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76406
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	P = Fn18063(m, G)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76407
	aL = *(*int32)(unsafe.Add(a, _consts[143]))
	R = Fn15668(m, d, aL, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76408
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	S = Fn14136(m, R)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 76409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	aO = Fn21197(m, c, K, u, aH, O, P, L, S)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	T = aO
	goto i
}
func Fn21868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, X, Y, C, D, Z, d, q, aa, E, r, ab, ac, F int32
	var e, ad, G, f, ae, af, H, s, g, ag, I, ah, t, h, ai, J int32
	var i, aj, ak, u, K, j, al, L, am, v, k, an, N, l, ao, ap int32
	var O, w, n, aq, P, ar, x, o, as, Q, p, at, au, R, y, z int32
	var av, S, T, A, aw, ax, B, U, c, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI int32
	var aJ, aK float32
	_ = V
	V = 0
	W = m.G0
	b = W - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199526
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	aJ = Fn21867(m, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if C == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199527
	if l1 == 0 {
		goto a
	}
	D = 16
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199529
	Z = 0
	d = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if d == Z {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199530
	if q < 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa <= q {
		goto b
	}
	E = (d + 15) & -4
	r = *(*int32)(unsafe.Add(a, uint32(E+q<<2)))
	if C == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ab != ac {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199531
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199532
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	e = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if e < F {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad <= e {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(E+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199533
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	f = Fn22911(m, 83472240)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(af)
	H = e
	s = f
	g = G
g:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if ag != 0 {
		goto h
	}
	u = s
	K = H
	j = g
i:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if al != 0 {
		goto j
	}
	O = K
	w = u
	n = j
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if aq != 0 {
		goto l
	}
	R = O
	y = w
	z = n
m:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if av != 0 {
		goto n
	}
	B = y
	U = R
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199553
	c = Fn22911(m, 83475960)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(B)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199554
	aK = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	aA = Fn21870(m, b, B, base.F32_mul(aJ, aK))
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(az)
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[12]))
		aE = *(*int32)(unsafe.Add(a, _consts[13]))
		aF = base.I32_div_s(c-aE, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(aD+aF))) = uint8(aC)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
		aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aG
		m.G0 = b + 32
		return c
	}
c:
	return 0
a:
	Fn22909(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199528
	if l1 == 0 {
		goto a
	}
	D = 12
	goto f
b:
	Fn22930(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = q
	s = l1
	g = r
	goto g
h:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199535
	if g == I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199536
	ah = 0
	t = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == ah {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199537
	if h < 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ai <= h {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32((t+15)&-4+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199538
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	i = Fn22911(m, 83472240)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(s)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(ak)
	u = i
	K = h
	j = J
	goto i
j:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199540
	if j == L {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199541
	am = 0
	v = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if v == am {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199542
	if k < 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if an <= k {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32((v+15)&-4+k<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199543
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	l = Fn22911(m, 83472240)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(ap)
	O = k
	w = l
	n = N
	goto k
l:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199545
	if n == P {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199546
	ar = 0
	x = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	if x == ar {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199547
	if o < 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if as <= o {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32((x+15)&-4+o<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199548
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	p = Fn22911(m, 83472240)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(w)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(au)
	R = o
	y = p
	z = Q
	goto m
n:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199550
	if z == S {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199551
	T = *(*int32)(unsafe.Add(a, uint32(z)+80))
	A = Fn22911(m, 83472240)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(y)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = T
	*(*uint16)(unsafe.Add(a, uint32(A)+8)) = uint16(ax)
	B = A
	U = T
	goto o
}
func Fn21886(m *base.Module, l0 int32) {
	a := m.M
	var X, Y, b, Z, q, d, aa, ab, ac, ad, y, ae, z, af, ag, A int32
	var ah, e, ai, f, aj, ak, al, am, B, an, C, ao, D, g, r, h int32
	var ap, aq, ar, as, E, at, F, au, av, s, i, aw, ax, ay, az, G int32
	var aA, H, aB, I, J, K, c, t, j, aC, aD, aE, aF, L, aG, N int32
	var u, aH, v, k, aI, aJ, aK, aL, O, aM, P, aN, aO, w, l, aP int32
	var aQ, aR, aS, Q, aT, R, n, aU, aV, aW, aX, S, aY, T, aZ, x int32
	var o, a0, a1, a2, a3, a4, a5, p, a6, U, a7, a8, V, a9, W, ba int32
	var bb, bc int32
	_ = a7
	X = 0
	Y = m.G0
	b = Y - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 874622845190145
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == X {
		goto a
	}
	d = Fn4126(m, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203641
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+16))
	if ad&-2 == 872 {
		z = d
		goto e
	}
	y = Fn25607(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if y == 0 {
		goto a
	}
	z = y
e:
	af = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if af == 0 {
		goto f
	}
	A = 203642
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21885(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203644
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203646
	f = Fn3580(m, e, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203648
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)+16))
	if am&-2 == 872 {
		C = f
		goto i
	}
	B = Fn25607(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if B == 0 {
		goto a
	}
	C = B
i:
	ao = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if D < 2 {
		K = D
		goto j
	}
	g = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203650
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		goto a
	}
	h = Fn3580(m, r, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203652
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+16))
	if as&-2 == 872 {
		F = h
		goto l
	}
	E = Fn25607(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if E == 0 {
		goto a
	}
	F = E
l:
	au = *(*int32)(unsafe.Add(a, uint32(F)+20))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if au <= av {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203654
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if s == 0 {
		goto a
	}
	i = Fn3580(m, s, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203656
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+16))
	if az&-2 == 872 {
		H = i
		goto n
	}
	G = Fn25607(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if G == 0 {
		goto a
	}
	H = G
n:
	aB = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aB
m:
	I = g + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if I < J {
		g = I
		goto k
	}
	K = J
j:
	if K < 1 {
		goto o
	}
	c = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203658
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if t == 0 {
		goto a
	}
	j = Fn3580(m, t, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD+aE<<3)+16))
	if aF&-2 == 872 {
		N = j
		goto q
	}
	L = Fn25607(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if L == 0 {
		goto a
	}
	N = L
q:
	u = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u == aH {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203662
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == 0 {
		goto a
	}
	k = Fn3580(m, v, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203665
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<3)+16))
	if aL&-2 == 872 {
		P = k
		goto r
	}
	O = Fn25607(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if O == 0 {
		goto a
	}
	P = O
r:
	aN = Fn3580(m, P, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203667
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if w == 0 {
		goto a
	}
	l = Fn3580(m, w, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203670
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR<<3)+16))
	if aS&-2 == 872 {
		R = l
		goto s
	}
	Q = Fn25607(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if Q == 0 {
		goto a
	}
	R = Q
s:
	n = Fn3580(m, R, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203672
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV+aW<<3)+16))
	if 4294967149 < uint32(aX+-8199) {
		T = n
		goto t
	}
	S = Fn25607(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if S == 0 {
		goto a
	}
	T = S
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if aZ == 11 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203674
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if x == 0 {
		goto a
	}
	o = Fn3580(m, x, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203675
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o != 0 {
		goto u
	}
	p = 0
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if a6 <= u {
		goto c
	}
	U = u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203677
	if p == 0 {
		goto a
	}
	a7 = Fn3486(m, p, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	V = U + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if V < a9 {
		U = V
		goto v
	}
c:
	W = c + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if W < ba {
		c = W
		goto p
	}
o:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = bb
	m.G0 = b + 32
	return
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
	return
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ag == 0 {
		goto h
	}
	A = 203643
	goto g
u:
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+a2<<3)+16))
	if a3&-2 == 872 {
		p = o
		goto d
	}
	a4 = Fn25607(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	p = a4
	goto d
}
func Fn22312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, b, K, r, L, e, N, O, s, t, P, f, Q, R, u int32
	var S, T, U, V, v, W, X, d, Y, h, Z, aa, w, ab, ac, ad int32
	var x, ae, i, g, af, j, ag, y, ah, ai, aj, c, ak, al, k, am int32
	var an, ao, ap, l, aq, ar, as, n, at, z, au, av, aw, o, ax, ay int32
	var az, aA, aB, aC int32
	var A int64
	var B, p, q float64
	var C, D, E, F, G, H float32
	I = 0
	J = m.G0
	b = J - 48
	m.G0 = b
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 845863744176133
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	r = *(*int32)(unsafe.Add(a, _consts[145]))
	if r&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = r | 1
	Fn22516(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196944
	e = Fn22911(m, 83494752)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196945
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196946
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O <= 1 {
		goto c
	}
	s = (l1 + 15) & -4
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	Fn22521(m, e, l0, t, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196948
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	f = Fn22911(m, 83494752)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R <= 2 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196950
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Fn22521(m, f, l0, u, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if T == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if U == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 196951
	V = *(*int32)(unsafe.Add(a, _consts[146]))
	v = Fn22523(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196952
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if l0 == 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if X == 0 {
		goto f
	}
	B = float64(0.75)
	i = v
	D = float32(-0.065)
	E = float32(-0.13)
	F = float32(0.45)
	p = B
	q = B
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196960
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	g = Fn22911(m, 83495008)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196961
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	j = Fn22911(m, 83496032)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196962
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn22524(m, j, y, p, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196963
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn22525(m, g, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196964
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn22526(m, g, 1, F)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196965
	c = Fn22911(m, 83493472)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196966
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn22288(m, c, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196967
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	k = Fn22911(m, 83490080)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196968
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	G = float32(0)
	Fn22236(m, k, 0, E, G, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196969
	Fn22522(m, c, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196970
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn22522(m, c, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 196971
	l = Fn22911(m, 83490080)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	H = float32(0)
	Fn22236(m, l, 0, D, H, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196973
	Fn22522(m, c, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 196974
	n = Fn22911(m, 83496032)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196975
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	Fn22524(m, n, z, p, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196976
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn22522(m, c, n)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aw
		m.G0 = b + 48
		return c
	}
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 196977
	o = Fn22911(m, 83492960)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196978
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	ay = *(*int32)(unsafe.Add(a, _consts[147]))
	Fn1605(m, o, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196979
	Fn22925(m, o)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 196953
	d = Fn22911(m, 83495008)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196954
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = Fn22911(m, 83496032)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196955
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	aa = *(*int32)(unsafe.Add(a, _consts[148]))
	w = Fn22523(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196956
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	Fn22524(m, h, w, float64(1.25), float64(0.65))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196957
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn22525(m, d, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 196959
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	if d == x {
		goto b
	}
	Fn22526(m, d, 1, float32(0.4))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = float32(-0.24)
	i = d
	D = C
	E = C
	F = float32(0.75)
	p = float64(0.6)
	q = float64(0.5)
	goto g
}
func Fn22832(m *base.Module, l0 int32, l1 int32, l2 float32) int32 {
	a := m.M
	var Q, R, b, S, p, T, U, V, f, d, W, h, X, q, Y, Z int32
	var e, aa, i, ab, ac, g, ad, c, ae, af, ag, ah, j, ai, aj, r int32
	var ak, al, k, am, s, an, t, ao, ap, u, l, aq, ar, v, as, at int32
	var au, n, av, aw, w, ax, ay, az, x, y, aA, aB int32
	var z int64
	var A, B, aC, C, aD, D, E, F, G, H, I, o, J, aE, K, L float32
	var N, O, P float32
	_ = Q
	Q = 0
	R = m.G0
	b = R - 32
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 910103570022404
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	p = *(*int32)(unsafe.Add(a, _consts[149]))
	if p&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = p | 1
	Fn22831(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	if l0 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211902
	U = *(*int32)(unsafe.Add(a, _consts[150]))
	f = U
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	d = Fn22729(m, f, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211905
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	A = *(*float32)(unsafe.Add(a, uint32(d)+28))
	B = *(*float32)(unsafe.Add(a, uint32(d)+20))
	if base.F32_le(l2, B) != 0 {
		goto g
	}
	aC = *(*float32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211906
	h = Fn22911(m, 83495264)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211907
	q = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Y = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn22542(m, h, q, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 211908
	e = Fn22667(m, h, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211909
	i = Fn22911(m, 83490080)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211910
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = float32(0)
	Fn22236(m, i, 5, float32(-4), C, C)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211911
	g = Fn22237(m, i, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211912
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211913
	if g == 0 {
		goto b
	}
	aD = *(*float32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211914
	D = *(*float32)(unsafe.Add(a, uint32(g)+20))
	c = Fn22911(m, 83472760)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211915
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21896(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = float32(0)
	F = base.F32_sub(l2, base.F32_add(B, D))
	G = base.F32_add(aD, D)
	H = base.F32_sub(F, G)
	if base.F32_gt(H, E) == 0 {
		J = E
		goto h
	}
	I = float32(0)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211916
	Fn21864(m, c, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211917
	Fn21864(m, c, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = base.F32_add(G, I)
	if base.F32_lt(o, H) != 0 {
		I = o
		goto i
	}
	J = o
h:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 211918
	aE = *(*float32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn22911(m, 83490080)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211919
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	K = base.F32_div(base.F32_sub(F, J), aE)
	L = base.F32_mul(K, float32(-2))
	N = float32(0)
	Fn22236(m, j, 5, L, N, N)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211920
	r = Fn22237(m, j, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211921
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	Fn21864(m, c, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 211922
	k = Fn22911(m, 83496032)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211923
	s = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	Fn22524(m, k, s, base.F64_promote_f32(K), float64(1))
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211924
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	t = Fn22642(m, k, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211925
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn21864(m, c, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if l0 == u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211926
	l = Fn22911(m, 83490080)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211927
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	O = float32(0)
	Fn22236(m, l, 5, float32(-3.5), O, O)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211928
	v = Fn22237(m, l, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211929
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	Fn21931(m, c, 0, v)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 211930
	Fn21931(m, c, 0, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 211936
	if c == x {
		goto b
	}
	*(*float32)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*float32)(unsafe.Add(a, uint32(c)+28)) = base.F32_mul(A, float32(0.5))
	y = c
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aA
	m.G0 = b + 32
	return y
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211904
	V = *(*int32)(unsafe.Add(a, _consts[152]))
	f = V
	goto f
b:
	Fn22909(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*float32)(unsafe.Add(a, uint32(d)+28)) = base.F32_mul(A, float32(0.5))
	y = d
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211931
	n = Fn22911(m, 83490080)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211932
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	P = float32(0)
	Fn22236(m, n, 5, base.F32_add(L, float32(-2)), P, P)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211933
	w = Fn22237(m, n, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 211934
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn21864(m, c, w)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 211935
	Fn21864(m, c, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, W, X, Y, b, Z, i, aa, j, ab, c, ac, k, E, ad, e int32
	var ae, af, f, ag, ah, ai, aj, ak, F, al, G, am, l, an, n, ao int32
	var H, I, o, p, q, ap, J, K, r, s, aq, t, L, ar, g, as int32
	var at, h, au, av, aw, ax, ay, N, az, O, aA, aB, aC, aD, aE, P int32
	var u, aF, Q, R, v, aG, aH, w, aI, x, y, z, A, aJ, aK, aL int32
	var aM, B, aN, S, aO, aP, T, C, aQ, D, aR, aS, aT, aU, U, aV int32
	var d, aW, aX, aY int32
	_, _, _, _ = ah, aj, av, ax
	V = l2
	W = l3
	X = 0
	Y = m.G0
	b = Y - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 114628382162947
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == X {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn1702(m, i, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26690
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	E = Fn1744(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26691
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	e = Fn22911(m, 82569200)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26692
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26693
	f = Fn1572(m, e, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26694
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26695
	ah = Fn1586(m, f, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26696
	aj = Fn1586(m, f, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26697
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	F = Fn1573(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26699
	if k == G {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = Fn1955(m, k, F, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	n = 1
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = n + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26701
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == I {
		goto b
	}
	p = l1 - aa
	q = Fn1709(m, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q <= J {
		goto g
	}
	K = J
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26703
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if r == 0 {
		goto b
	}
	s = Fn1702(m, r, K)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if s == 10 {
		goto i
	}
	if s == 92 {
		goto j
	}
	if s != c {
		goto k
	}
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26704
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	L = Fn1744(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26705
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	g = Fn22911(m, 82569200)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26706
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1584(m, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26707
	h = Fn1572(m, g, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26709
	av = Fn1586(m, h, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26710
	ax = Fn1586(m, h, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26711
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	N = Fn1573(m, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26713
	if t == O {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = Fn1955(m, t, N, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto c
	}
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = aD + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	z = y
m:
	if z < q {
		K = z
		goto h
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26719
	A = Fn22911(m, 83700952)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26720
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	aK = *(*int32)(unsafe.Add(a, _consts[153]))
	Fn24404(m, A, aK, j, p)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26721
	Fn22925(m, A)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	U = Fn1706(m, C, l1, T)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	d = Fn22911(m, 83711624)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26727
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn24396(m, l0, 4, U, j, p, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aY
	m.G0 = b + 32
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26714
	D = Fn22911(m, 83700952)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26715
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	aS = *(*int32)(unsafe.Add(a, _consts[153]))
	Fn24404(m, D, aS, j, p)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26716
	Fn22925(m, D)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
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
a:
	return
e:
	n = 3
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26723
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	if B == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = Fn1706(m, B, H, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = aP + n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26725
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if C != 0 {
		goto n
	}
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = Q + 1
	if q <= R {
		x = Q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26718
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if v == 0 {
		goto b
	}
	aG = Fn1702(m, v, R)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aG != 10 {
		x = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 2
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aI + 1
	x = w
d:
	y = x + 2
	goto l
i:
	if l == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = 1
	u = aE + P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aF + P
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	z = u
	goto m
}
