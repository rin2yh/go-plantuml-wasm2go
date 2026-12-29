package p115

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p114"
	"math"
	"unsafe"
)

func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, x, b, y, z, A, B, f, C, g, D, h, E, i, F, c int32
	var j, G, H, d, I, k, l, J, K, n, o, L, N, e, O, p int32
	var q, P, Q, r, s, R, S, T, t, U, V, W, u, v, X, Y int32
	_ = T
	w = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	base.MemoryFill(m, b+28, w, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110994
	A = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if A&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110995
	f = Fn24802(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110996
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn24803(m, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110997
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	h = Fn536(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110998
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = Fn537(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	c = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110999
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111000
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	G = Fn533(m, l0, c, h, i, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111001
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = Fn527(m, l0, c, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111002
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111003
	l = Fn1379(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111004
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	Fn534(m, l0, k, l, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111005
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	o = Fn1377(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111006
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	Fn534(m, l0, n, o, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111007
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	e = Fn527(m, l0, c, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111008
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111009
	q = Fn1378(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111010
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	Fn534(m, l0, p, q, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111011
	r = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	s = Fn1376(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111012
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	Fn534(m, l0, r, s, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111013
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	T = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 475787887116288
	U = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if U&1 != 0 {
		u = t
		goto f
	}
	Fn25031(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	u = W
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if v != 0 {
		c = v
		goto e
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 80
	return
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
func Fn891(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, z, A, B, f, C, g, D, E, h, F, G, o, i int32
	var H, I, p, j, J, K, k, L, N, l, O, P, q, n, Q, R int32
	var r, S, s, T, U, V, t, e, u, v, w, c, W, X int32
	var Y, d float64
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 144797
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	A = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if A&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144798
	f = Fn24951(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144799
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn24957(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144800
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if E != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn24949(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144802
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if G == 0 {
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144803
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	i = Fn24957(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144804
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if I&8 != 0 {
		c = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144805
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	j = Fn24949(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144806
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+36)))
	if K&8 != 0 {
		c = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn24957(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144808
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144809
	N = *(*int32)(unsafe.Add(a, uint32(k)+36))
	l = Fn24949(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if N != P {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144811
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	n = Fn24957(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+36)))
	if R&5 != 0 {
		c = q
		goto c
	}
d:
	if f != 0 {
		goto g
	}
	c = 18
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return c
a:
	return 0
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144813
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = Fn537(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	s = Fn554(m, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144815
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	U = Fn24847(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	e = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if U == t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144816
	if e == 0 {
		goto b
	}
	u = 24
i:
	Y = *(*float64)(unsafe.Add(a, uint32(e+u)))
	d = base.F64_add(Y, float64(18))
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto j
	}
	c = base.I32_trunc_sat_f64_s(d)
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 144817
	if e == 0 {
		goto b
	}
	u = 16
	goto i
j:
	if base.F64_gt(d, float64(0)) != 0 {
		goto k
	}
	v = -2147483648
l:
	if base.F64_ne(d, d) != 0 {
		goto m
	}
	w = v
n:
	c = w
	goto c
k:
	v = 2147483647
	goto l
m:
	w = 0
	goto n
}
func Fn955(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, A, B, C, D, i, j, E, d, F, G, H, I int32
	var J, K, k, L, p, N, O, q, P, c, Q, R, S, r, T, e int32
	var s, U, f, g, V, W, X, Y, Z, aa, t, ab, l, ac, n, h int32
	var ad, ae, af, ag, ah, ai, o, u, aj, v, ak, al, am int32
	var w int64
	_ = x
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 623955668893700
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if A&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145277
	C = Fn24857(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 1 {
		goto f
	}
	i = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145278
	j = Fn24821(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145280
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	d = Fn24729(m, j, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145282
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d != 0 {
		goto h
	}
	k = 0
d:
	Fn955(m, l0, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145277
	p = i + 1
	N = Fn24857(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p <= N {
		i = p
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145283
	q = Fn626(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q == 0 {
		goto i
	}
	c = q
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145284
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Q = Fn24880(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145285
	Fn24881(m, c, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145286
	r = Fn526(m, l0, l1, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if r == 0 {
		goto l
	}
	e = r
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145287
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	s = Fn24961(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	f = s
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145288
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn537(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145289
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	W = Fn24908(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145290
	Y = Fn24880(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145291
	Fn24881(m, g, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145292
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn537(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145293
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	l = Fn24916(m, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145294
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145296
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	h = Fn24729(m, n, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145297
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+16))
	if uint32(ag+-5335) < 2 {
		o = h
		goto p
	}
	ah = Fn25607(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = ah
p:
	if o != 0 {
		f = o
		goto n
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145298
	u = Fn528(m, l0, l1, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if u != 0 {
		e = u
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145299
	v = Fn627(m, l0, l1, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if v != 0 {
		c = v
		goto j
	}
i:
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
h:
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-5331) < 2 {
		k = d
		goto d
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = J
	goto d
}
func Fn1100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, b, E, F, G, c, n, H, I, J, d, o, i, K, e int32
	var L, N, O, P, p, Q, q, R, r, S, j, T, f, U, V, W int32
	var X, s, Y, t, k, Z, g, aa, ab, ac, ad, u, ae, v, l, af int32
	var h, ag, ah, ai, aj, w, ak, x, al, y, z, A, am, an, B, ao int32
	var ap int32
	_ = C
	C = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 139445
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if F&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139446
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139447
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = Fn24853(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139448
	I = Fn24849(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= n {
		B = 0
		goto d
	}
	d = n
	o = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139449
	i = Fn24864(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	e = Fn24721(m, i, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139453
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if P&-2 == 5442 {
		q = e
		goto f
	}
	p = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	q = p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if R != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139454
	r = Fn1121(m, l0, c, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139455
	j = Fn24864(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	f = Fn24721(m, j, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139459
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if X&-2 == 5442 {
		t = f
		goto h
	}
	s = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	t = s
h:
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139460
	k = Fn24864(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139462
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	g = Fn24721(m, k, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139464
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+16))
	if ad&-2 == 5442 {
		v = g
		goto i
	}
	u = Fn25607(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	v = u
i:
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = 1
	y = r
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139448
	z = y + o
	A = d + 1
	am = Fn24849(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if A < am {
		d = A
		o = z
		goto e
	}
	B = z
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ao
	m.G0 = b + 32
	return B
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139465
	l = Fn24864(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139467
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	h = Fn24721(m, l, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139469
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+16))
	if aj&-2 == 5442 {
		x = h
		goto k
	}
	w = Fn25607(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	x = w
k:
	al = *(*int32)(unsafe.Add(a, uint32(x)+72))
	y = al
	goto j
}
func Fn1367(m *base.Module, l0 int32) {
	a := m.M
	var k, l, b, n, o, p, q, r, s, f, t, u, v, w, x, c int32
	var y, z, A, h, B, C, i, D, E, F, G, H, I, d, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, j, X, e, Y, Z int32
	var aa, g, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	_, _, _, _, _ = k, L, O, ac, ae
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110897
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	Fn1335(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110898
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l0
	f = Fn22911(m, 82551888)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110899
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110900
	c = Fn22911(m, 82544760)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110901
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 518174919360512
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	h = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	i = 2048
	D = base.I32_div_s(c-C, i)
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	H = base.I32_div_s(l0-G, i)
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110902
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	d = Fn22911(m, 82569200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110903
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110904
	L = Fn1586(m, d, 71)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110905
	O = Fn1626(m, d, I)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110906
	Q = Fn1573(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	V = base.I32_div_s(l0-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = Q
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = W + 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110907
	j = Fn1583(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110908
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	e = Fn22911(m, 82569200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110909
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110910
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	g = Fn1572(m, e, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110912
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	ac = Fn1572(m, g, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110913
	ae = Fn1573(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 110914
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if ag&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
}
func Fn2190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, I, b, J, h, K, i, e, u, L, N, O, P, Q, R, S int32
	var T, v, U, V, f, w, j, k, W, l, x, y, z, g, n, X int32
	var c, A, Y, Z, d, aa, B, o, p, q, C, ab, r, ac, ad, ae int32
	var af, ag, ah, D, E, F, G, s, ai, aj, ak, al, am, an, t, ao int32
	var ap, aq int32
	H = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 1786706395138
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if h == H {
		goto c
	}
	K = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == K {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	f = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 419
	w = 0
	j = 1
	k = Fn1730(m, l0, l1, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k < 0 {
		c = j
		goto b
	}
	if f <= k {
		c = j
		goto b
	}
	if l2 < 1 {
		goto i
	}
	l = l2
j:
	if uint32(l) < 2 {
		c = j
		goto b
	}
	x = k
	y = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 420
	z = 1
	g = y + z
	n = Fn1730(m, l0, l1, x+z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n < 0 {
		c = g
		goto b
	}
	if f <= n {
		c = g
		goto b
	}
	if uint32(g) < uint32(l) {
		x = n
		y = g
		goto k
	}
	c = g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 421
	A = c + -1
	Y = Fn25510(m, 82575928)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Fn22907(m, Y, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if uint32(c) < 2 {
		G = w
		goto l
	}
	B = 0
	o = (d + 15) & -4
	p = B
	q = B
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 422
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	C = Fn1730(m, l0, l1, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 423
	r = Fn1706(m, l0, p, C)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 424
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 425
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad <= q {
		goto e
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = base.I32_div_s(d-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	D = 1
	E = C + D
	F = q + D
	if A != F {
		o = o + 4
		p = E
		q = F
		goto m
	}
	G = E
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 426
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	s = Fn1706(m, l0, G, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 427
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 428
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj < c {
		goto e
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	an = base.I32_div_s(d-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4+A<<2))) = s
	t = d
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ao
	m.G0 = b + 48
	return t
e:
	Fn22930(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 429
	S = Fn25510(m, 82575928)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = Fn22907(m, S, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32((v+15)&-4))) = V
	t = v
	goto f
h:
	e = i
n:
	if e < 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 417
	u = e + -1
	L = Fn1702(m, l0, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == l1 {
		e = u
		goto n
	}
	f = e
	goto d
o:
	if e != 0 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 418
	O = Fn25510(m, 82575928)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn22907(m, O, 0)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		t = Q
		goto f
	}
a:
	return 0
i:
	l = 2147483647
	goto j
}
func Fn2542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, z, A, B, p, C, D, q, r, s, g, E, t, F int32
	var G, d, h, H, I, J, K, L, e, u, N, O, i, j, P, Q int32
	var R, k, S, l, c, T, U, V, W, n, o, X, v, Y, Z, aa int32
	var w, ab, ac int32
	var ad, f float32
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16322
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if l1 == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A == B {
		goto e
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16325
	ad = *(*float32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = base.F32_mul(ad, base.F32_convert_i32_s(C-D))
	if base.F32_lt(base.F32_abs(f), float32(2.1474836e+09)) == p {
		goto f
	}
	s = base.I32_trunc_sat_f32_s(f)
g:
	g = Fn2473(m, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16326
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = Fn2540(m, l0, l1, g, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	if t == G {
		i = g
		goto h
	}
	d = t
	h = g
i:
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == H {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16327
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16328
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if I&254 != 2 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16329
	Fn2535(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16326
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = Fn2540(m, l0, l1, e, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	if u != O {
		d = u
		h = e
		goto i
	}
	i = e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16331
	j = Fn2540(m, l0, l1, i, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16333
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Q&254 != 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16334
	Fn2535(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16335
	k = Fn2544(m, l0, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16336
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	l = k
	c = i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16337
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16338
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if U != 1 {
		n = c
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16339
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	V = Fn2543(m, b, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = V
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16335
	o = Fn2544(m, l0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16336
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o != 0 {
		l = o
		c = n
		goto l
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
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return w
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16342
	Z = Fn2473(m, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = Z
	goto d
f:
	if base.F32_gt(f, float32(0)) != 0 {
		goto o
	}
	q = -2147483648
p:
	if base.F32_ne(f, f) != 0 {
		goto q
	}
	r = q
r:
	s = r
	goto g
o:
	q = 2147483647
	goto p
q:
	r = 0
	goto r
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16330
	K = Fn2543(m, b, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16340
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if c == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16341
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = c
	goto d
}
func Fn2794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, E, b, F, c, G, H, I, J, K, o, p, L, N, j, O int32
	var q, P, Q, R, S, d, r, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, s, ad, t, u, k, ae, v, w, x, af, e, y, f, ag, z int32
	var A, g, l, B, h, ah, C, D, i, ai, aj, ak, al, am, an int32
	n = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 42150
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == n {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = base.I32_div_s(l1-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = K
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42151
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42152
	L = Fn25510(m, 82617128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = Fn22907(m, L, p+1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = base.I32_div_s(l1-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42153
	Fn1608(m, c, q, j, 1, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42154
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	r = Fn22911(m, 82617200)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42156
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U <= 0 {
		goto d
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = base.I32_div_s(d-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 0 {
		t = s
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = ad
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = u
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(base.B2i32(k < u))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if ae == k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42159
	v = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w < v {
		goto h
	}
	x = w
i:
	e = x
j:
	y = 0
	if y < e {
		goto k
	}
	f = y
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f <= ag {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = 0
	if A < z {
		goto n
	}
	g = A
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g
	if e <= g {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = 0
	if B < l {
		goto q
	}
	h = B
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h <= ah {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h
s:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = 0
	if D < C {
		goto t
	}
	i = D
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = i
	if l <= i {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = i
v:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = al
	m.G0 = b + 32
	return
d:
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
c:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = base.I32_div_s(l1-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = o
	goto e
a:
	return
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = af
	goto j
h:
	x = v
	goto i
k:
	f = e
	goto l
n:
	g = z
	goto o
q:
	h = l
	goto r
t:
	i = C
	goto u
}
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, b, C, j, D, E, k, f, F, l, G, H, I, J, K int32
	var n, d, L, N, o, p, q, r, s, t, g, u, v, e, w, x int32
	var O, P, Q, R, S, T, U, y, V, W, X, Y, h, Z, aa, ab int32
	var z, ac, ad, ae, af, i, ag, ah, ai, aj, ak, al, c, am, an int32
	var ao int64
	_, _, _, _, _, _, _, _, _, _ = A, H, O, Q, T, V, X, aa, ac, ae
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55838
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	if j&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = j | 1
	Fn2850(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55839
	E = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if l1 == E {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55840
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = Fn3175(m, l1, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55841
	if l2 == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55842
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	H = Fn1723(m, l2, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	if J == K {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55843
	n = 1
	d = Fn2107(m, ao)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		c = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55844
	N = base.I32_div_s(d, int32(3600))
	o = base.I32_rem_s(N, int32(100))
	p = o >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55845
	q = 60
	r = base.I32_div_s(d, q)
	s = base.I32_rem_s(r, q)
	t = s >> 31
	g = s ^ t - t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55846
	u = d - r*60
	v = u >> 31
	e = u ^ v - v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55847
	if d < 0 {
		goto f
	}
	w = 9016
g:
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	O = Fn1723(m, l2, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55848
	Q = Fn1626(m, l2, o^p-p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < g {
		goto h
	}
	if e < 1 {
		c = n
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55849
	S = *(*int32)(unsafe.Add(a, _consts[15]))
	T = Fn1723(m, l2, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55850
	y = base.I32_div_s(g, int32(10))
	V = Fn1586(m, l2, (y+48)&65535)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55851
	X = Fn1586(m, l2, g-y*10+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = 1
	if e < h {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55852
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	aa = Fn1723(m, l2, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55853
	z = base.I32_div_u_s(e, int32(10))
	ac = Fn1586(m, l2, (z+48)&65535)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55854
	ae = Fn1586(m, l2, e-z*10|48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = h
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 32
	return c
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55855
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn22911(m, 82633568)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55856
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn3129(m, i, ah, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55857
	ak = Fn3185(m, i, l1, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = ak
	goto b
f:
	w = 3400
	goto g
}
func Fn3423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, ag, b, ah, z, ai, aj, ak, A, al, am, B, n, an, C, e int32
	var f, g, ao, ap, c, D, E, F, o, aq, G, H, I, p, q, r int32
	var J, K, L, h, N, O, ar, as, i, j, at, au, d, P, Q, R int32
	var s, av, S, T, U, t, u, v, V, W, X, k, Y, Z, aw, ax int32
	var aa, ab, ay, az, aA, w, aB, aC, aD, ac, x, aE, aF, aG, aH, y int32
	var aI, ad, ae, aJ, aK, l, aL, aM int32
	var aN, aO, aP, aQ int64
	_, _, _ = af, ao, at
	af = 0
	ag = m.G0
	b = ag - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if l0 == l1 {
		l = 1
		goto c
	}
	z = 0
	if l1 == z {
		l = z
		goto c
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = aj + ak<<3
	al = *(*int32)(unsafe.Add(a, uint32(A)+16))
	switch al&-2 + -4082 {
	case 0:
		goto g
	default:
		l = ai
	case 2:
		goto h
	}
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aL
	m.G0 = b + 48
	return l
f:
	Fn22909(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = 0
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 193421
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 830453401518081
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	if w == aA {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	aB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193422
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if aC&1 != 0 {
		goto i
	}
	Fn2865(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193423
	ac = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	x = Fn3421(m, l0, ac)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 193424
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aF+aG<<3)+16))
	if aH&-2 != 4082 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193425
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	ad = l1
k:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193427
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	if x == 0 {
		goto f
	}
	aJ = Fn3042(m, x, ae)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		l = 1
		goto c
	}
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 193414
	am = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if am&-2 != 4084 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193415
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	e = l1
	f = B
m:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193416
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	ao = 0
	ap = m.G0
	c = ap - 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	if f != g {
		goto n
	}
	h = 1
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	if h == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193417
	ar = Fn3425(m, O, N)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193418
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	at = 0
	au = m.G0
	d = au - 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	if j != i {
		goto o
	}
	k = 1
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193419
	Y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aw = Fn3425(m, Z, Y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193420
	aa = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	ay = Fn3425(m, ab, aa)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	l = 1
	goto c
l:
	n = Fn25607(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193415
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if n == 0 {
		goto f
	}
	e = n
	f = C
	goto m
a:
	return 0
n:
	E = 0
	if f == E {
		h = E
		goto d
	}
	F = 0
	if g == F {
		h = F
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o != aq {
		h = 0
		goto d
	}
	G = 1
	if o < G {
		h = G
		goto d
	}
	H = 19
	I = -8
	p = (g + H) & I
	q = (f + H) & I
	r = 0
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 899
	aN = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 900
	aO = *(*int64)(unsafe.Add(a, uint32(p)))
	if aN != aO {
		L = r
		goto q
	}
	J = 8
	K = r + 1
	if o != K {
		p = p + J
		q = q + J
		r = K
		goto p
	}
	L = -1
q:
	h = int32(uint32(L) >> 31)
	goto d
o:
	Q = 0
	if j == Q {
		k = Q
		goto e
	}
	R = 0
	if i == R {
		k = R
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s != av {
		k = 0
		goto e
	}
	S = 1
	if s < S {
		k = S
		goto e
	}
	T = 19
	U = -8
	t = (i + T) & U
	u = (j + T) & U
	v = 0
r:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 899
	aP = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 900
	aQ = *(*int64)(unsafe.Add(a, uint32(t)))
	if aP != aQ {
		X = v
		goto s
	}
	V = 8
	W = v + 1
	if s != W {
		t = t + V
		u = u + V
		v = W
		goto r
	}
	X = -1
s:
	k = int32(uint32(X) >> 31)
	goto e
j:
	y = Fn25607(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 193425
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if y == 0 {
		goto f
	}
	ad = y
	goto k
}
func Fn5070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, v, b, w, x, g, y, z, c, A, B, C, h, D, o, E int32
	var F, G, H, I, i, d, J, K, e, L, N, O, P, Q, p, R int32
	var q, f, S, T, U, j, V, W, X, Y, r, Z, s, aa, ab, ac int32
	var ad, ae, t, k, af, ag, ah, ai, aj, ak, l, al int32
	var u int64
	_ = ab
	n = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37830071943173
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	if l0 == n {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x < 2 {
		l = n
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8809
	g = Fn22911(m, 82646704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8810
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn3419(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn3477(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8813
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8814
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(B < C) == 0 {
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8817
	h = Fn3478(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8818
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	o = 0
	if h == o {
		i = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-971) < 154 {
		i = h
		goto e
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8819
	d = Fn22911(m, 82646704)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8820
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn3419(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == l1 {
		goto h
	}
	e = i
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	L = Fn5080(m, e, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8823
	if e == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+112))
	p = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if p != l1 {
		e = p
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8825
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if d == q {
		goto b
	}
	f = Fn3477(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8827
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(T < U) == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8828
	j = Fn3478(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8830
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if 4294967293 < uint32(Y+-2871) {
		s = j
		goto l
	}
	r = Fn25607(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	s = r
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s)+13)))
	if aa != 0 {
		goto f
	}
	goto j
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = b + 48
	return l
f:
	l = 0
	goto c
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
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8815
	t = 0
	k = Fn5081(m, g, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if k == 0 {
		l = t
		goto c
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = base.I32_div_s(k-ai, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ah+aj))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	l = k
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ab = Fn3413(m, g, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8814
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ad < ae {
		goto g
	}
	goto d
	goto d
}
func Fn5242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, u, b, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, l, K, g, c, L, N, O, P, Q, R, S, n, T int32
	var o, U, f, d, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var p, ah, h, ai, aj, ak, q, al, am, an, ao, r, ap, s, e, t int32
	var aq, ar, as, at, au, av, aw, i, ax int32
	j = l1
	k = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9105
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if l0 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9106
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	w = Fn1944(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn25522(m, 82713672)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if w == y {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9107
	A = Fn1944(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn25522(m, 82713928)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if A != C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9109
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if 4294967291 < uint32(G+-1027) {
		g = l0
		goto d
	}
h:
	l = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	g = l
d:
	c = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if j == 0 {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9113
	L = Fn1944(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn25522(m, 82689680)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if L == O {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9117
	V = Fn1944(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn25522(m, 82713160)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if V == X {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9118
	Z = Fn1944(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn25522(m, 82690712)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if Z != ab {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9120
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+16))
	if uint32(ag+-1131) < 2 {
		h = d
		goto l
	}
	p = Fn25607(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	h = p
l:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if ai != 0 {
		i = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9121
	aj = Fn22911(m, 82733112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
	t = h + 36
m:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4294967297
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = base.I32_div_s(e-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	i = e
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ax
	m.G0 = b + 32
	return i
c:
	i = 0
	goto f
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9111
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if 4294967293 < uint32(J+-1021) {
		g = l0
		goto d
	}
	goto h
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	d = f
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9115
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if uint32(S+-1133) < 2 {
		o = c
		goto n
	}
	n = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
n:
	U = *(*int32)(unsafe.Add(a, uint32(o)+32))
	f = U
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9123
	q = Fn22911(m, 82733112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9125
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+an<<3)+16))
	if 4294967293 < uint32(ao+-1131) {
		s = d
		goto o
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
	s = r
o:
	e = q
	t = s + 28
	goto m
}
func Fn5758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, R, B, S, T, C, e, D, s, E, f, U, V, g int32
	var t, h, c, W, i, F, u, G, H, v, w, j, X, Y, I, k int32
	var x, l, Z, aa, d, J, y, n, K, L, o, ab, N, ac, p, ad int32
	var ae, q, r, af, ag, z, A, ah, ai, O, aj, ak int32
	P = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12457
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	if B&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = B | 1
	Fn5513(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
f:
	if l0 == 0 {
		goto g
	}
	T = base.I32_rem_s(l0, int32(10))
	if l1 < 1 {
		goto c
	}
	if T != 0 {
		goto c
	}
	C = l0
	e = l1
h:
	D = base.B2i32(1 < uint32(e))
	s = e + -1
	E = 10
	f = base.I32_div_s(C, E)
	U = base.I32_rem_s(f, E)
	if uint32(e) < 2 {
		g = f
		t = D
		h = s
		goto d
	}
	if U == 0 {
		C = f
		e = s
		goto h
	}
	g = f
	t = D
	h = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12458
	c = Fn22907(m, 82491784, 20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= h {
		goto i
	}
	k = g
	x = i
j:
	if t == 0 {
		d = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12460
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = x + -1
	if l < 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z <= l {
		goto a
	}
	aa = 46
	*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+l<<1))) = uint16(aa)
	d = l
k:
	if k == 0 {
		goto l
	}
	if k < 1 {
		q = d
		goto e
	}
	J = -2
	y = d<<1 + (c+13)&J + J
	n = k
	K = d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	L = base.I32_div_u_s(n, int32(10))
	o = K + -1
	if o < 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab <= o {
		goto a
	}
	N = 10
	ac = n - L*N | 48
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ac)
	if base.B2i32(uint32(n) < uint32(N)) == 0 {
		y = y + -2
		n = L
		K = o
		goto m
	}
	q = o
e:
	if l2 == 0 {
		z = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12463
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = q + -1
	if r < 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af <= r {
		goto a
	}
	ag = 45
	*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+r<<1))) = uint16(ag)
	z = r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12464
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	A = Fn22911(m, 82575928)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12465
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	Fn1587(m, A, c, z, i-z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	O = A
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	m.G0 = b + 32
	return O
b:
	return 0
a:
	Fn22930(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = l0
	t = base.B2i32(0 < l1)
	h = l1
	goto d
g:
	V = *(*int32)(unsafe.Add(a, _consts[20]))
	O = V
	goto o
i:
	F = -2
	u = g
	G = i
	H = h
	v = i<<1 + (c+13)&F + F
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12459
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = base.I32_div_s(u, int32(10))
	j = G + -1
	if j < 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X <= j {
		goto a
	}
	Y = u - w*10 + 48
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(Y)
	I = H + -1
	if I != 0 {
		u = w
		G = j
		H = I
		v = v + -2
		goto p
	}
	k = w
	x = j
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12462
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	p = d + -1
	if p < 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= p {
		goto a
	}
	ae = 48
	*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+p<<1))) = uint16(ae)
	q = p
	goto e
}
func Fn6078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, b, q, d, E, F, G, H, g, h, I, e, i, J, r int32
	var j, K, s, t, k, l, L, N, O, u, v, w, P, c, Q, n int32
	var R, x, S, T, U, V, f, y, o, W, X, Y, Z, aa, ab, ac int32
	var ad, z, ae, p, af, ag, ah, ai, aj, ak, A, al int32
	var B int64
	_ = F
	C = 0
	D = m.G0
	b = D - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if l1 == C {
		A = q
		goto e
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97120
	d = Fn6049(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97121
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	F = Fn4163(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97122
	H = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416435734052865
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	if h == H {
		goto c
	}
	I = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	e = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if e == I {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	r = 3
	j = *(*int32)(unsafe.Add(a, uint32(i+J<<(uint(r)%32))+16))
	if uint32(j+-5053) < uint32(r) {
		goto b
	}
	if uint32(j+-5058) < 4294967265 {
		goto b
	}
	if uint32(j+-5031) < 18 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97126
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 3
	t = K << (uint(s) % 32)
	k = *(*int32)(unsafe.Add(a, uint32(i+t)+16))
	if uint32(k+-5053) < uint32(s) {
		goto d
	}
	if uint32(k+-5058) < 4294967265 {
		goto d
	}
	if 17 < uint32(k+-5031) {
		u = t
		v = e
		w = i
		goto f
	}
d:
	l = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	u = N << 3
	v = l
	w = O
f:
	P = *(*int32)(unsafe.Add(a, uint32(w+u)+116))
	c = m.T0[P].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(n+R<<3)+16))
	if uint32(x+-5031) < 4294967294 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97127
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(n+S<<3)+16))
	if 4294967293 < uint32(T+-5031) {
		f = c
		goto h
	}
	U = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = U
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97128
	if d == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97129
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97131
	o = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	if o == 0 {
		goto c
	}
	W = Fn6079(m, o, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = base.I32_div_s(f-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = W
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn6050(m, l0, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = ak
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	m.G0 = b + 64
	return
c:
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
	return
g:
	if uint32(x+-5051) < 4294967294 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97133
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(n+ac<<3)+16))
	if 4294967293 < uint32(ad+-5051) {
		p = c
		goto i
	}
	z = Fn25607(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	p = z
i:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = base.I32_div_s(p-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = d
	goto b
}
func Fn6127(m *base.Module, l0 int32) {
	a := m.M
	var t, u, b, v, h, w, x, y, i, z, A, B, c, C, D, E int32
	var F, G, H, I, d, j, e, J, K, k, L, N, O, f, P, Q int32
	var R, l, S, T, U, g, V, W, X, Y, n, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, o, ai, aj, p, ak, al, am, q, r, an, ao, ap int32
	var s int64
	_, _ = t, am
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 321693050470404
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	h = *(*int32)(unsafe.Add(a, _consts[21]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = h | 1
	Fn6180(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74901
	x = Fn25522(m, 82784152)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = Fn1569(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74902
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	A = Fn25510(m, 83183456)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = Fn22907(m, A, 5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74903
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	D = Fn15630(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74904
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	e = Fn12282(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74905
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74906
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	f = Fn22911(m, 83202184)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74907
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn15622(m, f, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 0
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74908
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	g = Fn22911(m, 83202184)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74909
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	X = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn15624(m, g, 1, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = base.I32_div_s(c-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74910
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	ac = Fn15631(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = base.I32_div_s(c-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74911
	o = Fn15228(m, i, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74912
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if ak&1 != 0 {
		goto d
	}
	Fn9066(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 74913
	am = 0
	q = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Fn8737(m, l0, o, p, r, q)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = ao
		m.G0 = b + 32
		return
	}
a:
	return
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
}
func Fn6180(m *base.Module) {
	a := m.M
	var r, s, b, t, u, v, e, w, x, y, z, l, f, A, g, h int32
	var n, o, p, B, q, C, D, i, E, F, G, c, H, j, I, J int32
	var K, L, N, O, P, Q, d, k, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF int32
	_, _ = r, aE
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 75008
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = Fn25510(m, 82575928)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = Fn22907(m, u, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = z - 16
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	if l < 1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = (e + 15) & -4
	h = A
	n = l
c:
	o = 4
	p = h + o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	q = n + -1
	if q != 0 {
		g = g + o
		h = p
		n = q
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 75009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	C = Fn3469(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 75010
	i = Fn22911(m, 83201928)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 75011
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	F = Fn25510(m, 83183456)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = Fn22907(m, F, 7)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 75012
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	j = Fn22911(m, 83202184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 75013
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	J = *(*int32)(unsafe.Add(a, _consts[31]))
	K = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn15624(m, j, 1, J, K)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 75014
	k = Fn22911(m, 83202184)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 75015
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn15622(m, k, S)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 75016
	Y = Fn15626(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = base.I32_div_s(c-ac, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 75017
	ae = Fn18068(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = base.I32_div_s(c-ai, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ah+aj))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 75018
	ak = Fn15626(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = base.I32_div_s(c-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 75019
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if aq&1 != 0 {
		goto d
	}
	Fn20997(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[34]))
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = base.I32_div_s(c-av, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 75020
	ax = Fn15631(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = base.I32_div_s(c-aB, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aA+aC))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 75021
	Fn15239(m, i, c)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		aE = 0
		*(*int32)(unsafe.Add(a, _consts[27])) = i
		aF = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, _consts[0])) = aF
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn6184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, u, b, v, d, w, x, y, j, z, c, A, k, l, B, e int32
	var C, D, n, E, F, G, f, H, I, o, J, K, L, g, N, O int32
	var h, P, Q, R, p, S, T, U, V, W, X, q, Y, Z, aa, i int32
	var ab, ac, r, ad, ae, af, ag, ah int32
	var s int64
	t = 0
	u = m.G0
	b = u - 64
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25305947308037
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	d = Fn22911(m, 82773424)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5893
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	x = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if x&1 != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5894
	j = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn5500(m, d, l2, j, l3, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5895
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 82808024)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5896
	k = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = Fn5530(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5897
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	e = Fn22911(m, 82646704)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	Fn3419(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	f = Fn22911(m, 82646704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	Fn3419(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5901
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	g = Fn22911(m, 82646704)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5902
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	Fn3419(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	p = Fn6185(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5904
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 106054
	q = Fn9665(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 106055
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	Z = Fn6049(m, q)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		i = 0
		ab = *(*int32)(unsafe.Add(a, _consts[3]))
		ac = *(*int32)(unsafe.Add(a, _consts[4]))
		r = 2048
		ad = base.I32_div_s(c-ac, r)
		*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = Z
		ae = *(*int32)(unsafe.Add(a, _consts[3]))
		af = *(*int32)(unsafe.Add(a, _consts[4]))
		ag = base.I32_div_s(d-af, r)
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(i)
		*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(d)+80)) = c
		ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = ah
		m.G0 = b + 64
		return d
	}
a:
	return 0
}
func Fn6474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, r, b, s, t, u, v, w, x, c, y, j, z, d, A, g int32
	var k, B, C, D, e, E, F, l, G, H, I, J, K, n, h, L int32
	var f, N, O, P, Q, R, S, T, o, U, p, V, W, X, Y, Z int32
	var aa, ab int32
	var q int64
	_, _, _ = B, Q, S
	i = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 322719547654148
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l1 == i {
		c = i
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 1454 {
		c = l1
		goto c
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75141
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	j = Fn15667(m, l3, y, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75142
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75143
	d = Fn22911(m, 82787656)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75144
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75145
	k = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 677801673883648
	Fn6048(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	l = 2048
	G = base.I32_div_s(d-F, l)
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = base.I32_div_s(d-J, l)
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75146
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416435734052865
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	if h == e {
		goto b
	}
	L = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75148
	f = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == L {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+128))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75149
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 106054
	o = Fn9665(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 106055
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	p = Fn6049(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75150
	Fn6050(m, c, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75151
	Y = Fn8460(m)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aa
		m.G0 = b + 64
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
}
func Fn6499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, r, b, s, t, u, v, w, x, c, y, j, z, d, A, g int32
	var k, B, C, D, e, E, F, l, G, H, I, J, K, n, h, L int32
	var f, N, O, P, Q, R, S, T, o, U, p, V, W, X, Y, Z int32
	var aa, ab int32
	var q int64
	_, _, _ = B, Q, S
	i = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 322547748962308
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l1 == i {
		c = i
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 1454 {
		c = l1
		goto c
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75100
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75101
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	j = Fn15667(m, l3, y, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75102
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75103
	d = Fn22911(m, 82788240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75104
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75105
	k = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 677801673883648
	Fn6048(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	l = 2048
	G = base.I32_div_s(d-F, l)
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = base.I32_div_s(d-J, l)
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75106
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 416435734052865
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	if h == e {
		goto b
	}
	L = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75108
	f = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == L {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+128))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75109
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 106054
	o = Fn9665(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 106055
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	p = Fn6049(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 75110
	Fn6050(m, c, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 75111
	Y = Fn8460(m)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aa
		m.G0 = b + 64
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
}
func Fn6968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, b, C, n, h, D, i, o, p, E, j, F, q, G, e int32
	var H, I, J, r, k, K, L, c, s, t, N, O, P, f, Q, u int32
	var v, w, g, R, S, T, U, x, V, W, y, l, z, X, Y, Z int32
	var aa int32
	var d float64
	_ = T
	A = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101963
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	n = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	h = Fn6957(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101964
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101966
	o = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	if h == 0 {
		goto b
	}
	p = Fn17976(m, h, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101968
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[39]))
	q = Fn17676(m, j, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101969
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	e = Fn22911(m, 83042416)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101970
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	Fn12092(m, e, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != J {
		c = e
		goto c
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101972
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == r {
		goto b
	}
	K = Fn17999(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
c:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101973
	if c == s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101974
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	N = *(*int32)(unsafe.Add(a, _consts[41]))
	O = Fn1736(m, N, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101975
	f = Fn22911(m, 83042416)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101976
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if l1 == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto e
	}
	w = base.I32_trunc_sat_f64_s(d)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101977
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = Fn22911(m, 82569200)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101978
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	Fn1584(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101979
	T = Fn1626(m, g, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101980
	x = Fn1573(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101981
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	Fn12092(m, f, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	y = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101984
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if l == 0 {
		goto b
	}
	X = Fn12504(m, l, p, n, z, y)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = Z
		m.G0 = b + 48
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101982
	if l1 == 0 {
		goto b
	}
	y = c
	goto g
e:
	if base.F64_gt(d, float64(0)) != 0 {
		goto h
	}
	u = -2147483648
i:
	if base.F64_ne(d, d) != 0 {
		goto j
	}
	v = u
k:
	w = v
	goto f
h:
	u = 2147483647
	goto i
j:
	v = 0
	goto k
}
func Fn7298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, b, v, h, k, w, i, l, d, x, y, z, A, e, B int32
	var C, D, E, n, F, j, G, o, p, H, c, I, q, J, f, K int32
	var L, g, N, O, P, Q, R, S, T, U, V int32
	var r, W, X, Y, s, Z float64
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 875417414139907
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == t {
		goto b
	}
	k = Fn6602(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203826
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if i == 0 {
		goto b
	}
	d = Fn6602(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203828
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+224))
	e = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203830
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	n = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203831
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	j = Fn6906(m, k, l, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203832
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = Fn6598(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203834
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if j == 0 {
		goto b
	}
	c = Fn6901(m, j, o, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203835
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203836
	Fn6911(m, c, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203837
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203838
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if l3 == 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	if base.F64_eq(r, W) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203839
	X = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	Y = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	f = Fn22911(m, 83102656)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = base.F64_mul(base.F64_add(X, Y), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203841
	Fn6911(m, c, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203842
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn22911(m, 83102656)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203843
	Z = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203844
	Fn6911(m, c, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203845
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	Fn6911(m, c, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203846
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203847
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+120))
	m.T0[S].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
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
func Fn7318(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, u, v, w, c, x, h, y, z, A, B, d, C int32
	var i, D, E, F, G, j, H, I, J, K, e, L, k, N, O, P int32
	var Q, R, l, S, T, U, V, f, W, n, X, Y, Z, aa, ab, o int32
	var ac, ad, ae, af, g, ag, p, ah, ai, aj, ak, al, am int32
	var q int64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 870796029329412
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if l1 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202749
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+184))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202750
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = Fn7319(m, l0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202751
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+192))
	d = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202753
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+120))
	m.T0[F].(func(*base.Module, int32, int32))(m, d, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202754
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn7320(m, l0, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202755
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+192))
	e = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202757
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if e == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+120))
	m.T0[P].(func(*base.Module, int32, int32))(m, e, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202758
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	l = Fn7321(m, l0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202759
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+192))
	f = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l1, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202761
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if f == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+120))
	m.T0[Z].(func(*base.Module, int32, int32))(m, f, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ab == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202762
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	o = Fn7322(m, l0, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202763
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+192))
	g = m.T0[af].(func(*base.Module, int32, int32) int32)(m, l1, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 202765
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if g == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+120))
	m.T0[aj].(func(*base.Module, int32, int32))(m, g, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = b + 32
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
a:
	return
}
func Fn7765(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, y, b, s, t, k, u, c, z, A, l, f, B, C, v, g int32
	var D, h, E, F, n, o, w, e, G, x, i, H, I, J, j, K int32
	var L, p, q, d, N, O int32
	r = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if l0 == r {
		d = r
		goto c
	}
	t = -1
	if l0 < 32 {
		d = t
		goto c
	}
	if 4294967262 < uint32(l0+-160) {
		d = t
		goto c
	}
	k = 1
	if uint32(l0) < 127 {
		d = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147000
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	c = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == u {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147001
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= 0 {
		goto a
	}
	l = (c + 15) & -4
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147002
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147003
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B <= 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32((f+15)&-4)))
	if l0 < C {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147004
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	g = z + -1
	if g < v {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l+g<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147006
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E <= 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32((h+15)&-4)+4))
	if F < l0 {
		goto e
	}
	n = g
	o = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147007
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = o + n
	e = base.I32_div_s(w, int32(2))
	if w < -1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= e {
		goto a
	}
	x = l + e<<2
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147008
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147009
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if H <= 1 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32((i+15)&-4)+4))
	if I < l0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147010
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J <= e {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147011
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147012
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if K <= 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32((j+15)&-4)))
	if l0 < L {
		goto j
	}
	d = 0
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return d
a:
	Fn22930(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l0 < 4352 {
		d = k
		goto c
	}
	if uint32(l0) < 4448 {
		goto b
	}
	if uint32(l0+-9001) < 2 {
		goto b
	}
	if base.B2i32(l0 != 12351)&base.B2i32(uint32(l0+-11904) < 30288) != 0 {
		goto b
	}
	if uint32(l0+-44032) < 11172 {
		goto b
	}
	if uint32(l0+-63744) < 512 {
		goto b
	}
	if uint32(l0+-65040) < 10 {
		goto b
	}
	if uint32(l0+-65072) < 64 {
		goto b
	}
	if uint32(l0+-65280) < 97 {
		goto b
	}
	if uint32(l0+-65504) < 7 {
		goto b
	}
	if uint32(l0+-131072) < 65534 {
		goto b
	}
	if 65533 < uint32(l0+-196608) {
		d = k
		goto c
	}
b:
	d = 2
	goto c
g:
	if q <= p {
		n = p
		o = q
		goto h
	}
	goto e
i:
	p = n
	q = e + 1
	goto g
j:
	p = e + -1
	q = o
	goto g
f:
	return 0
}
func Fn7842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, b, y, h, i, z, c, j, A, k, l, B, n, o, C int32
	var D, p, d, E, F, q, e, G, H, r, s, t, f, I, J, u int32
	var K, g, L, v, N, O, P int32
	_ = w
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < 3 {
		goto h
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190916
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190917
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn7822(m, l1, 9552, 1, h+-2, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < 3 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190918
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190919
	Fn7822(m, l1, 9552, 1, j+-2, c+-1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 2 < k {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190925
	Fn7814(m, l1, 9556)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p < 2 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190926
	d = Fn7812(m, l1, p+-1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190928
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	Fn7814(m, d, 9559)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q < 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190929
	e = Fn7812(m, l1, 0, q+-1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190931
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	Fn7814(m, e, 9562)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r < 2 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190932
	t = -1
	f = Fn7812(m, l1, s+t, r+t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190934
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	Fn7814(m, f, 9565)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 2 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190935
	g = Fn7812(m, l1, u+-2, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190937
	if g == v {
		goto b
	}
	Fn7814(m, g, 9617)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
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
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190924
	if l1 == 0 {
		goto b
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190921
	Fn7845(m, l1, 9553, 1, l+-2, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n < 3 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o < 2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190923
	Fn7845(m, l1, 9553, 1, n+-2, o+-1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = k
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190920
	if l1 != 0 {
		l = c
		goto f
	}
	goto b
	goto b
}
func Fn7907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64, l6 float64, l7 float64, l8 float64) {
	a := m.M
	var x, y, b, h, z, n, c, A, i, o, B, C, D, p, E, j int32
	var q, F, G, H, I, d, J, r, K, L, N, e, O, s, P, Q int32
	var R, S, f, T, k, U, t, V, u, W, v, X, Y, Z, g, aa int32
	var w, ab, ac, ad, ae, af, l, ag int32
	_ = x
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if base.F64_le(l7, float64(0)) != 0 {
		l = h
		goto c
	}
	if base.F64_le(l8, float64(0)) != 0 {
		l = h
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 183551
	z = 0
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if l2 == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183552
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	c = Fn17681(m, l2, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183553
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183555
	o = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if c == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+100))
	p = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 183556
	if p != 0 {
		goto d
	}
	j = l4
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	q = Fn13684(m, l7, l8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183557
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183558
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+192))
	d = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183560
	if d == r {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+192))
	e = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 183561
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183562
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	s = Fn12321(m, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183564
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if e == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+192))
	f = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183565
	k = Fn12063(m, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183566
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	t = Fn12062(m, l6)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183568
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if k == 0 {
		goto b
	}
	u = Fn12026(m, k, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183570
	if f == v {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+192))
	g = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, f, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183572
	if g == w {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+120))
	m.T0[ad].(func(*base.Module, int32, int32))(m, g, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	l = af
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 32
	return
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
a:
	return
d:
	j = p
	goto e
}
func Fn7977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, c, v, w, h, d, x, y, z, g, A, l, B int32
	var C, D, E, F, e, G, H, I, J, f, K, L, i, N, O, n int32
	var P, Q, j, R, S, o, T, U, V, W, X, p, Y, Z, aa, ab int32
	var q, ac, ad, ae, af, r, ag, ah, ai, aj int32
	var k int64
	_, _, _, _, _ = s, I, Y, aa, ac
	s = 0
	t = m.G0
	b = t - 64
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 537072775462918
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125048
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125049
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125051
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125052
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125053
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(y < z) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125054
	g = Fn3478(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125055
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	l = 0
	if g == l {
		e = l
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if 4294967293 < uint32(D+-5681) {
		e = g
		goto c
	}
	E = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
c:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G < 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125056
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	I = Fn1723(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125057
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125058
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, _consts[45]))
	if K != L {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125060
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == 0 {
		goto b
	}
	N = Fn3491(m, i, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125062
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if f == n {
		goto b
	}
	P = Fn8268(m, f, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = P
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125067
	Y = Fn1586(m, c, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125068
	aa = Fn1586(m, c, 32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125069
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	ac = Fn1723(m, c, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125053
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ae < af {
		goto e
	}
d:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125070
	ag = Fn1573(m, c)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = ai
		m.G0 = b + 64
		return ag
	}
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125064
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	R = Fn3491(m, j, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125066
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	if f == o {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 565694437523456
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = Fn8264(m, f, R, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	p = V
	goto h
}
func Fn8092(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var t, u, b, v, w, x, d, y, z, A, B, l, C, n, D, o int32
	var E, i, F, G, c, H, j, p, I, J, K, L, N, O, P, k int32
	var e, Q, R, S, T, U, V, f, q, g, W, X, Y, Z, aa, ab int32
	var h, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var r, s int64
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 709627381547013
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if l4 == t {
		goto b
	}
	w = Fn3474(m, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165225
	d = Fn3618(m, l4, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165227
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if 4294967293 < uint32(B+-5681) {
		n = d
		goto f
	}
	l = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = l
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if D == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o != 0 {
		i = o
		goto h
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = E
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165228
	F = *(*int32)(unsafe.Add(a, _consts[46]))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c = Fn22911(m, 82844608)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165230
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if j == 0 {
		goto b
	}
	I = Fn3754(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(base.B2i32(G == F))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	P = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if P != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165231
	e = Fn3618(m, l4, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 165232
	if e == 0 {
		f = k
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if 4294967293 < uint32(T+-5681) {
		f = e
		goto d
	}
	U = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = U
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165234
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	if l5 == 0 {
		goto b
	}
	q = 0
	g = Fn3618(m, l5, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		h = q
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+16))
	if uint32(Z+-2169) < 14 {
		h = g
		goto e
	}
	aa = Fn25607(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = aa
e:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ac == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165236
	Fn7902(m, c, l1, f, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	m.G0 = b + 48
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
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, _consts[47]))
	if af != ag {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165238
	Fn7908(m, c, l1, l4, l5, l6, l7)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165237
	Fn7899(m, c, l1, f, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165239
	Fn7904(m, c, l1, l4, l5, l6, l7)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8229(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, b, B, q, C, e, D, E, i, F, G, H, r, h, I int32
	var s, t, j, k, f, J, g, l, K, n, L, u, N, o, O, c int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, v, aa, ab, w, ac int32
	var ad, ae, x, d, af, ag int32
	var y int64
	var p float64
	_, _ = z, ad
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 339942366511108
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	q = *(*int32)(unsafe.Add(a, _consts[48]))
	if q&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = q | 1
	Fn8050(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79150
	e = Fn22911(m, 82673568)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79151
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn4057(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79152
	i = Fn2179(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79154
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	G = Fn1708(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79155
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	h = Fn2190(m, l0, 44, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79156
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if s < 1 {
		goto d
	}
	t = s
	j = (h + 15) & -4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79157
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79159
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	f = Fn2179(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79160
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79161
	g = 0
	l = Fn1732(m, f, 58)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l < 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79162
	n = Fn1706(m, f, 0, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	u = Fn2179(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79165
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	o = Fn1703(m, f, l+1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79167
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	c = Fn2179(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79168
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79169
	Q = *(*int32)(unsafe.Add(a, _consts[49]))
	R = Fn1952(m, c, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79170
	T = *(*int32)(unsafe.Add(a, _consts[49]))
	U = Fn2169(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79171
	W = Fn1709(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 2 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79173
	Y = Fn1709(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = Fn1706(m, c, 1, Y+-1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79174
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	p = Fn8159(m, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if base.F64_ne(p, p) != 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79175
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn1980(m, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 79177
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if e == 0 {
		goto b
	}
	ad = Fn4068(m, e, w, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = t + -1
	if x != 0 {
		t = x
		j = j + 4
		goto f
	}
d:
	d = e
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	m.G0 = b + 32
	return d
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
func Fn8530(m *base.Module) {
	a := m.M
	var h, r, b, s, t, u, v, w, c, x, e, i, y, j, k, d int32
	var z, l, A, f, g, B, n, o, C, p, q, D, E, F int32
	_ = x
	h = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 143278
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = Fn22907(m, 82491784, 64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143279
	v = Fn22907(m, 82491528, 128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = v
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143280
	x = 0
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	if i&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = i | 1
	Fn8530(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143281
	if !(-1 < c) {
	}
	if c < 10 {
		goto g
	}
	j = (c + 246) & 255
	if uint32(j) < 26 {
		goto h
	}
	k = (c + 220) & 255
	if uint32(k) < 26 {
		goto i
	}
	switch c&255 + -62 {
	case 0:
		d = 45
		goto b
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143282
	d = 63
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143286
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143287
	if c < 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z <= c {
		goto c
	}
	l = c << 1
	*(*uint16)(unsafe.Add(a, uint32((e+13)&-2+l))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143288
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if f == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143289
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B <= c {
		goto c
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32((f+13)&-2+l))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143290
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if g == o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 143291
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if C <= n {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(g+n)+12)) = uint8(c)
	p = 24
	q = (c<<(uint(p)%32) + 16777216) >> (uint(p) % 32)
	if q < 64 {
		c = q
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return
a:
	return
c:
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
j:
	d = 95
	goto b
g:
	d = c + 48
	goto b
h:
	d = j + 65
	goto b
i:
	d = k + 97
	goto b
}
func Fn8967(m *base.Module) {
	a := m.M
	var t, u, b, v, w, x, e, y, z, A, B, d, C, i, D, j int32
	var E, F, G, H, f, I, k, J, K, L, l, N, O, P, c, Q int32
	var R, S, T, U, V, W, g, h, X, Y, Z, n, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, o, aj, ak, p, al, am, an, q, r, ao, ap int32
	var aq int32
	var s int64
	_, _ = an, ap
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 367193934004229
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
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
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85495
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	A = Fn3469(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 85496
	d = Fn22911(m, 82755664)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = Fn22911(m, 82891792)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85498
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = base.I32_div_s(d-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	H = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 85499
	f = Fn22911(m, 82891536)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	k = *(*int32)(unsafe.Add(a, _consts[57]))
	if k&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = k | 1
	Fn8967(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85501
	K = Fn25522(m, 82891536)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = Fn1569(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85502
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	O = Fn25510(m, 83183456)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = Fn22907(m, O, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	R = Fn15630(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(T)
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85504
	h = Fn22911(m, 83202184)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85505
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Y = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn15622(m, h, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85506
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	ad = Fn15631(m)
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
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85507
	o = Fn15228(m, l, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85508
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	al = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if al&1 != 0 {
		goto c
	}
	Fn9066(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85509
	an = 0
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	Fn8663(m, f, o, p, r, q)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		ap = 0
		*(*int32)(unsafe.Add(a, _consts[60])) = f
		aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aq
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn9483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, D, E, b, F, g, G, p, q, r, s, H, i, c, t, I int32
	var J, K, j, L, d, N, O, u, P, Q, R, S, T, U, V, e int32
	var W, X, v, Y, n, Z, aa, ab, ac, ad, ae, af, ag, k, ah, ai int32
	var w, x, y int64
	var aj, f, l, z, A, B, ak, al, am, an, ao, o, ap, aq, ar, C float64
	h = l2
	D = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 751421708304389
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	g = Fn22911(m, 82913624)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174955
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9455(m, g, l1, s, r, q, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = b + 32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c == 0 {
		goto e
	}
	if h == 0 {
		goto f
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if l3 == t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174956
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+152))
	j = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174957
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto h
	}
	aj = *(*float64)(unsafe.Add(a, uint32(j)+16))
	f = base.F64_mul(aj, float64(0.5))
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(f, f) != 0 {
		A = f
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto b
	}
	B = l
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174958
	d = Fn22911(m, 83113448)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174959
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	ak = Fn9486(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174960
	al = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	am = *(*float64)(unsafe.Add(a, uint32(c)+32))
	an = *(*float64)(unsafe.Add(a, uint32(c)+24))
	u = Fn13747(m, g, am, al, B, an)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174961
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	T = base.I32_div_s(d-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	ao = *(*float64)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174962
	o = float64(0)
	U = Fn13747(m, d, o, o, base.F64_mul(ao, float64(0.5)), o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = U
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 48
	return k
a:
	return 0
h:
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
	y = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174968
	af = Fn9487(m, l0, g, h, l3, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = af
	goto c
f:
	aq = *(*float64)(unsafe.Add(a, uint32(c)+16))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = x
	ar = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174967
	C = float64(0)
	ad = Fn13747(m, g, ar, aq, C, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = ad
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174963
	e = Fn22911(m, 83113448)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	ap = Fn9486(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174965
	v = Fn13746(m, g, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174966
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = base.I32_div_s(e-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	k = e
	goto c
d:
	B = A
	goto i
b:
	if base.F64_ge(f, l) != 0 {
		goto j
	}
	z = l
k:
	A = z
	goto d
j:
	z = f
	goto k
}
func Fn9500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, j, u, k, l, v, w, g, x, y, z int32
	var h, A, B, d, C, D, E, i, F, G, H, I, J, n, K, L int32
	var e, N, O, P, Q, o, R, S, T, U, V, W, f, X, Y, Z int32
	var aa, ab, ac int32
	var p int64
	_ = H
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 473279626215429
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	c = Fn22911(m, 82914160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110195
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	j = *(*int32)(unsafe.Add(a, _consts[61]))
	if j&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = j | 1
	Fn9477(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110196
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110197
	k = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110198
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	l = *(*int32)(unsafe.Add(a, uint32(l4)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5
	v = Fn17974(m, l5, k, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110201
	h = Fn22911(m, 82646704)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110202
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn3419(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110203
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	F = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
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
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[63]))
	J = *(*int32)(unsafe.Add(a, _consts[64]))
	n = base.B2i32(i == I) | base.B2i32(i == J)
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(n)
	if n != 1 {
		f = l1
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110204
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110205
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	K = Fn12493(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 1 {
		f = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110206
	e = Fn12494(m, l1, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if e == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+68))
	o = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	S = Fn9453(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		f = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110210
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = Fn12492(m, l1, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = V
c:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 48
	return c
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
}
func Fn9619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, u, b, v, w, x, y, z, A, c, p, B, d, C, D, q int32
	var E, F, r, G, e, H, I, J, h, K, i, L, s, N, O, P int32
	var f, Q, R, S, j, T, U, V, g, W, X, k, Y, Z, aa, ab int32
	var l, n, ac, ad, t, ae, af int32
	_, _, _ = O, U, aa
	o = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91777
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == o {
		c = o
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-1) < 2 {
		c = l1
		goto c
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91778
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	if p&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = p | 1
	Fn9604(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91779
	d = Fn5066(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91780
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91781
	D = *(*int32)(unsafe.Add(a, _consts[66]))
	q = Fn1952(m, c, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91782
	F = *(*int32)(unsafe.Add(a, _consts[66]))
	r = Fn2169(m, c, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	if r == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91783
	e = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91784
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91785
	J = *(*int32)(unsafe.Add(a, _consts[67]))
	h = Fn1572(m, e, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91787
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91789
	if i == s {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[67]))
	O = Fn1572(m, i, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	l = 91790
	n = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ac = Fn1573(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = ac
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return t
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
d:
	if q == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91791
	f = Fn22911(m, 82569200)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91792
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1584(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91793
	S = *(*int32)(unsafe.Add(a, _consts[67]))
	j = Fn1572(m, f, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91795
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	U = Fn1572(m, j, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	l = 91796
	n = f
	goto e
h:
	if r == 0 {
		t = d
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91797
	g = Fn22911(m, 82569200)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91798
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn1584(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91799
	k = Fn1572(m, g, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91801
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[67]))
	aa = Fn1572(m, k, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	l = 91802
	n = g
	goto e
}
func Fn9866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, b, B, j, k, C, l, c, D, n, r, E, s, o, t int32
	var F, u, v, e, G, w, f, H, g, I, J, K, h, L, N int32
	var O, p, P, Q, x, d, q, i, y float64
	z = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 796604764258307
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == z {
		goto a
	}
	k = Fn9861(m, j, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185476
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto a
	}
	c = Fn9862(m, l, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185477
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185478
	r = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if k == 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185480
	if r == 0 {
		goto a
	}
	p = Fn9854(m, b, O, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185481
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == s {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185483
	t = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 582230061613056
	F = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if c == F {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(P, float64(0)) != 0 {
		goto g
	}
	d = float64(10)
h:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185484
	if l2 == v {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	i = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	if base.F64_ge(i, p) == 0 {
		goto c
	}
	if base.F64_ge(q, float64(0)) == 0 {
		goto c
	}
	if base.F64_le(q, d) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185485
	e = Fn22911(m, 83039216)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185486
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = float64(0)
	h = e
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 48
	return h
a:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
g:
	Q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	x = float64(3)
	d = base.F64_add(base.F64_add(Q, x), x)
	goto h
c:
	w = base.F64_le(q, float64(0))
	if w == 0 {
		goto e
	}
	if base.F64_ge(i, base.F64_add(p, float64(7))) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185487
	f = Fn22911(m, 83039216)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185488
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = float64(0)
	h = f
	goto d
e:
	if w == 0 {
		goto f
	}
	y = base.F64_add(p, float64(-7))
	if base.F64_ge(i, y) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185489
	g = Fn22911(m, 83039216)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185490
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_mul(d, base.F64_div(base.F64_sub(i, y), float64(14)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = float64(0)
	h = g
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185491
	J = Fn12186(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	h = J
	goto d
}
func Fn10334(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, b, A, B, C, D, e, E, F, G, j, k, d, H, f int32
	var I, r, J, K, s, L, N, c, t, O, P, Q, g, R, S, T int32
	var U, u, V, W, X, Y, Z, l, aa, h, ab, ac, ad, i, ae, af int32
	var v int64
	var n, o, p, ag, ah, q, w, x float64
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 701046036889604
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if l1 == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163226
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+184))
	e = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163227
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = Fn10335(m, l0, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163228
	o = float64(0)
	Fn10299(m, b, l1, n, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163229
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	k = j
	p = o
	d = 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if H <= d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163230
	f = Fn3618(m, k, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163232
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(r+J<<3)+16))
	if 4294967267 < uint32(K+-1926) {
		c = f
		t = r
		goto e
	}
	s = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	c = s
	t = N
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163233
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(t+O<<3)+132))
	ag = m.T0[P].(func(*base.Module, int32, int32) float64)(m, c, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163234
	g = Fn22911(m, 83039216)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_sub(n, ag)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163236
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+192))
	u = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+148))
	m.T0[Y].(func(*base.Module, int32, int32))(m, c, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163238
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn13616(m, c, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163239
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163240
	if h == 0 {
		goto b
	}
	q = base.F64_add(p, ah)
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d != ab+-1 {
		goto f
	}
	i = h
	x = q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163229
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i != 0 {
		k = i
		p = x
		d = d + 1
		goto c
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
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	m.G0 = b + 32
	return
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163241
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	w = base.F64_add(q, float64(20))
	Fn10300(m, b, l1, n, q, w, float64(0.5), float64(25))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = ad
	x = w
	goto g
}
func Fn10718(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, H, b, r, k, l, d, e, I, J, s, t, h, c, K, n int32
	var L, N, O, u, P, Q, v, R, S, w, x, i, f, T, y, U int32
	var z, V, W, j, A, B, C, X, Y, Z, aa, ab, ac, D, E, o int32
	var F, G, ad, p, ae, af, ag, ah, q, ai int32
	var aj, ak int64
	g = 0
	H = m.G0
	b = H - 384
	m.G0 = b
	r = -1
	k = g
	l = g
	d = g
	e = g
g:
	switch r + -1 {
	case 0:
		i = k
		f = l
		goto c
	case 1:
		h = k
		c = l
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 352
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = b + 184
	s = b + 184
	t = b + 12
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	h = I
	c = b + 356
h:
	if h != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = 97367
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	Fn10719(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 97369
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = n
	if n != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 384
	return q
b:
	goto l
a:
	ac = int32(m.ExcTag)
	ak = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ac == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 97370
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = A
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+104))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = aa
	goto b
c:
	if i == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(T)+164))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if i != 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = f
	U = 0
	z = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = U
	j = z
	A = f
	B = z
	C = e
	goto e
i:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = b + 16
	w = b + 16
	x = b + 12
	if x == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	i = 0
	f = c
	goto c
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(O)+164))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if h == 1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	Fn95(m, u, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	aj = Fn10720(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 7300 < aj {
		goto q
	}
	q = 0
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	Q = 0
	v = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Q
	j = v
	A = c
	B = d
	C = v
	goto e
r:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	W = *(*int32)(unsafe.Add(a, _consts[69]))
	q = W
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = f
	Fn95(m, y, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
m:
	D = int32(ak)
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 12
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if G == 0 {
		goto f
	}
	if F == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if ad == F {
		goto t
	}
	p = 0
u:
	if p != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+380))
		af = *(*int32)(unsafe.Add(a, uint32(b)+376))
		ag = *(*int32)(unsafe.Add(a, uint32(b)+372))
		r = p
		k = E
		l = ae
		d = ag
		e = af
		goto g
	}
	Fn95(m, o, E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	p = G
	goto u
}
func Fn10758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, w, b, x, c, y, i, j, z, k, A, B, l, C, D, E int32
	var F, G, d, H, I, n, e, J, o, f, p, K, g, L, q, r int32
	var N, s, O, t, P, Q, R, S, T, U int32
	var h, u int64
	v = 0
	w = m.G0
	b = w - 64
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 418849505673223
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	c = Fn22911(m, 82977928)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97522
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 678802401263617
	Fn10759(m, c, l1, j, i, k, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 97523
	l = Fn10760(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97524
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97525
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+192))
	m.T0[F].(func(*base.Module, int32, int32))(m, l2, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97526
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 82975344)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97527
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	I = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 419201692991489
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e == I {
		goto b
	}
	J = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97529
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == J {
		goto b
	}
	p = Fn17649(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97530
	g = Fn22911(m, 82977928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97531
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 678802401263617
	Fn10759(m, g, l2, r, q, s, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 97532
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 679017149628416
	Fn10707(m, d, o, p, c, g, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97533
	Fn10761(m, l0, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = T
		m.G0 = b + 64
		return d
	}
a:
	return 0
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
}
func Fn10819(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, h, r, s, t, i, u, v, w, c, x, y, z int32
	var A, B, C, D, d, e, E, F, G, j, H, I, J, K, L, N int32
	var O, P, Q, f, R, S, T, k, U, V, W, X, Y, Z, aa, ab int32
	var ac, g, ad, ae, af, l, ag, ah, ai, aj, ak, al, am, an, ao, n int32
	var ap, aq, ar int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75767
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	h = *(*int32)(unsafe.Add(a, _consts[73]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = h | 1
	Fn10832(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75768
	s = Fn25522(m, 82983392)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = Fn1569(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75769
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	v = Fn25510(m, 83183456)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn22907(m, v, 7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	y = Fn15630(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75771
	e = Fn22911(m, 83202184)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75772
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	F = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn15622(m, e, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75773
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	K = Fn15629(m)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75774
	f = Fn22911(m, 83202184)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75775
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	S = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn15622(m, f, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75777
	g = Fn22911(m, 83202184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75778
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ae = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn15622(m, g, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75779
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	aj = Fn15631(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = base.I32_div_s(c-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75780
	n = Fn15228(m, i, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75781
	Fn9042(m, l0, n)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ar
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10820(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, h, r, s, t, i, u, v, w, c, x, y, z int32
	var A, B, C, D, d, e, E, F, G, j, H, I, J, K, L, N int32
	var O, P, Q, f, R, S, T, k, U, V, W, X, Y, Z, aa, ab int32
	var ac, g, ad, ae, af, l, ag, ah, ai, aj, ak, al, am, an, ao, n int32
	var ap, aq, ar int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75789
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = h | 1
	Fn10833(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75790
	s = Fn25522(m, 82983648)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = Fn1569(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75791
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	v = Fn25510(m, 83183456)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn22907(m, v, 7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75792
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	y = Fn15630(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75793
	e = Fn22911(m, 83202184)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75794
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	F = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn15622(m, e, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75795
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	K = Fn15629(m)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75796
	f = Fn22911(m, 83202184)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	S = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn15622(m, f, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75798
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75799
	g = Fn22911(m, 83202184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75800
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ae = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn15622(m, g, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	aj = Fn15631(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = base.I32_div_s(c-an, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(am+ao))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75802
	n = Fn15228(m, i, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75803
	Fn9042(m, l0, n)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ar
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11155(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var y, z, b, A, c, B, C, D, E, h, F, i, G, j, H, o int32
	var d, I, J, K, L, p, e, N, O, P, Q, R, q, f, S, T int32
	var U, V, r, W, s, g, X, Y, Z, aa, k, ab, l, ac, ad, ae int32
	var t int64
	var af, ag, ah, ai, u, aj, ak, v, n, al, am, w, x float64
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 691412425244676
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	c = Fn11151(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160984
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+152))
	h = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160985
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = Fn11116(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160987
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	j = Fn17957(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160989
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+100))
	af = m.T0[K].(func(*base.Module, int32, int32) float64)(m, d, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160991
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+104))
	ag = m.T0[P].(func(*base.Module, int32, int32) float64)(m, e, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160992
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	ah = Fn11152(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160994
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+100))
	ai = m.T0[U].(func(*base.Module, int32, int32) float64)(m, f, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160995
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if j == 0 {
		goto b
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160996
	if h == r {
		goto b
	}
	u = base.F64_add(af, ag)
	aj = *(*float64)(unsafe.Add(a, uint32(j)+32))
	ak = *(*float64)(unsafe.Add(a, uint32(h)+8))
	v = base.F64_add(base.F64_add(base.F64_add(u, base.F64_mul(base.F64_sub(base.F64_sub(u, ai), ah), float64(-0.5))), aj), ak)
	if base.F64_gt(v, l2) != 0 {
		goto c
	}
	n = float64(0)
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if W == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160998
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+100))
	al = m.T0[Z].(func(*base.Module, int32, int32) float64)(m, g, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161000
	k = Fn11123(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161002
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == 0 {
		goto b
	}
	l = Fn13616(m, k, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161003
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l == 0 {
		goto b
	}
	am = *(*float64)(unsafe.Add(a, uint32(l)+8))
	w = base.F64_sub(base.F64_add(al, am), l2)
	if base.F64_gt(w, n) != 0 {
		x = w
		goto f
	}
e:
	x = n
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return x
a:
	return float64(0)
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
c:
	n = base.F64_sub(v, l2)
	goto d
}
func Fn11545(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, c, u, v, d, w, g, x, h, y, i, z, j int32
	var A, B, C, D, E, F, G, H, I, e, J, k, K, l, L, n int32
	var N, O, P, Q, R, S, T, U, f, V, o, p, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	var q int64
	_, _, _ = H, T, ac
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 371780959076357
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	c = Fn22911(m, 82646704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86563
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86564
	d = Fn22911(m, 83013368)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86565
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	g = *(*int32)(unsafe.Add(a, _consts[79]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = g | 1
	Fn11452(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86566
	h = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	y = *(*int32)(unsafe.Add(a, _consts[81]))
	i = Fn11514(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86567
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	j = Fn11354(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = base.I32_div_s(d-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	Fn11838(m, d, h, i, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86569
	if c != 0 {
		goto c
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86570
	H = Fn3413(m, c, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86571
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	e = Fn22911(m, 83013624)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86572
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	K = *(*int32)(unsafe.Add(a, _consts[82]))
	l = Fn11514(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86573
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = Fn11354(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = base.I32_div_s(e-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86574
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	Fn11838(m, e, k, l, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86575
	T = Fn3413(m, c, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86576
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	f = Fn22911(m, 83013880)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86577
	o = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	p = Fn22911(m, 83000264)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = base.I32_div_s(f-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86578
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	Fn11836(m, f, o, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 86579
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	ac = Fn3413(m, c, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 48
	return c
}
func Fn12376(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, o, b, p, c, q, g, k, l, n, r, s, d, t, u, v int32
	var w, x, y, z, f, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, e, Y, Z, aa int32
	var ab, ac, ad, ae, h, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, i, av, aw int32
	j = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 110316234997761
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 110565343100929
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == j {
		goto c
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25686
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if g == 255 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25687
	r = Fn25510(m, 82571160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = Fn22907(m, r, 4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25688
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	u = Fn2054(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = base.I32_div_s(d-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	f = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25689
	A = Fn2054(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = base.I32_div_s(d-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25690
	G = Fn2054(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = base.I32_div_s(d-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25691
	N = Fn2054(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	S = base.I32_div_s(d-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25692
	T = *(*int32)(unsafe.Add(a, _consts[84]))
	U = Fn2192(m, T, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = U
b:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = av
	m.G0 = b + 48
	return i
c:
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
	au = *(*int32)(unsafe.Add(a, _consts[83]))
	i = au
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25693
	W = Fn25510(m, 82571160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = Fn22907(m, W, 3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25694
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Z = Fn2054(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = base.I32_div_s(e-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(ab)
	h = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25695
	af = Fn2054(m, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = base.I32_div_s(e-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25696
	al = Fn2054(m, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = base.I32_div_s(e-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25697
	ar = *(*int32)(unsafe.Add(a, _consts[85]))
	as = Fn2192(m, ar, e)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		i = as
		goto b
	}
a:
	return 0
}
func Fn12596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, b, y, e, n, z, A, c, B, C, D, f, o, E, F int32
	var G, p, H, g, I, h, J, K, L, i, q, N, O, P, r, Q int32
	var j, R, k, s, t, u, S, T, U, V, W, X, d, l, Y, Z int32
	var aa int32
	var ab, ac, ad, ae, af, ag, v float64
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == w {
		c = l1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162534
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	z = Fn13051(m, l1, e, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162535
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	B = Fn12593(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[86]))
	if B != D {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162536
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(f)+72))
	if base.F64_gt(ab, float64(0)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162537
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162538
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+184))
	p = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162539
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	g = Fn12595(m, l0, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162540
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	ac = *(*float64)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162541
	if h == 0 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(h)+72))
	s = 162542
	t = 162543
	v = base.F64_mul(base.F64_sub(ad, ac), float64(0.5))
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn12063(m, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+192))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162554
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	Fn12584(m, l, d)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = Z
		m.G0 = b + 32
		return
	}
a:
	return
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162544
	J = Fn12593(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[87]))
	if J != L {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162545
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(i)+72))
	if base.F64_gt(ae, float64(0)) == 0 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162546
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162547
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+184))
	r = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162548
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	j = Fn12595(m, l0, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162549
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(j)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162550
	if k == 0 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(k)+72))
	s = 162551
	t = 162552
	v = base.F64_sub(ag, af)
	goto f
}
func Fn12749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, e, c, z, A, B, d, C, l, D int32
	var E, F, G, H, n, f, I, J, K, L, N, O, g, P, o, Q int32
	var p, h, R, S, q, T, i, U, V, r, j, W, X, Y, Z, k int32
	var aa, ab, ac, ad int32
	var s int64
	var ae float64
	_ = U
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 793928999632901
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if w&1 != 0 {
		goto c
	}
	Fn12750(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184853
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == y {
		goto b
	}
	c = Fn15345(m, e, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184854
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184855
	A = Fn15346(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184856
	d = Fn15347(m, c, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184857
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	l = Fn15347(m, c, 3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	ae = Fn12548(m, l, float64(1))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184859
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	F = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if F&1 != 0 {
		goto e
	}
	Fn4157(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184860
	H = 0
	n = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if d == H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184861
	f = Fn2186(m, d, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[92]))
	K = Fn1952(m, f, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		g = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	N = Fn1703(m, d, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184865
	P = *(*int32)(unsafe.Add(a, _consts[49]))
	o = Fn5514(m, g, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184866
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184867
	p = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	q = Fn12629(m, p, o, b, b, ae, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184869
	if h == i {
		goto b
	}
	U = Fn3413(m, h, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184870
	j = Fn15347(m, c, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184872
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	X = Fn1709(m, j)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = Z
		m.G0 = b + 48
		return X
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184873
	k = Fn22911(m, 82587408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184874
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn1610(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184875
	Fn22925(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, x, b, y, i, c, z, A, B, e, C, o, D, E, F, G int32
	var H, f, j, p, I, g, J, K, L, N, d, O, k, q, P, Q int32
	var R, S, l, T, r, s, U, t, V, W, X, Y, h, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah int32
	var u int64
	var v, ai, aj, w float64
	n = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 783960380538886
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == n {
		goto b
	}
	c = Fn3477(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182531
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182532
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(A < B) == 0 {
		goto d
	}
	v = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182533
	e = Fn3478(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182534
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = 0
	if e == o {
		f = o
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182536
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	p = Fn12915(m, j, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182537
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	g = Fn13790(m, f, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182538
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182539
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+184))
	d = m.T0[N].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182541
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		goto b
	}
	q = Fn12854(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182542
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182543
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+100))
	l = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, q, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182544
	if l == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182545
	ai = *(*float64)(unsafe.Add(a, uint32(l)+16))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if g == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182546
	aj = Fn13894(m, g, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	w = base.F64_add(v, ai)
	t = Fn12062(m, base.F64_sub(w, aj))
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182548
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+192))
	h = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, l1, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182550
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+120))
	m.T0[ac].(func(*base.Module, int32, int32))(m, h, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182532
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae < af {
		v = w
		goto e
	}
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 48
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
a:
	return
}
func Fn13131(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, u, b, v, w, x, y, z, A, d, B, C, D, E, F, c int32
	var G, g, H, I, J, K, h, L, j, o, N, i, O, k, P, Q int32
	var e, p, R, q, S, r, l, s, T, U, V, W, X, Y int32
	var t, Z int64
	var aa, ab, ac, ad, n float64
	_ = J
	f = 0
	t = 0
	u = m.G0
	b = u - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 472485057265669
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if l1 == f {
		d = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-4605) < 2 {
		d = l1
		goto c
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110010
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l6 == 0 {
		c = f
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if 4294967293 < uint32(D+-5919) {
		c = l6
		goto d
	}
	E = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110011
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if d == 0 {
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110012
	g = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110013
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn1584(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110014
	J = Fn1586(m, g, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110015
	h = Fn1573(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110016
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110017
	Fn19248(m, c, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110019
	if h == 0 {
		goto b
	}
	i = Fn1707(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110020
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	k = Fn22907(m, 82492040, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110021
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if i == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = (k + 19) & -8
	if k != 0 {
		goto e
	}
	p = 0
f:
	Fn25078(m, Z, (i+13)&-2, Q, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(e)+24))
	ab = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ac = *(*float64)(unsafe.Add(a, uint32(e)+16))
	ad = *(*float64)(unsafe.Add(a, uint32(e)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110023
	if l5 == q {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 672123727118337
	S = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	l = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	if l == S {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110024
	s = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	T = Fn13132(m, s, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 110025
	Fn19241(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110026
	n = float64(0.5)
	Fn19247(m, c, h, j, base.F64_add(base.F64_sub(l2, base.F64_add(ad, base.F64_mul(ac, n))), n), base.F64_sub(l3, base.F64_add(ab, base.F64_mul(aa, n))), float64(0))
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = X
		m.G0 = b + 64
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
e:
	p = e
	goto f
}
func Fn13632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, ao, b, ap, g, aq, ar, h, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, c, aC, aD, aE, d, aF, G, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, H, I, o, p, i, u, j, v, J, w float64
	var x, y, q, r, z, K, L, f, aT, aU, k, A, l, B, N, C float64
	var D, E, s, t, F, O, P, n, Q, R, S, aV, T, U, e, V float64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al float64
	var am float64
	_, _, _ = aw, ay, aA
	an = 0
	ao = m.G0
	b = ao - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 92797
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if l0 == an {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92798
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 137473
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	g = Fn22911(m, 83102656)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = aO
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92799
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 137475
	h = Fn22911(m, 83102656)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	aQ = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = aQ
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = aP
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = au
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	aR = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	aS = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	H = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	I = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92801
	i = base.F64_sub(I, p)
	u = base.F64_sub(aS, p)
	j = base.F64_sub(H, o)
	v = base.F64_sub(aR, o)
	if base.F64_le(base.F64_add(base.F64_mul(i, u), base.F64_mul(j, v)), float64(0)) == at {
		goto h
	}
	q = u
	r = v
	z = float64(0)
d:
	K = float64(0)
	L = base.F64_sub(base.F64_add(base.F64_mul(r, r), base.F64_mul(q, q)), z)
	if base.F64_lt(L, K) != 0 {
		goto i
	}
	f = L
j:
	aT = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	aU = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	k = base.F64_sub(I, p)
	A = base.F64_sub(aT, p)
	l = base.F64_sub(H, o)
	B = base.F64_sub(aU, o)
	if base.F64_le(base.F64_add(base.F64_mul(k, A), base.F64_mul(l, B)), float64(0)) == 0 {
		goto k
	}
	s = A
	t = B
	F = float64(0)
e:
	O = float64(0)
	P = base.F64_sub(base.F64_add(base.F64_mul(t, t), base.F64_mul(s, s)), F)
	if base.F64_lt(P, O) != 0 {
		goto l
	}
	n = P
m:
	if base.F64_ne(f, f) != 0 {
		R = f
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(n, float64(0)) != 0 {
		goto b
	}
	S = n
n:
	if base.F64_gt(S, float64(0.5)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92803
	aV = Fn13602(m, g, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if base.F64_gt(aV, float64(4)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92804
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92805
	aw = Fn3472(m, l1, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92806
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ay = Fn3472(m, l1, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aL
	m.G0 = b + 48
	return
c:
	Fn22909(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92807
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 137465
	c = Fn22911(m, 83104688)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	base.MemoryFill(m, c+8, aD, int32(64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92808
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 137465
	d = Fn22911(m, 83104688)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	G = 0
	base.MemoryFill(m, d+8, G, int32(64))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92809
	T = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	U = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	e = float64(0.5)
	V = base.F64_mul(base.F64_add(T, U), e)
	W = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	X = base.F64_mul(base.F64_add(U, W), e)
	Y = base.F64_mul(base.F64_add(V, X), e)
	Z = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	aa = base.F64_mul(base.F64_add(W, Z), e)
	ab = base.F64_mul(base.F64_add(X, aa), e)
	ac = base.F64_mul(base.F64_add(Y, ab), e)
	ad = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	af = base.F64_mul(base.F64_add(ad, ae), e)
	ag = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	ah = base.F64_mul(base.F64_add(ae, ag), e)
	ai = base.F64_mul(base.F64_add(af, ah), e)
	aj = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	ak = base.F64_mul(base.F64_add(ag, aj), e)
	al = base.F64_mul(base.F64_add(ah, ak), e)
	am = base.F64_mul(base.F64_add(ai, al), e)
	if c == G {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = ac
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = am
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = Y
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = V
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = af
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = T
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ad
p:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if d == aH {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = Z
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = aj
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aa
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ab
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = al
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = am
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 92810
	Fn13632(m, c, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92811
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn13632(m, d, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto o
h:
	J = float64(0)
	w = base.F64_sub(i, u)
	x = base.F64_sub(j, v)
	y = base.F64_add(base.F64_mul(i, w), base.F64_mul(j, x))
	if base.F64_le(y, J) != 0 {
		q = w
		r = x
		z = J
		goto d
	}
	q = w
	r = x
	z = base.F64_div(base.F64_mul(y, y), base.F64_add(base.F64_mul(i, i), base.F64_mul(j, j)))
	goto d
i:
	f = K
	goto j
k:
	N = float64(0)
	C = base.F64_sub(k, A)
	D = base.F64_sub(l, B)
	E = base.F64_add(base.F64_mul(k, C), base.F64_mul(l, D))
	if base.F64_le(E, N) != 0 {
		s = C
		t = D
		F = N
		goto e
	}
	s = C
	t = D
	F = base.F64_div(base.F64_mul(E, E), base.F64_add(base.F64_mul(k, k), base.F64_mul(l, l)))
	goto e
l:
	n = O
	goto m
f:
	S = R
	goto n
b:
	if base.F64_ge(f, n) != 0 {
		goto r
	}
	Q = n
s:
	R = Q
	goto f
r:
	Q = f
	goto s
}
func Fn13803(m *base.Module, l0 int32, l1 int32) int32 {
	o := m.M
	var a, e, b, f, c, g, i, j, d, h, k, l, n int32
	a = *(*int32)(unsafe.Add(o, uint32(l1)+16))
	e = -28
	b = -2
	f = -4
	c = -8
	g = -6
	i = -16
	j = -24
	d = -14
	h = -12
	k = -22
	l = -10
	n = -20
	return base.B2i32(uint32(a+-1415) < 6904) & base.B2i32(uint32(a+-1432) < 4294967291) & (base.B2i32(uint32(a+-1462) < uint32(e)) & base.B2i32(uint32(a+-1839) < 4294966921)) & (base.B2i32(uint32(a+-1843) < uint32(b)) & base.B2i32(uint32(a+-2051) < uint32(b))) & (base.B2i32(uint32(a+-2183) < 4294967166) & base.B2i32(uint32(a+-3705) < 4294965776)) & (base.B2i32(uint32(a+-3769) < 4294967234) & base.B2i32(uint32(a+-4049) < 4294967018)) & (base.B2i32(uint32(a+-4371) < 4294966976) & base.B2i32(uint32(a+-4381) < uint32(f))) & (base.B2i32(uint32(a+-4719) < 4294966960) & base.B2i32(uint32(a+-4865) < 4294967152)) & (base.B2i32(uint32(a+-4875) < uint32(c)) & base.B2i32(uint32(a+-5019) < 4294967154)) & (base.B2i32(uint32(a+-5079) < 4294967238) & base.B2i32(uint32(a+-5109) < uint32(e))) & (base.B2i32(uint32(a+-5607) < 4294966800) & base.B2i32(uint32(a+-5703) < 4294967202)) & (base.B2i32(uint32(a+-5711) < uint32(b)) & base.B2i32(uint32(a+-5717) < uint32(b))) & (base.B2i32(uint32(a+-5725) < uint32(b)) & base.B2i32(uint32(a+-5771) < 4294967254)) & (base.B2i32(uint32(a+-6003) < 4294967148) & base.B2i32(uint32(a+-6061) < 4294967240)) & (base.B2i32(uint32(a+-6409) < 4294966952) & base.B2i32(uint32(a+-6521) < 4294967232)) & (base.B2i32(uint32(a+-6529) < uint32(g)) & base.B2i32(uint32(a+-6637) < 4294967190)) & (base.B2i32(uint32(a+-6655) < uint32(i)) & base.B2i32(uint32(a+-6707) < 4294967246)) & (base.B2i32(uint32(a+-6763) < 4294967250) & base.B2i32(uint32(a+-6793) < uint32(j))) & (base.B2i32(uint32(a+-6803) < uint32(c)) & base.B2i32(uint32(a+-6819) < uint32(d))) & (base.B2i32(uint32(a+-6835) < uint32(h)) & base.B2i32(uint32(a+-6857) < 4294967278)) & (base.B2i32(uint32(a+-6873) < uint32(d)) & base.B2i32(uint32(a+-6901) < uint32(k))) & (base.B2i32(uint32(a+-6915) < uint32(l)) & base.B2i32(uint32(a+-6925) < uint32(b))) & (base.B2i32(uint32(a+-6955) < uint32(e)) & base.B2i32(uint32(a+-7069) < 4294967226)) & (base.B2i32(uint32(a+-7073) < uint32(b)) & base.B2i32(uint32(a+-7079) < uint32(f))) & (base.B2i32(uint32(a+-7083) < uint32(b)) & base.B2i32(uint32(a+-7088) < 4294967293)) & (base.B2i32(uint32(a+-7117) < 4294967271) & base.B2i32(uint32(a+-7191) < 4294967266)) & (base.B2i32(uint32(a+-7203) < uint32(c)) & base.B2i32(uint32(a+-7211) < uint32(b))) & (base.B2i32(uint32(a+-7221) < uint32(c)) & base.B2i32(uint32(a+-7247) < uint32(j))) & (base.B2i32(uint32(a+-7341) < 4294967204) & base.B2i32(uint32(a+-7363) < uint32(n))) & (base.B2i32(uint32(a+-7377) < uint32(h)) & base.B2i32(uint32(a+-7391) < uint32(f))) & (base.B2i32(uint32(a+-7431) < 4294967258) & base.B2i32(uint32(a+-7447) < uint32(l))) & (base.B2i32(uint32(a+-7455) < uint32(g)) & base.B2i32(uint32(a+-7483) < uint32(k))) & (base.B2i32(uint32(a+-7641) < 4294967140) & base.B2i32(uint32(a+-7671) < uint32(g))) & (base.B2i32(uint32(a+-7689) < uint32(c)) & base.B2i32(uint32(a+-7707) < uint32(i))) & (base.B2i32(uint32(a+-7717) < uint32(b)) & base.B2i32(uint32(a+-7727) < uint32(c))) & (base.B2i32(uint32(a+-7741) < uint32(h)) & base.B2i32(uint32(a+-7797) < uint32(n))) & (base.B2i32(uint32(a+-7813) < uint32(d)) & base.B2i32(uint32(a+-7817) < uint32(b))) & (base.B2i32(uint32(a+-7833) < uint32(d)) & base.B2i32(uint32(a+-7959) < uint32(c))) & (base.B2i32(uint32(a+-8039) < 4294967218) & base.B2i32(uint32(a+-8043) < uint32(b))) & (base.B2i32(uint32(a+-8307) < 4294967034) & base.B2i32(uint32(a+-8317) < uint32(c))) & 1
}
func Fn14133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, x, b, y, z, A, B, C, D, c, l, E, n, F, G, o int32
	var H, I, d, J, e, f, g, K, h, L, N, p, O, P, q, Q int32
	var r, R, s, S, t, T, U, V, W, X, Y, u, v, Z, aa, ab int32
	var ac, w, ad, ae int32
	var i, j int64
	_ = U
	k = 0
	x = m.G0
	b = x - 64
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 326679507501062
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if l1 == k {
		c = k
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if B&-2 == 1460 {
		c = l1
		goto c
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76062
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76063
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	l = 0
	E = *(*int32)(unsafe.Add(a, _consts[94]))
	n = Fn15667(m, l3, E, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76064
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	G = *(*int32)(unsafe.Add(a, _consts[95]))
	o = Fn15667(m, l3, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76065
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	I = *(*int32)(unsafe.Add(a, _consts[96]))
	d = Fn15667(m, l3, I, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76066
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76067
	e = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76069
	f = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	g = Fn12281(m, f, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	p = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76072
	O = Fn14134(m, c, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76073
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	q = Fn5530(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76074
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	r = Fn12457(m, q, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76075
	S = *(*int32)(unsafe.Add(a, _consts[97]))
	t = Fn15667(m, l3, S, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76076
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 542879571247104
	W = *(*int32)(unsafe.Add(a, _consts[98]))
	X = Fn1714(m, W, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76077
	if X != 0 {
		goto g
	}
	u = 89441920
h:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 420249665011712
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+80)))
	ab = Fn14135(m, c, p, O, r, v, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = ab
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 64
	return w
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 76071
	if c == 0 {
		goto b
	}
	p = l
	goto f
e:
	h = b + 24
	j = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76070
	L = Fn8461(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = L
	goto i
g:
	u = 89441928
	goto h
}
func Fn14154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, y, b, z, A, B, C, D, E, c, n, F, d, G, H, o int32
	var I, J, e, K, f, g, p, L, h, N, O, i, P, Q, R, S int32
	var T, q, r, U, s, V, t, W, u, X, Y, Z, aa, ab, ac, ad int32
	var v, w, ae, af, x, ag, ah int32
	var j, k int64
	_ = Y
	l = 0
	y = m.G0
	b = y - 64
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 326945795473414
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	if l1 == l {
		c = l
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if C&-2 == 1460 {
		c = l1
		goto c
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76124
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76125
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	n = 0
	F = *(*int32)(unsafe.Add(a, _consts[94]))
	d = Fn15667(m, l3, F, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76126
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	H = *(*int32)(unsafe.Add(a, _consts[95]))
	o = Fn15667(m, l3, H, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	J = *(*int32)(unsafe.Add(a, _consts[96]))
	e = Fn15667(m, l3, J, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e == 0 {
		i = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76128
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76129
	f = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76131
	g = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto b
	}
	p = Fn12281(m, g, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		i = p
		goto d
	}
	h = b + 24
	k = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76132
	N = Fn8461(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = N
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 64
	return x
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76133
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76134
	P = *(*int32)(unsafe.Add(a, _consts[99]))
	Q = Fn2174(m, d, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76135
	S = Fn1709(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76136
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76137
	r = Fn5530(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76138
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	s = Fn12457(m, r, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76139
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	u = Fn15667(m, l3, W, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 542879571247104
	aa = *(*int32)(unsafe.Add(a, _consts[98]))
	ab = Fn1714(m, aa, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76141
	if ab != 0 {
		goto f
	}
	v = 89441920
g:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	ae = Fn14135(m, c, i, S+-1, s, w, base.B2i32(Q == 0))
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = ae
	goto e
f:
	v = 89441928
	goto g
}
func Fn14172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, g, s, t, c, u, f, h, v, d, w, e, i int32
	var x, y, z int32
	var A, B, C, j, D, E, F, G, k, H, l, I, n, o, J float64
	_ = s
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 777651073581059
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == p {
		goto a
	}
	s = Fn3413(m, g, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181062
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181063
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = Fn22911(m, 83108672)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181064
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	B = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181065
	C = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = base.F64_add(A, base.F64_mul(B, float64(0.5)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = float64(0)
	D = *(*float64)(unsafe.Add(a, uint32(c)+16))
	E = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181067
	if h == 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+24))
	Fn14176(m, h, E, F, D)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181068
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181072
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83108672)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181073
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(e)+24))
	k = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181074
	H = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	l = base.F64_add(H, base.F64_mul(G, float64(0.5)))
	I = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(k, I)
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = k
	n = *(*float64)(unsafe.Add(a, uint32(d)+8))
	o = *(*float64)(unsafe.Add(a, uint32(d)+24))
	if base.F64_eq(n, o) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181076
	J = *(*float64)(unsafe.Add(a, uint32(d)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto a
	}
	Fn14176(m, i, n, o, J)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181077
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn14317(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, j, w, x, y, e, z, A, B, C, d, k, D int32
	var f, E, c, F, G, H, I, J, K, L, N, O, P, Q, i, g int32
	var R, l, S, T, U, n, V, o, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, h, af, ag, ah, ai, p, q, aj, ak, al, am, r, an, ao int32
	var s int64
	_, _, _ = t, af, ah
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 474039835426820
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	j = *(*int32)(unsafe.Add(a, _consts[100]))
	if j&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = j | 1
	Fn14316(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110372
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110373
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	x = Fn1732(m, l0, 38)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		r = l0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110374
	e = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110375
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110376
	B = Fn1709(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 1 {
		goto h
	}
	d = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110377
	k = Fn1702(m, l0, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 38 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110378
	f = Fn1730(m, l0, 59, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	if 10 < f-d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110379
	c = Fn1706(m, l0, d+1, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110380
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110381
	G = *(*int32)(unsafe.Add(a, _consts[101]))
	H = Fn1952(m, c, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110382
	J = *(*int32)(unsafe.Add(a, _consts[102]))
	K = Fn1952(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110383
	N = *(*int32)(unsafe.Add(a, _consts[29]))
	O = Fn1952(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110385
	Q = 0
	i = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == Q {
		goto c
	}
	g = Fn3383(m, i, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110386
	if g == l {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if U&-2 == 738 {
		o = g
		goto k
	}
	n = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
k:
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	h = W
e:
	if h == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110391
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	af = Fn2224(m, e, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110376
	q = p + 1
	aj = Fn1709(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if q < aj {
		d = q
		goto i
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 110393
	al = Fn1573(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = al
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 32
	return r
a:
	return 0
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110392
	ah = Fn1586(m, e, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	p = d
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110390
	ab = Fn1709(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn21099(m, c, 2, ab, 16, -1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = ad
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110388
	X = Fn1709(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn21099(m, c, 1, X, 10, -1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
	goto e
}
func Fn14914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, u, b, v, w, x, y, d, z, k, A, B, C, c, D, l int32
	var e, E, F, n, G, H, I, f, J, K, o, L, N, O, g, P int32
	var Q, p, R, S, T, h, U, V, q, W, X, r, Y, Z, aa, ab int32
	var i, ac, s, ad, ae, af, ag, ah, ai, aj int32
	var t int64
	j = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154779
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154780
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154781
	c = Fn22911(m, 83168544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154782
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	e = Fn22911(m, 82645600)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154783
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3393(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154784
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	f = Fn22911(m, 82645600)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154785
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3393(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154786
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	g = Fn22911(m, 82645600)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154787
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn3393(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	T = base.I32_div_s(c-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	h = Fn22911(m, 82645600)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154789
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn3393(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	r = 2048
	Y = base.I32_div_s(c-X, r)
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = base.I32_div_s(l0-aa, r)
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154790
	i = Fn22911(m, 83162200)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 154791
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	Fn14716(m, i, s, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = base.I32_div_s(l0-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 32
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
a:
	return
}
func Fn14960(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, b, x, i, e, y, z, A, B, c, C, D, E, F, G int32
	var H, j, I, J, K, f, L, N, O, p, q, P, k, Q, R, S int32
	var g, T, U, V, W, d, X, Y, Z, aa, ab, ac, l, ad, ae, af int32
	var h, ag, ah, ai, aj, r, ak, s, t, n, al, am, an, ao, ap, o int32
	var aq, ar, as, at, au, u, av, aw int32
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 562550521462787
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == v {
		goto b
	}
	e = Fn4308(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130981
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+224))
	c = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130982
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130983
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+108))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	u = 2147483647
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = av
	m.G0 = b + 32
	return u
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
	return 0
c:
	j = 2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130984
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+104))
	f = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130987
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if base.B2i32(uint32(p+-809) < 3091)&base.B2i32(uint32(p+-3896) < 4294964241) != 0 {
		k = f
		goto f
	}
	q = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	k = q
f:
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+132))
	g = m.T0[S].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130989
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+224))
	d = m.T0[W].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130990
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130991
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+108))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		o = j
		goto g
	}
	l = j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130992
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+104))
	h = m.T0[af].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130994
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+16))
	if aj&-2 == 738 {
		s = h
		goto i
	}
	r = Fn25607(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	s = r
i:
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130995
	if l < t {
		goto j
	}
	n = t
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130991
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+108))
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		l = n
		goto h
	}
	o = n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130983
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+108))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		j = o
		goto e
	}
	u = o
	goto d
j:
	n = l
	goto k
}
func Fn16149(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, b, x, j, y, d, z, A, B, C, D, E, F, g, G int32
	var H, I, J, h, K, k, L, N, O, P, Q, e, R, S, T, i int32
	var U, V, W, X, Y, Z, f, c, aa, l, ab, ac, n, ad, ae, af int32
	var ag, ah, o, ai, aj, ak, al, p, am, an int32
	var q int64
	var r, s, t, u float64
	_ = ab
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 780335428141061
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	if j&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = j | 1
	Fn16080(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181687
	d = Fn22911(m, 82646704)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181688
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181689
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181690
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+116))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 2 {
		goto f
	}
	g = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181691
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+100))
	h = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, g+-1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181692
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	k = 0
	if h == k {
		e = k
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if uint32(O+-4653) < 2 {
		e = h
		goto c
	}
	P = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181693
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+100))
	i = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		f = G
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if uint32(X+-4653) < 2 {
		f = i
		goto d
	}
	Y = Fn25607(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181695
	c = Fn22911(m, 83104688)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181696
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if e == 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181697
	s = *(*float64)(unsafe.Add(a, uint32(e)+16))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if f == l {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181698
	u = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = t
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181700
	if d == 0 {
		goto b
	}
	ab = Fn3413(m, d, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181690
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	n = g + 1
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+116))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if n < ag {
		g = n
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181702
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if d == o {
		goto b
	}
	ai = Fn3474(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		p = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181703
	ak = Fn13629(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	p = ak
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 48
	return p
a:
	return 0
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
func Fn16160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, q, y, z, A, B, C, D, E, i, d, F, G int32
	var H, e, I, r, J, K, L, N, O, j, P, Q, R, S, f, T int32
	var U, V, W, X, Y, k, l, Z, c, aa, ab, ac, n, g, ad, ae int32
	var af, ag, ah, ai, h, aj, ak, al, am, o, an, ao, p, s, ap, aq int32
	var ar, as, at, t, au, av int32
	var u int64
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 780193694220292
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	q = *(*int32)(unsafe.Add(a, _consts[104]))
	if q&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = q | 1
	Fn16080(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181654
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181655
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+116))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 2 {
		t = z
		goto g
	}
	i = 0
	d = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181656
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+100))
	e = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l0, d+-1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181657
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	r = 0
	if e == r {
		j = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if uint32(L+-4653) < 2 {
		j = e
		goto c
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181658
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+100))
	f = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181660
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		k = P
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if uint32(W+-4653) < 2 {
		k = f
		goto d
	}
	X = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = X
d:
	l = Fn13525(m, j, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181662
	if l1 == 0 {
		goto b
	}
	c = Fn3477(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181663
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181664
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(ab < ac) == 0 {
		p = i
		goto i
	}
	n = i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181665
	g = Fn3478(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181666
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto k
	}
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181667
	aj = Fn16161(m, l, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181668
	al = Fn16161(m, h, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		o = n
		goto m
	}
l:
	o = n + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181664
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if an < ao {
		n = o
		goto j
	}
	p = o
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 181655
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	s = d + 1
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+116))
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if s < as {
		i = p
		d = s
		goto h
	}
	t = p
g:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = au
	m.G0 = b + 32
	return t
a:
	return 0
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
k:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+16))
	if uint32(ag+-7109) < 2 {
		h = g
		goto e
	}
	ah = Fn25607(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = ah
	goto e
}
func Fn16577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var j, p, b, q, e, r, s, t, u, v, w, x, y, z, A, B int32
	var C, c, D, k, E, F, G, H, I, f, l, J, K, L, N, O int32
	var n, P, Q, R, S, d, T, o, U, V, W, X, Y, g, Z, aa int32
	var ab, ac, ad, h, ae, af, ag, i, ah, ai, aj, ak int32
	j = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104362
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	e = Fn22911(m, 82646704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104363
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn3419(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104364
	x = Fn12279(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l9
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104365
	c = Fn4163(m, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104366
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = 0
	if c == k {
		f = k
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-1) < 2 {
		f = c
		goto b
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
b:
	l = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = base.I32_div_s(l0-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104367
	if l3 == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104368
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	N = Fn1709(m, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if N == n {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104369
	P = Fn12477(m, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104370
	if l4 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104371
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	R = Fn12493(m, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104372
	d = Fn4163(m, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104373
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = 0
	if d == o {
		g = o
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if W&-2 == 522 {
		g = d
		goto e
	}
	X = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = X
e:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = base.I32_div_s(l0-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return
a:
	return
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104377
	i = Fn22911(m, 82573472)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104378
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1610(m, i)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104379
	Fn22925(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104374
	h = Fn22911(m, 82573472)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104375
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1610(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104376
	Fn22925(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16980(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var A, B, b, C, e, p, D, E, F, G, H, I, J, K, L, N int32
	var O, P, q, Q, r, R, S, h, l, T, c, f, g, U, V, s int32
	var i, t, W, X, u, Y, j, Z, k, aa, v, n, ab, w, x, ac int32
	var o, y, ad, ae, af, ag, ah, ai int32
	var z int64
	var d float64
	_ = ae
	A = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 136275
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136276
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136277
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+100))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if base.B2i32(K&-2 == 4952) == 0 {
		d = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136280
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(O+L<<3)+16))
	if P&-2 == 4952 {
		r = l1
		goto g
	}
	q = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	r = q
g:
	R = *(*int32)(unsafe.Add(a, uint32(r)+12))
	S = *(*int32)(unsafe.Add(a, _consts[105]))
	if base.B2i32(R == S) == 0 {
		d = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136281
	h = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	l = Fn1980(m, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136282
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if h == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if l == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136283
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		goto b
	}
	f = c
	g = 0
i:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U <= g {
		d = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136284
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if V <= g {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+g<<2)))
	if s == 0 {
		j = f
		goto j
	}
	i = s
k:
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136286
	W = Fn1987(m, l, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u != 0 {
		i = u
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j = Y
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136283
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j != 0 {
		f = j
		g = g + 1
		goto i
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
e:
	Fn22930(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 48
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136289
	o = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	y = Fn1980(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136291
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	if o == 0 {
		goto b
	}
	ae = Fn3462(m, o, l1, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
f:
	d = base.F64_add(l2, float64(5))
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z < 1 {
		d = l2
		goto c
	}
	k = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136288
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa <= k {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+k<<2)))
	if v == 0 {
		goto m
	}
	n = v
n:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if w != 0 {
		n = w
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 136287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	x = k + 1
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x < ac {
		k = x
		goto l
	}
	d = l2
	goto c
}
func Fn18618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, d, y, z, A, f, B, C, D, E, o, F, e int32
	var G, H, i, I, J, K, c, L, N, O, P, Q, R, S, T, U int32
	var g, V, W, X, Y, p, Z, j, aa, ab, ac, ad, ae, af, h, ag int32
	var k, l, ah, ai, q, r, aj, ak, al, am, s, t, u, v float64
	n = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173889
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if l0 == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173890
	if l1 == 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173892
	if l2 == 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	d = Fn3477(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173893
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	q = base.F64_add(k, ah)
	r = base.F64_add(l, ai)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173894
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(z < A) == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173901
	f = Fn3478(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173903
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-7109) < 2 {
		e = f
		goto i
	}
	o = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	e = o
i:
	aj = *(*float64)(unsafe.Add(a, uint32(e)+24))
	if base.F64_lt(l, aj) == 0 {
		goto c
	}
	ak = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_gt(r, ak) == 0 {
		goto c
	}
	al = *(*float64)(unsafe.Add(a, uint32(e)+32))
	if base.F64_lt(k, al) == 0 {
		goto c
	}
	am = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_gt(q, am) != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173894
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G < H {
		goto h
	}
g:
	i = 1
	if l3 == 0 {
		h = i
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173895
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+224))
	c = m.T0[K].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173896
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173897
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+108))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		h = i
		goto d
	}
	s = float64(2)
	t = float64(-2)
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173898
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+104))
	g = m.T0[U].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173900
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if uint32(Y+-4653) < 2 {
		j = g
		goto k
	}
	p = Fn25607(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	j = p
k:
	u = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_ge(u, base.F64_add(l, t)) == 0 {
		goto e
	}
	if base.F64_le(u, base.F64_add(r, s)) == 0 {
		goto e
	}
	v = *(*float64)(unsafe.Add(a, uint32(j)+16))
	if base.F64_ge(v, base.F64_add(k, t)) == 0 {
		goto e
	}
	if base.F64_le(v, base.F64_add(q, s)) != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173897
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+108))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad != 0 {
		goto j
	}
	h = i
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 32
	return h
f:
	h = 0
	goto d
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
b:
	return 0
}
func Fn18841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, z, n, A, d, B, i, C, e, D, c int32
	var E, j, k, F, o, G, l, H, p, q, I, J, K, L, f, N int32
	var O, P, Q, R, g, h, S, T, U, V, r, W, X, Y, Z, aa int32
	var ab, ac int32
	var s int64
	var ad, ae, af, t float64
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 734946213756932
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if l1 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171119
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+184))
	n = m.T0[z].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171120
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	d = Fn13616(m, l0, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171121
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171122
	ae = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	i = Fn13684(m, ad, ae)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	e = Fn13685(m, i, float64(25))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171125
	if e == 0 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171126
	c = Fn18840(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171128
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	k = Fn17649(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171129
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	o = Fn18581(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171131
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if k == 0 {
		goto b
	}
	l = Fn17680(m, k, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171133
	if l == p {
		goto b
	}
	q = Fn18269(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171134
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171135
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	f = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171137
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+120))
	m.T0[Q].(func(*base.Module, int32, int32))(m, f, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171138
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn22911(m, 83039216)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171139
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	t = float64(10)
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = t
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171140
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+192))
	r = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171142
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if g == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+148))
	m.T0[Z].(func(*base.Module, int32, int32))(m, g, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return c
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
func Fn20756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, d, o, p, e, q, r, f, s, c, t, u int32
	var v, w, x, y, z, A, B, C, D, h, E, F, G, H, I, J int32
	var i, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var g int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = w, C, E, H, L, P, S, U, X, aa, ac, af, ah
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 331623014858758
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77213
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[106]))
	d = Fn15667(m, l2, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77214
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	e = Fn15668(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77215
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	r = *(*int32)(unsafe.Add(a, _consts[108]))
	f = Fn15668(m, l2, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77217
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77218
	v = *(*int32)(unsafe.Add(a, _consts[109]))
	w = Fn1723(m, c, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77219
	y = *(*int32)(unsafe.Add(a, _consts[110]))
	z = Fn15667(m, l2, y, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77220
	B = *(*int32)(unsafe.Add(a, _consts[111]))
	C = Fn1723(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77221
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	E = Fn1723(m, c, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77222
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	G = *(*int32)(unsafe.Add(a, _consts[112]))
	H = Fn1723(m, c, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77223
	J = *(*int32)(unsafe.Add(a, _consts[113]))
	i = Fn15667(m, l2, J, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77224
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	L = Fn1723(m, c, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 77225
	O = *(*int32)(unsafe.Add(a, _consts[114]))
	P = Fn1723(m, c, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77226
	R = *(*int32)(unsafe.Add(a, _consts[115]))
	S = Fn1723(m, c, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77227
	U = Fn1723(m, c, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = *(*int32)(unsafe.Add(a, _consts[49]))
	X = Fn1723(m, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77229
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, _consts[116]))
	aa = Fn1723(m, c, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77230
	ac = Fn1723(m, c, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77231
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, _consts[117]))
	af = Fn1723(m, c, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77232
	ah = Fn1723(m, c, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77233
	aj = Fn1573(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = b + 48
	return aj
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
func Fn20761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, e, p, q, h, r, s, i, t, u, f, v int32
	var w, d, x, c, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, j, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var g int64
	_, _, _, _, _, _, _, _, _, _, _, _ = B, D, G, I, L, O, R, U, W, ab, ad, ag
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 336545047379974
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l2 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78359
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	e = Fn15667(m, l2, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78360
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[119]))
	h = Fn20715(m, q, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78361
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	s = *(*int32)(unsafe.Add(a, _consts[120]))
	i = Fn20715(m, s, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	u = *(*int32)(unsafe.Add(a, _consts[121]))
	f = Fn15668(m, l2, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78363
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	w = *(*int32)(unsafe.Add(a, _consts[122]))
	d = Fn15667(m, l2, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78364
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78365
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn1584(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78366
	A = *(*int32)(unsafe.Add(a, _consts[123]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78367
	D = Fn1723(m, c, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78368
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	F = *(*int32)(unsafe.Add(a, _consts[124]))
	G = Fn1723(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78369
	I = Fn1723(m, c, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78370
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	K = *(*int32)(unsafe.Add(a, _consts[125]))
	L = Fn1723(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78371
	O = Fn1723(m, c, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[114]))
	R = Fn1723(m, c, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	if f == 0 {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78373
	T = *(*int32)(unsafe.Add(a, _consts[126]))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78374
	W = Fn1723(m, c, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78375
	Y = Fn1708(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78376
	aa = *(*int32)(unsafe.Add(a, _consts[127]))
	ab = Fn1723(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78377
	ad = Fn1723(m, c, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 78378
	af = *(*int32)(unsafe.Add(a, _consts[49]))
	ag = Fn1723(m, c, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 78379
	ai = Fn1573(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	m.G0 = b + 48
	return ai
c:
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
}
func Fn20793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, h, o, p, i, q, r, e, s, t, f, u int32
	var v, d, w, c, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var g int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = A, C, F, H, K, O, Q, T, W, Y, ad, af, ai
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 335814902939654
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l2 == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78189
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	h = Fn15667(m, l2, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78190
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	p = *(*int32)(unsafe.Add(a, _consts[128]))
	i = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78191
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	r = *(*int32)(unsafe.Add(a, _consts[129]))
	e = Fn15667(m, l2, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	f = Fn15667(m, l2, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78193
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	d = Fn15667(m, l2, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78194
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78195
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn1584(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78196
	z = *(*int32)(unsafe.Add(a, _consts[132]))
	A = Fn1723(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78197
	C = Fn1723(m, c, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78198
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	E = *(*int32)(unsafe.Add(a, _consts[133]))
	F = Fn1723(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78199
	H = Fn1723(m, c, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = *(*int32)(unsafe.Add(a, _consts[114]))
	K = Fn1723(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78201
	N = *(*int32)(unsafe.Add(a, _consts[127]))
	O = Fn1723(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78202
	Q = Fn1723(m, c, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	S = *(*int32)(unsafe.Add(a, _consts[49]))
	T = Fn1723(m, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	V = *(*int32)(unsafe.Add(a, _consts[116]))
	W = Fn1723(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78205
	Y = Fn1723(m, c, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78206
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	aa = Fn1708(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78207
	ac = *(*int32)(unsafe.Add(a, _consts[134]))
	ad = Fn1723(m, c, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78208
	af = Fn1723(m, c, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 78209
	ah = *(*int32)(unsafe.Add(a, _consts[135]))
	ai = Fn1723(m, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 78210
	ak = Fn1573(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 48
	return ak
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
a:
	return 0
}
func Fn20798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, b, r, f, g, s, h, t, j, d, u, k, v, l, w int32
	var x, n, y, z, i, A, B, C, D, E, o, c, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, p, al, am int32
	_, _, _, _, _, _, _, _, _, _ = I, K, O, Q, T, W, Y, ab, ae, ag
	e = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 78237
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78238
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	g = Fn20799(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78240
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	h = Fn19197(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78241
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78243
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if f == 0 {
		goto b
	}
	d = Fn15613(m, f, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78244
	v = *(*int32)(unsafe.Add(a, _consts[113]))
	l = Fn15667(m, d, v, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78245
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	x = *(*int32)(unsafe.Add(a, _consts[128]))
	n = Fn15667(m, d, x, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78246
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	z = *(*int32)(unsafe.Add(a, _consts[130]))
	i = Fn15667(m, d, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78247
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	B = Fn20800(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 3 {
		o = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78248
	D = Fn20800(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = D + -2
d:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 78249
	c = Fn22911(m, 82569200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78250
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn1584(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78251
	H = *(*int32)(unsafe.Add(a, _consts[132]))
	I = Fn1723(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78252
	K = Fn1723(m, c, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78253
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	N = *(*int32)(unsafe.Add(a, _consts[133]))
	O = Fn1723(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78254
	Q = Fn1723(m, c, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78255
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = *(*int32)(unsafe.Add(a, _consts[114]))
	T = Fn1723(m, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78256
	V = *(*int32)(unsafe.Add(a, _consts[136]))
	W = Fn1723(m, c, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78257
	Y = Fn1626(m, c, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78258
	aa = *(*int32)(unsafe.Add(a, _consts[137]))
	ab = Fn1723(m, c, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78259
	ad = *(*int32)(unsafe.Add(a, _consts[116]))
	ae = Fn1723(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78260
	ag = Fn1723(m, c, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 78261
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ai = Fn1573(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = ai
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = b + 32
	return p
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
c:
	ak = *(*int32)(unsafe.Add(a, _consts[138]))
	p = ak
	goto f
}
func Fn20816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, w, b, x, y, z, A, B, C, c, D, f, E, g, F, n int32
	var G, o, H, p, I, q, J, r, K, d, L, N, O, h, P, i int32
	var Q, s, R, S, t, T, U, V, W, u, X, Y, e, Z, aa, ab int32
	var j, ac, ad, ae, v, af, ag, ah, k, ai, aj int32
	_, _ = R, ad
	l = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78822
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	if l1 == l {
		c = l
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if A&-2 == 1466 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78823
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78824
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	D = *(*int32)(unsafe.Add(a, _consts[139]))
	f = Fn15667(m, l3, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78826
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	g = Fn20624(m, c, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78827
	G = *(*int32)(unsafe.Add(a, _consts[140]))
	o = Fn15667(m, l3, G, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78828
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn21101(m, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78829
	J = *(*int32)(unsafe.Add(a, _consts[140]))
	r = Fn15667(m, l3, J, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78830
	d = Fn22911(m, 82569200)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78831
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78832
	O = *(*int32)(unsafe.Add(a, _consts[141]))
	h = Fn1572(m, d, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78834
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78836
	if i == s {
		goto b
	}
	R = Fn1586(m, i, 34)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78837
	t = Fn1573(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78838
	U = Fn8458(m, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = U
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 32
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78840
	e = Fn22911(m, 82569200)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78841
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78842
	ab = *(*int32)(unsafe.Add(a, _consts[142]))
	j = Fn1572(m, e, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78844
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	ad = Fn1572(m, j, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78845
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	v = Fn1573(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 78846
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	ag = Fn8458(m, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = ag
	goto d
f:
	W = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 78839
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	X = Fn8460(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = X
	goto d
}
func Fn21082(m *base.Module, l0 int32) {
	a := m.M
	var f, B, b, i, j, o, g, p, q, r, C, D, E, F, G, H int32
	var s, t, e, c, h, d, k, I, J, K, L, N, O, P, Q, u int32
	var R, v, S, T, U, V, W, X, w, x, y, l, z, A, Y, n int32
	var Z, aa, ab, ac int32
	var ad int64
	_ = C
	f = 0
	B = m.G0
	b = B - 208
	m.G0 = b
	i = b + 188
	j = b + 192
	o = -1
	g = f
	p = f
	q = f
	r = f
d:
	if o == 1 {
		e = g
		c = p
		h = q
		d = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 17107
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	E = Fn25522(m, 83436656)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	Fn1612(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	s = b + 8
	t = b + 4
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	e = b + 180
	c = i
	h = 0
	d = j
e:
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 17108
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	k = Fn1696(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 17110
	if k != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	X = int32(m.ExcTag)
	ad = int64(m.ExcVals[0])
	m.ExcPending = 0
	if X == 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(Q)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if h != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	R = 0
	v = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = 17112
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	S = Fn25522(m, 83436656)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn1614(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 17113
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn22925(m, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn1794(m, k, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 17111
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	L = Fn25522(m, 83436656)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn1614(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 208
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn95(m, u, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	w = int32(ad)
	m.G0 = b
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(w+x)))
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	z = b + x
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if A == 0 {
		goto c
	}
	if z == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y == z {
		goto l
	}
	n = 0
m:
	if n != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(b)+204))
		aa = *(*int32)(unsafe.Add(a, uint32(b)+200))
		ab = *(*int32)(unsafe.Add(a, uint32(b)+196))
		o = n
		g = ab
		p = aa
		q = y
		r = Z
		goto d
	}
	Fn95(m, l, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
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
	n = A
	goto m
}
func Fn21196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, p, b, q, e, r, c, s, t, u, v, w, k, x, y, f int32
	var z, A, B, l, C, D, n, E, F, g, G, H, h, I, J, K int32
	var L, N, O, P, i, Q, R, S, T, o, U, V, W, d, X, Y int32
	j = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 98019
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98020
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = Fn1953(m, l1, 9, 32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98022
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = Fn1953(m, e, 160, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98023
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98024
	u = *(*int32)(unsafe.Add(a, _consts[143]))
	v = Fn2174(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98025
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	x = Fn2169(m, c, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if x != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98026
	f = Fn2179(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98028
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	A = Fn1709(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98029
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	C = Fn1952(m, c, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if C == n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98030
	E = Fn1709(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98032
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	G = Fn1709(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = E - G
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
	return d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98041
	o = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(l0-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
	d = o
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98040
	S = Fn1709(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = S + -1
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98037
	O = Fn1709(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98039
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	Q = Fn1709(m, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = O - Q
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98036
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	L = Fn1709(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L + -1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98033
	h = Fn2179(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98035
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	J = Fn1709(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J + -1
	goto c
}
func Fn21362(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, v, b, w, i, x, y, z, c, A, B, j, C, f, D, E int32
	var g, F, o, G, H, I, J, K, h, p, L, q, N, O, P, Q int32
	var k, R, S, d, T, U, V, W, l, r, X, s, Y, Z, aa, t int32
	var ab, ac, ad, ae, e, af, ag int32
	var u int64
	_, _ = O, Z
	n = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 121311351275525
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	if l0 == n {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, _consts[144]))
	if i == x {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[145]))
	if i == y {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[146]))
	if i != z {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28246
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn22911(m, 82673568)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28247
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn4057(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28248
	j = Fn21353(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28250
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	f = Fn4107(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28251
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28252
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if base.B2i32(E != 0) == 0 {
		e = c
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28254
	g = Fn4100(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28255
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	o = 0
	if g == o {
		h = o
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-1) < 2 {
		h = g
		goto d
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28256
	p = Fn21352(m, l0, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28257
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn21362(m, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28259
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	if c == 0 {
		goto b
	}
	O = Fn4068(m, c, h, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28252
	Q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if Q != 0 {
		goto h
	}
	e = c
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	m.G0 = b + 48
	return e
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28269
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	ad = Fn21343(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = ad
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28262
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	d = Fn22911(m, 82646704)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28263
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn3419(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28264
	V = Fn21354(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 1 {
		e = d
		goto c
	}
	l = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28265
	r = Fn21350(m, l0, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	s = Fn21362(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if d == 0 {
		goto b
	}
	Z = Fn3413(m, d, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28264
	t = l + 1
	ab = Fn21354(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if t < ab {
		l = t
		goto i
	}
	e = d
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28260
	k = Fn22911(m, 82673568)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28261
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn4057(m, k)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		e = k
		goto c
	}
a:
	return 0
}
func Fn21568(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, b, q, r, s, t, u, v, w, x, y, h, i, z, d int32
	var A, B, f, C, k, D, E, F, G, H, e, j, g, I, J, K int32
	var L, N, O, c, P, l, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var n int64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 403052615958532
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if l2 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93844
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+128))
	m.T0[t].(func(*base.Module, int32, int32))(m, l2, 60)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93845
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+128))
	m.T0[x].(func(*base.Module, int32, int32))(m, l2, 60)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93847
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	i = Fn4073(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93849
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	d = Fn4107(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93850
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93851
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if base.B2i32(B != 0) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93853
	f = Fn4100(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93854
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	k = 0
	if f == k {
		e = k
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if F&-2 == 3902 {
		e = f
		goto c
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93856
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	g = Fn4067(m, j, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93857
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto g
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93859
	if e == 0 {
		goto b
	}
	Fn21696(m, e, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93860
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if c == l {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 4294967291 < uint32(Q+-7) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93861
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+128))
	m.T0[T].(func(*base.Module, int32, int32))(m, l2, 32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93862
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+212))
	m.T0[X].(func(*base.Module, int32, int32, int32))(m, c, l1, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93851
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Z != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93863
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+128))
	m.T0[ad].(func(*base.Module, int32, int32))(m, l2, 62)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93864
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+128))
	m.T0[ah].(func(*base.Module, int32, int32))(m, l2, 62)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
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
g:
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if uint32(L+-3901) < 48 {
		c = g
		goto d
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto d
}
func Fn22256(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var z, ag, b, ah, p, ai, aj, ak, al, am, d, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, q, aD, e, aE, aF, i, A, B, C, aG, D, E, aH, c float32
	var r, F, G, H, I, f, J, j, K, L, N, s, O, P, Q, R float32
	var g, S, k, T, U, V, W, X, Y float32
	var l, u, t, h, n, v, Z, aa, ab, w, x, ac, ad, o, y, ae float64
	var af float64
	z = 0
	ag = m.G0
	b = ag - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 910614671130626
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == z {
		goto g
	}
	aB = *(*float32)(unsafe.Add(a, uint32(l0)+64))
	aC = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+100))
	m.T0[ak].(func(*base.Module, int32, int32, float32, float32))(m, p, l1, base.F32_add(base.F32_add(l2, aB), aC), l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212020
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212021
	Fn14080(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	*(*float32)(unsafe.Add(a, uint32(l1)+76)) = q
	aD = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	e = base.F32_sub(aD, q)
	aE = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	aF = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	i = base.F32_sub(base.F32_add(aE, aF), q)
	if base.F32_ne(e, e) != 0 {
		B = e
		goto h
	}
	if base.F32_ne(e, float32(0)) != 0 {
		goto b
	}
	if base.F32_ne(i, float32(0)) != 0 {
		goto b
	}
	if base.F32_ne(base.F32_div(float32(1), i), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto b
	}
	C = i
m:
	aG = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	D = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	aH = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	c = base.F32_mul(C, float32(0.5))
	r = float32(0)
	if base.F32_ne(c, c) != 0 {
		G = c
		goto i
	}
	if base.F32_ne(base.F32_div(float32(1), c), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto c
	}
	if base.F32_ne(c, float32(0)) != 0 {
		goto c
	}
	if base.F32_ne(r, float32(0)) != 0 {
		goto c
	}
	H = r
n:
	I = float32(0.5)
	f = base.F32_mul(H, I)
	J = base.F32_sub(aH, E)
	j = base.F32_mul(J, I)
	if base.F32_ne(f, f) != 0 {
		L = f
		goto j
	}
	if base.F32_ne(f, float32(0)) != 0 {
		goto d
	}
	if base.F32_ne(j, float32(0)) != 0 {
		goto d
	}
	if base.F32_ne(base.F32_div(float32(1), j), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto d
	}
	N = j
o:
	s = float32(0)
	if base.F32_ne(c, c) != 0 {
		P = c
		goto k
	}
	if base.F32_ne(base.F32_div(float32(1), c), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto e
	}
	if base.F32_ne(c, float32(0)) != 0 {
		goto e
	}
	if base.F32_ne(s, float32(0)) != 0 {
		goto e
	}
	Q = s
p:
	R = float32(0.5)
	g = base.F32_mul(Q, R)
	S = base.F32_sub(base.F32_add(D, aG), E)
	k = base.F32_mul(S, R)
	if base.F32_ne(g, g) != 0 {
		U = g
		goto l
	}
	if base.F32_ne(g, float32(0)) != 0 {
		goto f
	}
	if base.F32_ne(k, float32(0)) != 0 {
		goto f
	}
	if base.F32_ne(base.F32_div(float32(1), k), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto f
	}
	V = k
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212022
	d = Fn12007(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212023
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	W = base.F32_mul(q, float32(0.5))
	X = base.F32_add(l2, W)
	l = base.F64_promote_f32(X)
	u = base.F64_promote_f32(N)
	t = base.F64_add(l, u)
	Y = base.F32_add(W, base.F32_sub(l3, D))
	h = base.F64_promote_f32(Y)
	Fn14085(m, l1, d, t, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212024
	n = base.F64_promote_f32(base.F32_add(X, J))
	v = base.F64_sub(n, u)
	Fn14086(m, l1, d, v, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212025
	Z = float64(0.5522847498307936)
	aa = base.F64_mul(u, Z)
	ab = base.F64_add(v, aa)
	w = base.F64_promote_f32(V)
	x = base.F64_add(h, w)
	ac = base.F64_mul(w, Z)
	ad = base.F64_sub(x, ac)
	Fn14094(m, l1, d, ab, h, n, ad, n, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212026
	o = base.F64_promote_f32(base.F32_add(Y, S))
	y = base.F64_sub(o, w)
	Fn14086(m, l1, d, n, y)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212027
	ae = base.F64_add(y, ac)
	Fn14094(m, l1, d, n, ae, ab, o, v, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212028
	Fn14086(m, l1, d, t, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212029
	af = base.F64_sub(t, aa)
	Fn14094(m, l1, d, af, o, l, ae, l, y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212030
	Fn14086(m, l1, d, l, x)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212031
	Fn14094(m, l1, d, l, ad, af, h, t, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212032
	Fn14088(m, l1, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 212033
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn14081(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = az
	m.G0 = b + 32
	return
g:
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
h:
	C = B
	goto m
b:
	if base.F32_le(e, i) != 0 {
		goto r
	}
	A = i
s:
	B = A
	goto h
r:
	A = e
	goto s
i:
	H = G
	goto n
c:
	if base.F32_ge(c, r) != 0 {
		goto t
	}
	F = r
u:
	G = F
	goto i
t:
	F = c
	goto u
j:
	N = L
	goto o
d:
	if base.F32_le(f, j) != 0 {
		goto v
	}
	K = j
w:
	L = K
	goto j
v:
	K = f
	goto w
k:
	Q = P
	goto p
e:
	if base.F32_ge(c, s) != 0 {
		goto x
	}
	O = s
y:
	P = O
	goto k
x:
	O = c
	goto y
l:
	V = U
	goto q
f:
	if base.F32_le(g, k) != 0 {
		goto z
	}
	T = k
A:
	U = T
	goto l
z:
	T = g
	goto A
}
func Fn22463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, l, v, f, w, i, x, y, z, A, n, B, C int32
	var g, D, d, E, F, G, H, I, J, K, L, N, h, O, P, e int32
	var Q, c, R, j, o, S, k, T, U, V, W, X, Y, p, Z, aa int32
	var ab, ac, ad, ae, af int32
	var q int64
	var r float32
	_ = s
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 854788686217220
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	if l&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = l | 1
	Fn22516(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199022
	f = Fn22911(m, 83493472)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199023
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	i = Fn22911(m, 83490080)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199024
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	r = float32(0)
	Fn22236(m, i, 1, float32(-0.1), r, r)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199025
	Fn22288(m, f, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199026
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[148]))
	n = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199027
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	Fn22522(m, f, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199028
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	g = Fn22911(m, 83495008)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199029
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	d = Fn22911(m, 83487616)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199030
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	F = 114
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = base.I32_div_s(d-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 199031
	Fn22525(m, g, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199032
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22526(m, g, 1, float32(-0.1))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199033
	h = Fn22911(m, 83493472)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199034
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn22288(m, h, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199035
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83496800)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199036
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 83476224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199037
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199038
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199039
	o = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	S = 104
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(S)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199040
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 886180602183680
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
	p = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = base.I32_div_s(e-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199041
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn22522(m, h, e)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		m.G0 = b + 48
		return h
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
func Fn22464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, l, v, f, w, i, x, y, z, A, n, B, C int32
	var g, D, d, E, F, G, H, I, J, K, L, N, h, O, P, e int32
	var Q, c, R, j, o, S, k, T, U, V, W, X, Y, p, Z, aa int32
	var ab, ac, ad, ae, af int32
	var q int64
	var r float32
	_ = s
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 854878880530436
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	if l&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = l | 1
	Fn22516(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199043
	f = Fn22911(m, 83493472)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199044
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	i = Fn22911(m, 83490080)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	r = float32(0)
	Fn22236(m, i, 1, float32(0.28), r, r)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199046
	Fn22288(m, f, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199047
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[149]))
	n = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199048
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	Fn22522(m, f, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199049
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	g = Fn22911(m, 83495008)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199050
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	d = Fn22911(m, 83487616)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199051
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	F = 114
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = base.I32_div_s(d-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 199052
	Fn22525(m, g, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199053
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22526(m, g, 1, float32(0.55))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199054
	h = Fn22911(m, 83493472)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199055
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn22288(m, h, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199056
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83496800)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199057
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 83476224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199058
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199059
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199060
	o = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	S = 72
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(S)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199061
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 886180602183680
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
	p = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = base.I32_div_s(e-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199062
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn22522(m, h, e)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		m.G0 = b + 48
		return h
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
func Fn22465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, l, v, f, w, i, x, y, z, A, n, B, C int32
	var g, D, d, E, F, G, H, I, J, K, L, N, h, O, P, e int32
	var Q, c, R, j, o, S, k, T, U, V, W, X, Y, p, Z, aa int32
	var ab, ac, ad, ae, af int32
	var q int64
	var r float32
	_ = s
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 854969074843652
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	if l&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = l | 1
	Fn22516(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199064
	f = Fn22911(m, 83493472)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199065
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	i = Fn22911(m, 83490080)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199066
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	r = float32(0)
	Fn22236(m, i, 1, float32(0.25), r, r)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199067
	Fn22288(m, f, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199068
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[148]))
	n = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199069
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	Fn22522(m, f, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199070
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	g = Fn22911(m, 83495008)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199071
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	d = Fn22911(m, 83487616)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199072
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	F = 114
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = base.I32_div_s(d-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 199073
	Fn22525(m, g, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199074
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22526(m, g, 1, float32(-0.1))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199075
	h = Fn22911(m, 83493472)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199076
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn22288(m, h, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199077
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83496800)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199078
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 83476224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199079
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199080
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199081
	o = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	S = 100
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(S)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199082
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 886180602183680
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
	p = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = base.I32_div_s(e-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199083
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn22522(m, h, e)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		m.G0 = b + 48
		return h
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
func Fn22466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, l, v, f, w, i, x, y, z, A, n, B, C int32
	var g, D, d, E, F, G, H, I, J, K, L, N, h, O, P, e int32
	var Q, c, R, j, o, S, k, T, U, V, W, X, Y, p, Z, aa int32
	var ab, ac, ad, ae, af int32
	var q int64
	var r float32
	_ = s
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 855059269156868
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	if l&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = l | 1
	Fn22516(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199085
	f = Fn22911(m, 83493472)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199086
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	i = Fn22911(m, 83490080)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199087
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	r = float32(0)
	Fn22236(m, i, 1, float32(-0.1), r, r)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199088
	Fn22288(m, f, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199089
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[148]))
	n = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199090
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	Fn22522(m, f, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199091
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	g = Fn22911(m, 83495008)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199092
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	d = Fn22911(m, 83487616)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199093
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	F = 114
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = base.I32_div_s(d-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(G)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 199094
	Fn22525(m, g, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199095
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22526(m, g, 1, float32(-0.55))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199096
	h = Fn22911(m, 83493472)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199097
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn22288(m, h, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199098
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83496800)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199099
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 83476224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199100
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199101
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199102
	o = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	S = 68
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(S)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199103
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 886180602183680
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
	p = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = base.I32_div_s(e-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 199104
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn22522(m, h, e)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		m.G0 = b + 48
		return h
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
func Fn22546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, w, h, x, y, z, A, B, i, C, D int32
	var d, E, F, G, H, c, I, J, j, K, L, N, k, O, P, Q int32
	var n, R, o, S, T, U, p, V, W, l, X, q, Y, e, Z, aa int32
	var ab, ac, ad, f, g, ae, af, ag, ah, ai, aj, ak, al int32
	_ = C
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if l1 == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if base.B2i32(w&-2 == 8146) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194345
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if z&-2 == 8146 {
		i = l1
		goto f
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194347
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if h == 0 {
		goto b
	}
	C = Fn3486(m, h, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto g
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if H&-2 != 8080 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194352
	k = d
i:
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if Q&-2 == 8080 {
		o = k
		goto j
	}
	n = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
j:
	Fn22522(m, o, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = T + U<<3
	V = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if V&-2 != 8136 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 194353
	W = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if W&-2 != 8136 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194354
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = l1
l:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(Y+-4) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194355
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto m
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194356
	g = Fn22911(m, 83475448)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194359
	if f == 0 {
		goto b
	}
	Fn22522(m, f, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	m.G0 = b + 32
	return l0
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
g:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = base.I32_div_s(l0-ai, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ah+aj))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194348
	c = Fn22911(m, 83493472)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22288(m, c, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = base.I32_div_s(l0-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194352
	if c == j {
		goto b
	}
	k = c
	goto i
k:
	l = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194354
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	q = l
	goto l
m:
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+16))
	if ab&-2 == 8080 {
		f = e
		goto d
	}
	ac = Fn25607(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = ac
	goto d
}
func Fn22839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, h, p, q, g, f, r, s, t, u, v, w, x int32
	var y, z, A, d, c, B, C, D, E, F, G, e, H, I, J, K int32
	var L, N, O, i, P, Q, R, S, T, U int32
	var j, V, W, X float32
	var k int64
	_, _, _ = s, C, I
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 207933
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207935
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = Fn22004(m, h, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 207936
	f = Fn22911(m, 83490600)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207937
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = k
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	d = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207939
	c = Fn22911(m, 83491128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207940
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 908690525782016
	Fn21921(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -36028799174836225
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207941
	Fn22244(m, c, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207942
	e = Fn22911(m, 83490600)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*float32)(unsafe.Add(a, uint32(e)+24)) = base.F32_mul(j, float32(3))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207944
	Fn22244(m, c, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207945
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn22911(m, 83483616)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207946
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207947
	V = *(*float32)(unsafe.Add(a, uint32(d)+20))
	Fn22110(m, i, j, V, float32(0))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207948
	Fn22244(m, c, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	W = *(*float32)(unsafe.Add(a, uint32(d)+28))
	*(*float32)(unsafe.Add(a, uint32(c)+28)) = base.F32_add(base.F32_mul(j, float32(5)), W)
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	X = *(*float32)(unsafe.Add(a, uint32(d)+24))
	*(*float32)(unsafe.Add(a, uint32(c)+24)) = X
	m.G0 = b + 48
	return c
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207938
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+100))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto d
}
func Fn23493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, A, o, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, g, P, p, d, e, q, h, r, s, Q, R, t, u, S int32
	var i, T, U, V, W, X, Y, Z, c, aa, ab, ac, ad, ae, j, v int32
	var af, k, w, l, f, ag, x, ah, n, ai, aj, ak int32
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 29708
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	o = *(*int32)(unsafe.Add(a, _consts[150]))
	if o&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = o | 1
	Fn23481(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	if l0 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if base.B2i32(uint32(E+-2497) < 2) == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-2497) < 2 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if base.B2i32(uint32(K+-2535) < 2) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29709
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if base.B2i32(uint32(O+-2535) < 2) == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	p = l1
k:
	d = *(*int32)(unsafe.Add(a, uint32(p)+8))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29711
	if d == e {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q < 1 {
		f = e
		goto c
	}
	h = (d + 15) & -4
	r = q
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29712
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29713
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Q = Fn23493(m, l0, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto m
	}
	t = r + -1
	if t == 0 {
		f = e
		goto c
	}
	h = h + 4
	r = t
	goto l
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29721
	x = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	ah = *(*int32)(unsafe.Add(a, _consts[152]))
	n = Fn24163(m, x, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29723
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	Fn22925(m, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 32
	return f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29717
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if uint32(X+-2497) < 2 {
		c = l0
		goto n
	}
	Y = Fn25607(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29718
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+16))
	if uint32(ac+-2497) < 2 {
		j = l1
		goto o
	}
	ad = Fn25607(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = ad
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29720
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if c == 0 {
		goto b
	}
	v = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == v {
		l = v
		goto f
	}
	k = c
p:
	if k != j {
		goto q
	}
	l = 1
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	f = l
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29714
	u = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	S = *(*int32)(unsafe.Add(a, _consts[153]))
	i = Fn24163(m, u, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29716
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	Fn22925(m, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	p = g
	goto k
m:
	f = 1
	goto c
g:
	l = 0
	goto f
q:
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if w != 0 {
		k = w
		goto p
	}
	goto g
	goto g
}
func Fn23541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, b, z, k, A, B, l, C, D, c, E, F, G, H, I int32
	var J, K, L, N, O, P, e, n, o, Q, d, R, S, T, f, U int32
	var g, V, p, W, X, q, Y, h, Z, r, aa, i, ab, s, ac, ad int32
	var j, ae, af, ag, ah, ai, t, aj, u, ak, al, v, am, an, ao int32
	var w int64
	var ap float64
	_, _ = x, W
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 158230890151940
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	k = *(*int32)(unsafe.Add(a, _consts[150]))
	if k&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = k | 1
	Fn23481(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36842
	B = *(*int32)(unsafe.Add(a, _consts[154]))
	l = 1
	Fn23484(m, B, l2, l, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36843
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36844
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D <= 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	if c == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if G&-2 == 750 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36845
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c != 0 {
		goto i
	}
	e = 0
c:
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36846
	n = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = Fn24180(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36847
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	d = Fn22911(m, 82569200)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36848
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36849
	T = *(*int32)(unsafe.Add(a, _consts[155]))
	f = Fn1572(m, d, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36851
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36853
	if g == p {
		goto b
	}
	W = Fn1586(m, g, 39)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 36854
	q = Fn1573(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36855
	h = Fn24163(m, n, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36857
	if h == r {
		goto b
	}
	Fn22925(m, h)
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
f:
	Fn22930(m)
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
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 32
	return v
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36865
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+16))
	if ai&-2 == 750 {
		u = c
		goto k
	}
	t = Fn25607(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	u = t
k:
	ap = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 36866
	ak = Fn1980(m, base.F64_abs(ap))
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = ak
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36858
	i = Fn24357(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if i == -2147483648 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36860
	s = i >> 31
	ac = Fn2054(m, i^s-s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = ac
	goto d
i:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = Fn2063(m, 82587664, I+J<<3)
	a = m.M
	if K != H {
		e = 1
		goto c
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = Fn1887(m, 82582520, N+O<<3)
	a = m.M
	e = base.B2i32(P != L)
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36861
	j = Fn24364(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 36863
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	Fn22925(m, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23878(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, f, h, d, o, e, p, q, g, r, s, t, u int32
	var v, w, x, y, z, i, A, j, B, c, C, D int32
	_, _ = k, s
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	f = l1 + -69
	h = base.B2i32(uint32(f) < 3)
	if base.F64_ne(l0, l0) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35376
	if base.F64_eq(base.F64_abs(l0), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto f
	}
	switch l1 + -69 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	switch l1 + -101 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35384
	w = Fn23877(m, l0, l2, h, l3, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return c
g:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(f) < 3 {
		goto h
	}
	j = 11896
i:
	B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	c = B
	goto b
f:
	if uint32(f) < 3 {
		goto j
	}
	i = 30712
k:
	A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	c = A
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35385
	y = Fn23876(m, l0, l2, h, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35377
	d = Fn23875(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if l3 == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35378
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35380
	g = Fn1572(m, e, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 35382
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto g
	}
	s = Fn1586(m, g, 46)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 35383
	u = Fn1573(m, e)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		c = u
		goto b
	}
a:
	return 0
j:
	i = 31988
	goto k
h:
	j = 31992
	goto i
}
func Fn24257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, w, b, x, y, z, A, B, d, C, D, e, E, k, F, c int32
	var G, H, f, I, J, K, L, N, h, O, P, Q, R, S, T, U int32
	var V, g, W, l, X, Y, n, Z, o, p, q, aa, ab, r, ac, s int32
	var ad, ae, t, i, j, af, ag, ah, ai, aj int32
	var u int64
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 169586783682564
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if y&1 != 0 {
		goto f
	}
	Fn24110(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39486
	A = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn24093(m, l2, 1, 3, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39487
	d = Fn24092(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39488
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	D = *(*int32)(unsafe.Add(a, _consts[157]))
	e = Fn24094(m, l2, 1, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39489
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39490
	k = Fn24216(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39491
	c = Fn24097(m, l2, 2, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39492
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39493
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H <= 0 {
		goto c
	}
	f = (c + 15) & -4
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if k < I {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39494
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J <= 1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39495
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if K < N {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = Fn24258(m, d, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39498
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S <= 1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39499
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	U = Fn24258(m, d, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39501
	if h == 0 {
		goto b
	}
	g = Fn1706(m, h, Q, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39502
	if e == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39503
	X = Fn1708(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39504
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39505
	n = Fn2171(m, g, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if n < 0 {
		s = 0
		goto h
	}
	o = 0
	p = n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39507
	q = o + 1
	aa = Fn1709(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = Fn2170(m, g, e, aa+p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if -1 < r {
		o = q
		p = r
		goto i
	}
	s = q
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	i = s
	j = 39508
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	af = Fn2054(m, i)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = ah
		m.G0 = b + 32
		return af
	}
a:
	return 0
c:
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
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	i = t
	j = 39511
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39509
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ad = Fn24217(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	i = ad + 1
	j = 39510
	goto e
}
func Fn24586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, s, b, t, u, v, w, f, x, y, z, k, A, g, B, l int32
	var d, C, D, h, E, F, G, H, c, I, J, K, i, L, e, N int32
	var n, O, P, o, Q, R, p, S, T, U, V, W, X, Y, Z, q int32
	var aa, ab, ac, ad, ae, af, ag int32
	var r int64
	j = 0
	s = m.G0
	b = s - 64
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171734267330564
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn24093(m, l2, j, j, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39986
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39987
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w <= 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-2657) {
		g = f
		goto d
	}
	k = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	g = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39990
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 35013
	if d == B {
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D == C {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39998
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	h = Fn4076(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40000
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+224))
	c = m.T0[H].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40001
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c != 0 {
		goto f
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
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40002
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+104))
	q = m.T0[Z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+112))
	m.T0[ad].(func(*base.Module, int32))(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag + 1
	m.G0 = b + 64
	return q
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39991
	i = Fn22911(m, 83684184)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39992
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	e = Fn22911(m, 83684440)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39993
	n = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	O = Fn25510(m, 82571160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = Fn22907(m, O, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32((o+15)&-4))) = R
	p = 0
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = base.I32_div_s(e-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39995
	Fn24140(m, i, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39996
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn22925(m, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn25202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, ac, c, aW, ad, d, e, ae, af, ag, ah, n, o, h, f, ai int32
	var aj, p, ak, al, aX, am, q, an, ao, ap, aq, r, s, ar, t, u int32
	var as, at, au, av, b, v, aw, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, i, J, K, L, N, aY, ax, ay, az, O, P, j int32
	var Q, aA, R, aB, S, aC, T, aZ, aD, aE, aF, aG, U, aH, V, aI int32
	var aJ, W, k, X, Y, g, aK, a0, aL, Z, aM, aN, a1, aO, aP, aa int32
	var aQ, aR, aS, aT, ab, aU, aV int32
	l = l2 + -2
	ac = 16
b:
	c = ac + -1
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aW == 65535 {
		l = l + -2
		ac = c
		goto b
	}
	ad = 1
	d = ad << (uint(l1) % 32)
	if c < l1 {
		goto c
	}
	e = d
d:
	if l1 < c {
		goto e
	}
	ae = c
f:
	af = ae + 1
	ag = 2
	if ag < af {
		goto g
	}
	ah = ag
h:
	n = 128
	o = 0
	h = 2
	f = 1
i:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l3+f<<1))))
	if ai == 0 {
		r = o
		goto j
	}
	aj = h << 2
	p = o
	ak = ai
	al = f + -16
k:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[161]))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l2+al<<1))))
	q = l0 + e<<2 - aj + aX<<2
	an = e
l:
	*(*int32)(unsafe.Add(a, uint32(q))) = am<<16 | f&255
	ao = an - h
	if 0 < ao {
		q = q + (0 - aj)
		an = ao
		goto l
	}
	ap = p + n
	aq = ak + -1
	if aq != 0 {
		p = ap
		ak = aq
		al = am
		goto k
	}
	r = ap
j:
	s = 1
	ar = f + s
	if ar != ah {
		n = int32(uint32(n) >> (uint(s) % 32))
		o = r
		h = h << (uint(s) % 32)
		f = ar
		goto i
	}
	if d == e {
		goto m
	}
	t = e
n:
	u = t << 2
	if u == 0 {
		goto o
	}
	base.MemoryCopy(m, l0+u, l0, u)
o:
	as = t << 1
	if d != as {
		t = as
		goto n
	}
m:
	at = l1 + 1
	if c < at {
		aV = d
		goto p
	}
	au = 128
	av = 2
	v = at
	w = l1
	y = d
	A = l0
	C = r
	E = 256
	G = d
	I = au
	J = av
	L = l1<<1 + l3 + av
	b = v
	aw = w
	x = y
	z = A
	B = C
	D = E
	F = G
	H = I
	i = J
	K = L
q:
	N = l3 + b<<1
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if aY == 0 {
		aa = x
		aQ = z
		aR = B
		aS = D
		aT = F
		goto r
	}
	ax = 0 - i<<2
	ay = b - l1
	az = int32(1) << (uint(ay) % 32)
	O = x
	P = z
	j = B
	Q = D
	aA = aw + -15
	R = F
s:
	if Q != 256 {
		W = O
		k = P
		X = j
		Y = Q
		g = R
		goto t
	}
	aB = P + R<<2
	if 14 < b {
		aH = b
		V = az
		goto u
	}
	S = K
	aC = az
	T = b
v:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aD = aC - aZ
	if 1 <= aD {
		goto w
	}
	U = T
x:
	aH = U
	V = int32(1) << (uint(U-l1) % 32)
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[161]))))
	aJ = 2
	*(*int32)(unsafe.Add(a, uint32(l0+aI<<(uint(aJ)%32)))) = (int32(uint32(aB-l0)>>(uint(aJ)%32))-aI)<<16 | aH&255
	W = V + O
	k = aB
	X = j + int32(uint32(au)>>(uint(l1+-1)%32))
	Y = 0
	g = V
t:
	aK = 2
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[161]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l2+aA<<1))))
	Z = k + ax + (g<<(uint(aK)%32) + a0<<(uint(aK)%32))
	aM = g
y:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL<<16 | ay&255
	aN = aM - i
	if 0 < aN {
		Z = Z + ax
		aM = aN
		goto y
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	aO = a1 + -1
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(aO)
	aP = Y + H
	if aO&65535 != 0 {
		O = W
		P = k
		j = X
		Q = aP
		aA = aL
		R = g
		goto s
	}
	aa = W
	aQ = k
	aR = X
	aS = aP
	aT = g
r:
	ab = 1
	aU = b + ab
	if aU <= c {
		v = aU
		w = b
		y = aa
		A = aQ
		C = aR
		E = aS
		G = aT
		I = int32(uint32(H) >> (uint(ab) % 32))
		J = i << (uint(ab) % 32)
		L = K + 2
		b = v
		aw = w
		x = y
		z = A
		B = C
		D = E
		F = G
		H = I
		i = J
		K = L
		goto q
	}
	aV = aa
p:
	return aV
c:
	e = ad << (uint(c) % 32)
	goto d
e:
	ae = l1
	goto f
g:
	ah = af
	goto h
a:
	U = aF
	goto x
w:
	aE = 1
	aF = 15
	aG = T + aE
	if aG != aF {
		S = S + 2
		aC = aD << (uint(aE) % 32)
		T = aG
		goto v
	}
	goto a
	goto a
}
