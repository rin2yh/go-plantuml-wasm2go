package p110

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p109"
	"math"
	"unsafe"
)

func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, B, b, C, D, p, c, g, d, q, r, s, E, t, F, G int32
	var H, h, I, i, u, J, j, K, e, L, N, k, O, v, w, P int32
	var l, Q, R, S, x, f, T, U, V, n, W, y, z, X, o, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if D == A {
		goto e
	}
	p = 12
	c = p
	g = p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174431
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174432
	r = g + q
	s = r + -12
	if s < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E <= s {
		goto a
	}
	t = d + q + g
	F = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174433
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G <= r+-11 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174434
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174435
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if I <= c+-12 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	u = F<<8&65280 | H
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174436
	J = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == J {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174437
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if K <= i {
		goto a
	}
	e = int32(*(*int8)(unsafe.Add(a, uint32(j+i)+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174438
	Fn133(m, l0, e+257, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174439
	N = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == N {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174440
	if e < 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if O <= e {
		goto a
	}
	v = e << 2
	w = *(*int32)(unsafe.Add(a, uint32((k+15)&-4+v)))
	if w == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174441
	P = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == P {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174442
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Q <= e {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32((l+15)&-4+v)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174443
	Fn134(m, l0, i-R, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174444
	x = u + -1
	f = Fn143(m, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174445
	Fn133(m, l0, f, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174446
	V = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == V {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174447
	if f < 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if W <= f {
		goto a
	}
	y = f << 2
	z = *(*int32)(unsafe.Add(a, uint32((n+15)&-4+y)))
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174448
	X = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == X {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174449
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Y <= f {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32((o+15)&-4+y)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174450
	Fn134(m, l0, x-Z, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if c+-11 < ac {
		c = c + 1
		g = g + 2
		goto f
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174452
	Fn133(m, l0, 256, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174453
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174454
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(ae <= 513) {
		af = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = af
		ag = int32(*(*int16)(unsafe.Add(a, uint32((l1+13)&-2)+1026)))
		*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ag
		m.G0 = b + 32
		return
	}
a:
	Fn22930(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174451
	Fn133(m, l0, i, l1)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto d
	}
c:
	return
}
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, F, b, G, H, I, t, J, d, u, K, l, v, n, f, L int32
	var N, e, O, o, w, x, g, P, Q, R, h, y, i, S, T, U int32
	var z, V, W, c, j, A, X, Y, Z, aa, p, ab, k, q, ac, ad int32
	var ae, af, B, ag, ah, ai, C, D, aj, ak, al, am, an int32
	var r, s int64
	_, _ = E, Y
	E = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 492533964603398
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	H = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114678
	t = Fn22907(m, 82492552, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = (t + 15) & -4
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114679
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	if l2 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114680
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K <= 0 {
		goto d
	}
	l = (l2 + 15) & -4
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114681
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	if l1 == v {
		goto b
	}
	n = b + 24
	f = l1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114682
	L = Fn24758(m, f, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114683
	e = Fn22907(m, 82492552, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = (e + 15) & -4
	w = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114684
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if l0 == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114685
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	g = Fn685(m, f, x, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114686
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	Q = Fn24785(m, g, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto j
	}
	c = g
k:
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	if j == 0 {
		p = j
		goto e
	}
	if j&15 != 0 {
		p = j
		goto e
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114690
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = Fn24794(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	p = aa
e:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	k = p | ab
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 8 {
		goto l
	}
	if k != 0 {
		C = k
		goto f
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114691
	q = Fn1696(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn1794(m, q, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	m.G0 = b + 48
	return
a:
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
m:
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114681
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if c != 0 {
		f = c
		goto h
	}
	goto m
f:
	if C == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114696
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj <= D {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ak | al
	goto c
l:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114694
	if c == B {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114695
	ag = Fn24758(m, c, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto c
j:
	h = g
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114687
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	i = Fn685(m, h, y, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114688
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	T = Fn24785(m, h, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		h = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114689
	z = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	V = Fn685(m, i, z, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto k
n:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ai
	goto f
}
func Fn1036(m *base.Module, l0 int32) {
	a := m.M
	var B, C, b, D, E, F, e, G, h, H, I, i, J, j, t, f int32
	var K, L, N, O, P, Q, c, R, S, u, g, T, U, V, d, k int32
	var W, v, X, w, Y, Z, aa, x, l, ab, n, o, ac, y, p, ad int32
	var q, r, ae, z, s, af, A, ag, ah int32
	var ai, aj, ak float64
	_ = B
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 117127
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	E = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if E&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117128
	e = Fn22911(m, 82545344)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117129
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117130
	h = Fn24891(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117131
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if I == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117132
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn24916(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117133
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117135
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	t = 0
	f = Fn24729(m, j, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117136
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		c = t
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if uint32(O+-5335) < 2 {
		c = f
		goto c
	}
	P = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117137
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	R = Fn24970(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = c
		goto f
	}
	u = c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117138
	g = Fn24959(m, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117137
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	U = Fn24970(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		u = g
		goto g
	}
	d = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117139
	k = Fn24951(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117140
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117141
	v = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	Fn1220(m, e, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117142
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = Fn554(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	Z = Fn24847(m, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto h
	}
	x = 16
i:
	ai = *(*float64)(unsafe.Add(a, uint32(e+x)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 117144
	l = Fn24951(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117145
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117146
	n = *(*int32)(unsafe.Add(a, uint32(l)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = Fn24882(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117147
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117148
	aj = *(*float64)(unsafe.Add(a, uint32(o)+16))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if n == y {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_add(base.F64_mul(ai, float64(0.5)), aj)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117149
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	p = Fn24951(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117150
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117151
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = Fn24882(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117152
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117153
	ak = *(*float64)(unsafe.Add(a, uint32(r)+24))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if q == z {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 117154
	s = Fn24951(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 117155
	if s == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = 1
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 32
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
h:
	x = 24
	goto i
}
func Fn1115(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, b, B, C, D, l, E, f, F, G, n, H, g, I, o int32
	var h, i, d, J, K, L, N, p, O, c, q, P, Q, R, r, S int32
	var j, T, U, V, W, X, Y, Z, aa, ab, ac, s, ad, t, ae, af int32
	var u, ag, v, ah, e, ai, k, aj, ak, w, x, al, y, am, an, ao int32
	var ap, aq int32
	_ = ak
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138725
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138726
	l = Fn537(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138727
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	f = Fn24884(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138728
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if G == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138729
	n = Fn537(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138730
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	g = Fn24884(m, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138731
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	o = g
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138733
	i = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	d = Fn24729(m, i, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138734
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if uint32(N+-5335) < 2 {
		c = d
		goto h
	}
	p = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	c = p
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138735
	q = Fn537(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138736
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	Q = Fn536(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if q == Q {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138729
	r = Fn537(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138730
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	j = Fn24884(m, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138731
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	o = j
	h = h + 1
	goto g
a:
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
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ap
	m.G0 = b + 32
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138746
	u = Fn537(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138747
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = Fn536(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138748
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	e = Fn921(m, u, v, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138749
	k = Fn24970(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = base.B2i32(k == 4)
	if k == 4 {
		goto j
	}
	w = 138751
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if k == 4 {
		goto l
	}
	x = 3
m:
	Fn24971(m, e, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138752
	y = Fn24951(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	Fn24952(m, e, y)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn944(m, l0, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138737
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn918(m, l1, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138738
	V = Fn24961(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138739
	Fn24962(m, l1, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138740
	Y = Fn24970(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138741
	aa = Fn24959(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138742
	Fn24960(m, c, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138743
	s = Fn536(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138744
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	t = Fn24915(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138745
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	Fn24972(m, l1, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
j:
	w = 138750
	goto k
l:
	x = 4
	goto m
}
func Fn1135(m *base.Module, l0 int32) {
	a := m.M
	var y, z, b, A, B, C, D, E, p, F, e, G, H, q, I, f int32
	var J, K, L, N, O, P, r, Q, R, S, g, T, U, k, s, t int32
	var l, h, V, W, n, u, v, o, w, X, Y, i, Z, aa, ab, x int32
	var ac, j, ad, ae, af, ag, ah, ai, aj int32
	var c, d float64
	_, _ = y, X
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 140924
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if B&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140925
	D = Fn24848(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140926
	p = Fn945(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140927
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	e = Fn934(m, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140928
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn24909(m, e, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140929
	q = Fn945(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140930
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	f = Fn934(m, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140931
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn24909(m, f, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140932
	L = Fn24836(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140933
	O = Fn945(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l0 == O {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140934
	r = Fn543(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	R = Fn24847(m, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn24820(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140937
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140938
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U <= 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32((g+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140939
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(k)+16))
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto g
	}
	l = base.I32_trunc_sat_f64_s(c)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140940
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn24820(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140941
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140942
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W <= 2 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32((h+15)&-4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(n)+16))
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto i
	}
	o = base.I32_trunc_sat_f64_s(d)
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140945
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if o < l {
		goto k
	}
	w = o
l:
	X = Fn1026(m, e, f, base.F64_convert_i32_s(w), 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140946
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140948
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+16))
	if uint32(ab+-5347) < 2 {
		j = i
		goto m
	}
	x = Fn25607(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	j = x
m:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = base.I32_div_s(j-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = e
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 32
	return
a:
	return
d:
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
	if base.F64_gt(c, float64(0)) != 0 {
		goto n
	}
	s = -2147483648
o:
	if base.F64_ne(c, c) != 0 {
		goto p
	}
	t = s
q:
	l = t
	goto h
n:
	s = 2147483647
	goto o
p:
	t = 0
	goto q
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto r
	}
	u = -2147483648
s:
	if base.F64_ne(d, d) != 0 {
		goto t
	}
	v = u
u:
	o = v
	goto j
r:
	u = 2147483647
	goto s
t:
	v = 0
	goto u
k:
	w = l
	goto l
}
func Fn1800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, A, b, B, e, s, t, u, g, v, d, C, D, w, c, f int32
	var E, F, G, h, H, x, i, I, j, J, k, K, L, N, l, O int32
	var P, Q, y, R, S, T, n, U, o, V, W, X, p, Y, Z, aa int32
	var z, ab, ac, ad, q, ae, af, ag, ah, ai int32
	r = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == r {
		goto f
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137888
	if l1 == s {
		goto b
	}
	if l2 < 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t < l2 {
		goto c
	}
	if l3 < 0 {
		goto d
	}
	if t-l2 < l3 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u <= g {
		w = l2
		c = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137889
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = u - g
	if v < l3 {
		goto h
	}
	d = l3
i:
	Fn1608(m, e, g, l1, l2, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D + d
	w = d + l2
	c = d
g:
	if l3 == c {
		i = l3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137891
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	h = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, w, l3-c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h < 1 {
		goto j
	}
	i = h + c
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return i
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137910
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	q = Fn22911(m, 82571424)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137911
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn1605(m, q, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137912
	Fn22925(m, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137901
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = Fn22911(m, 82572448)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137902
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = Fn22911(m, 82569200)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137903
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1584(m, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137904
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	p = Fn1572(m, o, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137906
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	Z = Fn1626(m, p, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137907
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	z = Fn1573(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137908
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	Fn1605(m, n, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137909
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137892
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn22911(m, 82572448)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137893
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn22911(m, 82569200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137894
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1584(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137895
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	l = Fn1572(m, k, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137897
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	P = Fn1626(m, l, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137898
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn1573(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137899
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	Fn1605(m, j, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137900
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = v
	goto i
a:
	return 0
j:
	if c != 0 {
		goto k
	}
	x = h
l:
	i = x
	goto e
k:
	x = c
	goto l
}
func Fn2433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, H, b, I, n, J, u, K, L, o, r, e, f, g, h, x int32
	var i, j, N, t, y, O, P, Q, R, S, T, U, v, z, A, V int32
	var s, W, X, Y, Z, aa, ab, B, ac, ad, C, ae, af, ag, D, ah int32
	var ai, d, p, q, k, l, E, F, aj, ak, G, al, am, an, ao, ap int32
	var aq, ar, c, as int32
	w = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 34210
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if l1 == w {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34211
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	n = Fn1709(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if n < 2 {
		c = w
		goto a
	}
	u = n + -1
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	L = base.B2i32(uint32(n) < 4)
	o = 0
	r = o
	e = K
	f = o
	g = o
	h = o
	x = o
	i = o
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34217
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = Fn1702(m, l1, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	switch j + -91 {
	case 0:
		goto k
	case 1:
		goto g
	case 2:
		goto l
	default:
	}
	if j == 58 {
		goto m
	}
	if j != 46 {
		goto g
	}
	t = 0
	y = i + 1
	if 3 < y {
		c = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34218
	O = Fn2434(m, b, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		c = t
		goto a
	}
	if g == 6 {
		goto n
	}
	if f == 0 {
		c = t
		goto a
	}
n:
	if g != 7 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34219
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Q = Fn1702(m, l1, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 58 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34220
	S = Fn1702(m, l1, h+1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 58 {
		c = t
		goto a
	}
h:
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	d = U
	p = f
	q = g
	k = h
	l = y
c:
	E = r + 1
	if n != E {
		r = E
		e = d
		f = p
		g = q
		h = k
		x = j
		i = l
		goto j
	}
	F = 0
	if F < l {
		goto o
	}
	if q == 7 {
		goto p
	}
	if p == 0 {
		c = F
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34213
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto e
	}
	aj = Fn1708(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34214
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	al = Fn1702(m, l1, u-k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 58 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34215
	an = Fn1702(m, l1, n-k+-2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 58 {
		c = G
		goto a
	}
f:
	c = 1
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = as
	m.G0 = b + 32
	return c
e:
	Fn22909(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	c = 0
	goto a
i:
	d = e
	p = f
	q = g
	k = 1
	l = i
	goto c
l:
	if u != r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34228
	D = 0
	ah = Fn1702(m, l1, D)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 91 {
		c = D
		goto a
	}
	d = e
	p = f
	q = g
	k = h
	l = i
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34224
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34225
	B = 0
	ac = Fn1709(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if 3 < ac {
		c = B
		goto a
	}
	if 4294967285 < uint32(j+-58) {
		goto q
	}
	if uint32(j&-33+-71) < 4294967290 {
		c = B
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34226
	C = Fn1744(m, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34227
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	af = Fn2173(m, e, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	d = af
	p = f
	q = g
	k = h
	l = i
	goto c
k:
	s = 0
	if r != 0 {
		c = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34221
	W = Fn1702(m, l1, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 93 {
		c = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34222
	Y = Fn1702(m, l1, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 58 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 34223
	aa = Fn1702(m, l1, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if uint32(n) < 4 {
		c = s
		goto a
	}
	if aa != 58 {
		c = s
		goto a
	}
	goto i
m:
	v = 0
	z = g + 1
	if 7 < z {
		c = v
		goto a
	}
	if 0 < i {
		c = v
		goto a
	}
	if x == 58 {
		goto s
	}
	A = f
t:
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	d = V
	p = A
	q = z
	k = h
	l = i
	goto c
s:
	if f != 0 {
		c = v
		goto a
	}
	A = 1
	goto t
r:
	if L == 0 {
		goto i
	}
	c = s
	goto a
o:
	if l != 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 34216
	ap = Fn2434(m, b, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 0 {
		goto f
	}
	goto d
	goto d
}
func Fn3376(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.M
	var z, A, b, p, e, B, q, C, r, D, c, E, F, G, f, H int32
	var g, I, s, J, h, K, i, L, t, N, j, O, P, Q, u, R int32
	var S, T, k, U, v, V, d, W, X, Y, l, Z, n, aa, w, ab int32
	var o, ac, ad, ae, x, af, ag, ah, ai int32
	var y, aj, ak int64
	_, _ = P, ad
	z = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if l1 < aj {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if l1 <= ak {
		goto d
	}
c:
	if l2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55227
	e = Fn22911(m, 82620576)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = Fn1583(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55229
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	r = Fn1583(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55230
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	c = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55231
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55232
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	f = Fn1572(m, c, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55234
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55236
	if g == s {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	h = Fn1572(m, g, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55238
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55240
	if i == t {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[18]))
	j = Fn1572(m, i, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55242
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	P = Fn1751(m, j, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55243
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	u = Fn1573(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55244
	Fn1605(m, e, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55245
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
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
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	m.G0 = b + 48
	return l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55246
	k = Fn22911(m, 82620576)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55247
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	v = Fn1583(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55248
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	d = Fn22911(m, 82569200)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55249
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn1584(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55250
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	l = Fn1572(m, d, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55252
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto b
	}
	n = Fn1572(m, l, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55254
	if n == w {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	o = Fn1572(m, n, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55256
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if o == 0 {
		goto b
	}
	ad = Fn1751(m, o, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55257
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	x = Fn1573(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55258
	Fn1605(m, k, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55259
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn22925(m, k)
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
}
func Fn4231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, H, b, q, r, s, k, t, u, v, I, J, K, L, w, x int32
	var e, h, c, d, l, f, N, O, P, y, n, Q, R, z, S, A int32
	var T, U, V, i, j, W, X, B, Y, Z, aa, ab, ac, ad, C, D int32
	var E, o, F, G, ae, p, af, ag, ah, ai, aj int32
	var ak int64
	_ = I
	g = 0
	H = m.G0
	b = H - 208
	m.G0 = b
	q = b + 188
	r = b + 192
	s = -1
	k = g
	t = g
	u = g
	v = g
e:
	if s == 1 {
		e = k
		h = t
		c = u
		d = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 101814
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r
	Fn1612(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	w = b + 8
	x = b + 4
	if x == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	e = b + 180
	h = 0
	c = q
	d = r
f:
	if h != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 101815
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn22909(m)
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
	aj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	m.G0 = b + 208
	return
a:
	ad = int32(m.ExcTag)
	ak = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ad == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 101818
	if i < 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i < W {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn22930(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
h:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(R)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if h != 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	S = 0
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = 101820
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn1614(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 101821
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn22925(m, A)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
i:
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l != O {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
		*(*int32)(unsafe.Add(a, uint32(d))) = f
		i = l
		j = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 101816
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn4232(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 101817
	if n != 0 {
		i = y
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn95(m, z, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
n:
	B = 0
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = base.I32_div_s(j-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32((j+15)&-4+i<<2))) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = 101819
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn1614(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto j
k:
	C = int32(ak)
	m.G0 = b
	D = 4
	E = *(*int32)(unsafe.Add(a, uint32(C+D)))
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	F = b + D
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if G == 0 {
		goto d
	}
	if F == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if ae == F {
		goto p
	}
	p = 0
q:
	if p != 0 {
		af = *(*int32)(unsafe.Add(a, uint32(b)+204))
		ag = *(*int32)(unsafe.Add(a, uint32(b)+200))
		ah = *(*int32)(unsafe.Add(a, uint32(b)+196))
		s = p
		k = ah
		t = E
		u = ag
		v = af
		goto e
	}
	Fn95(m, o, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = G
	goto q
}
func Fn4299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, t, b, u, v, w, j, k, x, l, c, y, n, o, d, f int32
	var g, z, A, B, C, D, p, q, r, e, E, F, G, s, H, I int32
	var J, K, L, N, h, O, P int32
	i = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33759
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = Fn25510(m, 82682144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33760
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == j {
		l = j
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+24))
	l = x
c:
	c = Fn22907(m, v, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		r = i
		goto d
	}
	if l1 != 0 {
		goto e
	}
	o = 16
f:
	d = n
	f = 0
	g = (c + 15) & -4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33761
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= f {
		goto h
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33762
	p = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(d+o)))
	if q != 0 {
		d = q
		f = p
		g = g + 4
		goto g
	}
	r = p
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33763
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn3577(m, c, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33764
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	F = Fn25510(m, 82682144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 0
	if e == s {
		h = s
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = Fn25509(m, F, H+I<<3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		h = e
		goto b
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = L
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return h
a:
	return 0
h:
	Fn22930(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = 20
	goto f
}
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, K, b, L, c, N, q, e, O, r, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, s, aa, t, ab, u, v, i, w, x, y, z int32
	var A, B, j, ac, ad, d, ae, k, h, g, af, ag, C, l, ah, D int32
	var f, ai, n, o, aj, E, ak, F, al, am, G, an, ao, ap, aq, p int32
	var ar, H, as, at, au, av, aw, ax int32
	var I int64
	_ = J
	J = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34651796144132
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	c = Fn22911(m, 82686328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8069
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8070
	if l2 < 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O <= l2 {
		goto a
	}
	r = (e+15)&-4 + l2<<2
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = base.I32_div_s(c-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8071
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U <= l2 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = base.I32_div_s(e-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z + s
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = aa + s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t <= ab {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	v = 1
	if u != 0 {
		goto f
	}
	i = v
g:
	if i <= 1073741823 {
		goto h
	}
	j = 1073741824
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8073
	ac = Fn25510(m, 82686328)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	d = Fn22907(m, ac, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8074
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == 0 {
		goto c
	}
	h = k
	g = 0
i:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if af <= g {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8075
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ag <= g {
		goto a
	}
	C = (h+15)&-4 + g<<2
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8076
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ah <= g {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if l == D {
		goto k
	}
	f = l
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8077
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8078
	o = ai & (j + -1)
	if o < 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj <= o {
		goto a
	}
	E = (d+15)&-4 + o<<2
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	F = 0
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	G = 2048
	an = base.I32_div_s(f-am, G)
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ak
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = base.I32_div_s(d-ap, G)
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	if n != 0 {
		f = n
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8074
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if p != 0 {
		h = p
		g = g + 1
		goto i
	}
c:
	Fn22909(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	Fn22930(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aw
	m.G0 = b + 32
	return c
j:
	H = 0
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	au = base.I32_div_s(l0-at, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(as+au))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 8079
	Fn4394(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto d
h:
	if i != 0 {
		goto m
	}
	j = 16
	goto e
f:
	i = u << (uint(v) % 32)
	goto g
m:
	w = i + -1
	x = 1
	y = w>>(uint(x)%32) | w
	z = y>>2 | y
	A = z>>4 | z
	B = A>>8 | A
	j = B>>16 | B + x
	goto e
}
func Fn5500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, B, b, C, h, D, E, F, i, j, G, H, I, J, K, L int32
	var k, l, N, O, P, Q, R, S, n, o, T, U, d, V, W, X int32
	var p, Y, Z, q, aa, ab, ac, r, ad, ae, e, af, ag, ah, ai, aj int32
	var f, ak, al, am, s, t, u, an, v, c, ao, w, ap, aq, ar, x int32
	var y, g, as, at, au int32
	var z int64
	_, _ = A, F
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 72370198937604
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	h = *(*int32)(unsafe.Add(a, _consts[21]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = h | 1
	Fn5502(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16851
	Fn9313(m, l0, l1, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16852
	F = 0
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	G = Fn5503(m, j, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = base.I32_div_s(l0-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16853
	k = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	N = Fn5503(m, l, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = base.I32_div_s(l0-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16854
	n = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	T = Fn5503(m, o, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = 0
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = base.I32_div_s(l0-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16855
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	Y = Fn5503(m, p, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = 0
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = base.I32_div_s(l0-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16856
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	ad = Fn5503(m, r, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = 0
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = base.I32_div_s(l0-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 16857
	ai = Fn5503(m, e, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 0
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	am = base.I32_div_s(l0-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 16859
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16860
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = Fn17627(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16861
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16862
	v = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	c = Fn17671(m, s, t, l2, u, v)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = 0
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = base.I32_div_s(l0-aq, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ap+ar))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if l3 == w {
		goto d
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16863
	if c == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16865
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	Fn3923(m, g, y)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = at
	m.G0 = b + 32
	return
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
func Fn5881(m *base.Module) {
	a := m.M
	var p, q, b, r, e, s, t, o, u, v, w, f, x, y, z, A int32
	var B, C, g, D, E, F, G, H, I, h, J, K, L, N, O, P int32
	var i, Q, R, S, T, U, V, j, W, X, Y, Z, aa, ab, k, ac int32
	var ad, ae, af, ag, ah, l, ai, aj, ak, al, am, an, d, ao, ap, aq int32
	var ar, as, at, au, av, n, aw, ax, ay, az, aA, aB, c, aC, aD, aE int32
	var aF, aG, aH, aI, aJ int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108336
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	e = Fn22911(m, 82763560)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108337
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	o = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[26])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108338
	f = Fn22911(m, 82763560)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108339
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	y = *(*int32)(unsafe.Add(a, _consts[27]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = base.I32_div_s(f-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108340
	g = Fn22911(m, 82763560)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108341
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = base.I32_div_s(g-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, _consts[30])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108342
	h = Fn22911(m, 82763560)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108343
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	K = *(*int32)(unsafe.Add(a, _consts[31]))
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = base.I32_div_s(h-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, _consts[32])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108344
	i = Fn22911(m, 82763560)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108345
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	R = *(*int32)(unsafe.Add(a, _consts[33]))
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = base.I32_div_s(i-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int32)(unsafe.Add(a, _consts[34])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108346
	j = Fn22911(m, 82763560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108347
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	X = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = base.I32_div_s(j-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, _consts[36])) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108348
	k = Fn22911(m, 82763560)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	ad = *(*int32)(unsafe.Add(a, _consts[37]))
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = base.I32_div_s(k-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, _consts[38])) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108350
	l = Fn22911(m, 82763560)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108351
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	aj = *(*int32)(unsafe.Add(a, _consts[39]))
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	an = base.I32_div_s(l-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aj
	*(*int32)(unsafe.Add(a, _consts[40])) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108352
	d = Fn22911(m, 82763560)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108353
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ap = *(*int32)(unsafe.Add(a, _consts[41]))
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	at = base.I32_div_s(d-as, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ar+at))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, _consts[42])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108354
	au = Fn25510(m, 82763560)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = Fn22907(m, au, 9)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[26]))
		az = *(*int32)(unsafe.Add(a, _consts[10]))
		aA = *(*int32)(unsafe.Add(a, _consts[11]))
		aB = base.I32_div_s(n-aA, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(ax)
		c = (n + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(c))) = ay
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
		*(*int32)(unsafe.Add(a, _consts[43])) = n
		aC = *(*int32)(unsafe.Add(a, _consts[28]))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC
		aD = *(*int32)(unsafe.Add(a, _consts[30]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
		aE = *(*int32)(unsafe.Add(a, _consts[32]))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
		aF = *(*int32)(unsafe.Add(a, _consts[34]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
		aG = *(*int32)(unsafe.Add(a, _consts[36]))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG
		aH = *(*int32)(unsafe.Add(a, _consts[38]))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = aH
		aI = *(*int32)(unsafe.Add(a, _consts[40]))
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = aI
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aJ
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6088(m *base.Module, l0 int32) {
	a := m.M
	var s, t, b, u, j, v, w, x, k, y, z, A, c, B, C, D int32
	var E, F, G, H, d, e, I, J, K, l, L, N, O, f, P, Q int32
	var R, S, n, T, U, V, g, W, X, Y, Z, o, aa, ab, ac, h int32
	var ad, ae, af, p, ag, ah, ai, i, aj, ak, al, am, q, an, ao, ap int32
	var aq, ar, as, at, au, av, r, aw, ax, ay int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 71769
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if j&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = j | 1
	Fn6131(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71770
	w = Fn25522(m, 82774168)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = Fn1569(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71771
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	z = Fn25510(m, 83183456)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = Fn22907(m, z, 7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71772
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	C = Fn15630(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71773
	e = Fn22911(m, 83202184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71774
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	J = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn15622(m, e, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71775
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	f = Fn22911(m, 83202184)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Q = *(*int32)(unsafe.Add(a, _consts[46]))
	R = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn15624(m, f, 1, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = 0
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71777
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	g = Fn22911(m, 83202184)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71778
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	Y = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn15624(m, g, 1, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71779
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	h = Fn22911(m, 83202184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71780
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ae = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn15622(m, h, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = 0
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71781
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	i = Fn22911(m, 83202184)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71782
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	ak = *(*int32)(unsafe.Add(a, _consts[50]))
	al = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn15624(m, i, 1, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = 0
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = base.I32_div_s(c-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71783
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	aq = Fn15631(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	au = *(*int32)(unsafe.Add(a, _consts[11]))
	av = base.I32_div_s(c-au, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71784
	r = Fn15228(m, k, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71785
	Fn9042(m, l0, r)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ay
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6103(m *base.Module, l0 int32) {
	a := m.M
	var q, r, b, s, i, t, u, v, j, w, x, y, c, z, A, B int32
	var C, D, E, F, d, e, G, H, I, k, J, K, L, N, O, P int32
	var Q, R, S, f, T, U, V, l, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, g, af, ag, ah, ai, n, aj, ak, al, h, am, an, ao, o, ap int32
	var aq, ar, as, at, au, av, aw, ax, p, ay, az, aA int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73111
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	if i&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = i | 1
	Fn6151(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73112
	u = Fn25522(m, 82778008)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = Fn1569(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73113
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	x = Fn25510(m, 83183456)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn22907(m, x, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73114
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	A = Fn15630(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73115
	e = Fn22911(m, 83202184)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	H = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn15622(m, e, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	N = Fn15629(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73118
	f = Fn22911(m, 83202184)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73119
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	U = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn15622(m, f, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = 0
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Z = Fn15629(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = base.I32_div_s(c-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73121
	g = Fn22911(m, 83202184)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ag = *(*int32)(unsafe.Add(a, _consts[55]))
	ah = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn15624(m, g, 1, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = 0
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = *(*int32)(unsafe.Add(a, _consts[11]))
	al = base.I32_div_s(c-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73123
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	h = Fn22911(m, 83202184)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	an = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn15622(m, h, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	o = 0
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = base.I32_div_s(c-aq, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ap+ar))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73125
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	as = Fn15631(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	ax = base.I32_div_s(c-aw, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(av+ax))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73126
	p = Fn15228(m, j, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73127
	Fn9042(m, l0, p)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aA
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6106(m *base.Module, l0 int32) {
	a := m.M
	var q, r, b, s, i, t, u, v, j, w, x, y, c, z, A, B int32
	var C, D, E, F, d, e, G, H, I, k, J, K, L, N, O, P int32
	var Q, R, S, f, T, U, V, l, W, X, Y, g, Z, aa, ab, ac int32
	var n, ad, ae, af, h, ag, ah, ai, o, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, p, ay, az, aA int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73300
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	if i&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = i | 1
	Fn6154(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73301
	u = Fn25522(m, 82778776)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = Fn1569(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73302
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	x = Fn25510(m, 83183456)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn22907(m, x, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73303
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	A = Fn15630(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73304
	e = Fn22911(m, 83202184)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	H = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn15622(m, e, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73306
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	N = Fn15626(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73307
	f = Fn22911(m, 83202184)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn15622(m, f, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = 0
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73309
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	g = Fn22911(m, 83202184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73310
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	aa = *(*int32)(unsafe.Add(a, _consts[61]))
	ab = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn15624(m, g, 1, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = 0
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	af = base.I32_div_s(c-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73311
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	h = Fn22911(m, 83202184)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ah = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn15622(m, h, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = 0
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = *(*int32)(unsafe.Add(a, _consts[11]))
	al = base.I32_div_s(c-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	am = Fn15626(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = base.I32_div_s(c-aq, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ap+ar))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73314
	as = Fn15631(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	ax = base.I32_div_s(c-aw, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(av+ax))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73315
	p = Fn15228(m, j, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73316
	Fn9042(m, l0, p)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aA
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6916(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var u, v, b, w, j, x, y, z, A, B, C, k, D, l, e, E int32
	var F, G, q, H, r, s, I, J, n, t, K, L, N, f, O, P int32
	var Q, g, R, S, T, h, U, V, W, i, X, o, Y, Z, aa, ab int32
	var ac, c, ad, ae, p, af, ag, ah int32
	var d float64
	_, _ = u, ad
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203721
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	j = Fn22911(m, 82646704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203722
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn3419(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203723
	k = Fn4163(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203726
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto c
	}
	d = base.F64_neg(l2)
	l = k
	e = 1
d:
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-1) < 2 {
		r = l
		goto e
	}
	q = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	r = q
e:
	s = e + -1
	I = Fn1709(m, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203727
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203728
	t = Fn1706(m, l1, s, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203729
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	L = Fn2052(m, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch L + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203741
	o = Fn22911(m, 82573472)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203742
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	Fn1610(m, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203743
	Fn22925(m, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 32
	return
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
o:
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if n == 0 {
		goto c
	}
	ad = Fn3413(m, n, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203723
	p = Fn4163(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203726
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p != 0 {
		l = p
		e = e + 1
		goto d
	}
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203744
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ab = Fn12062(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = ab
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203739
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn22911(m, 83039216)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203740
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = d
	c = i
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203738
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	V = Fn12063(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203736
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn22911(m, 83039216)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203737
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = d
	c = h
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203735
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = Fn12062(m, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = S
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203733
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn22911(m, 83039216)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203734
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = l2
	c = g
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203732
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	P = Fn12063(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203730
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 83039216)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203731
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = l2
	c = f
	goto b
}
func Fn7848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, O, b, P, f, g, c, Q, R, S, u, h, i, T, j, k int32
	var U, v, V, W, X, l, n, d, Y, Z, aa, ab, w, ac, x, y int32
	var z, ad, o, p, A, B, C, ae, af, ag, D, q, e, ah, ai, aj int32
	var ak, E, al, F, G, H, am, r, s, I, J, K, an, ao, ap, aq int32
	var L, ar, as, at, t, au int32
	_, _, _, _, _ = R, W, af, ao, as
	N = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 533465002934275
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == N {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124208
	c = Fn22911(m, 82841920)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124211
	if g == 0 {
		goto b
	}
	R = Fn3462(m, g, c, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124212
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == u {
		goto b
	}
	i = h
c:
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if T <= l2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124215
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	k = j
e:
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if l1 < U {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124216
	v = Fn2054(m, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124217
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	W = Fn3413(m, k, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124215
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l != 0 {
		k = l
		goto e
	}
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
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124213
	L = Fn2054(m, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124214
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	as = Fn3413(m, i, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124212
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t != 0 {
		i = t
		goto c
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124219
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto b
	}
	d = Fn3618(m, n, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124221
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+16))
	if ab&-2 == 738 {
		x = d
		goto g
	}
	w = Fn25607(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	x = w
g:
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124222
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124224
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	z = Fn12510(m, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if z < y {
		goto h
	}
	o = z
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124226
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	A = 1
	if A < o {
		goto j
	}
	B = A
k:
	C = Fn2054(m, B)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if p == 0 {
		goto b
	}
	af = Fn3621(m, p, l2, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124230
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == D {
		goto b
	}
	e = Fn3618(m, q, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124232
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+16))
	if ak&-2 == 738 {
		F = e
		goto l
	}
	E = Fn25607(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	F = E
l:
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124233
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	H = Fn12493(m, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124234
	if H < G {
		goto m
	}
	r = H
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124236
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	I = 1
	if I < r {
		goto o
	}
	J = I
p:
	K = Fn2054(m, J)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124238
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	if s == 0 {
		goto b
	}
	ao = Fn3621(m, s, l1, K)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	m.G0 = b + 32
	return
h:
	o = y
	goto i
j:
	B = o
	goto k
m:
	r = G
	goto n
o:
	J = r
	goto p
}
func Fn8878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, A, b, B, C, n, D, E, o, F, p, G, H, q, I, r int32
	var J, c, K, L, N, f, O, g, P, s, Q, R, t, S, T, U int32
	var d, V, u, W, X, Y, Z, aa, v, ab, w, ac, e, ad, ae, af int32
	var h, ag, i, ah, x, ai, aj, y, ak, al, am, j, an, ao int32
	var k, l float64
	_, _ = Q, ai
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 203469780680707
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	if l3 == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47375
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	n = Fn15667(m, l3, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47376
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	k = Fn21108(m, n, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if base.F64_ne(k, k) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47377
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	F = *(*int32)(unsafe.Add(a, _consts[65]))
	p = Fn15667(m, l3, F, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47378
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	l = Fn21108(m, p, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if base.F64_eq(l, l) != 0 {
		goto e
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47379
	I = *(*int32)(unsafe.Add(a, _consts[65]))
	r = Fn15667(m, l3, I, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47380
	c = Fn22911(m, 82569200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47381
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47382
	N = *(*int32)(unsafe.Add(a, _consts[66]))
	f = Fn1572(m, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47384
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47386
	if g == s {
		goto b
	}
	Q = Fn1586(m, g, 34)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47387
	t = Fn1573(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47388
	T = Fn8458(m, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = T
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 32
	return j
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
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47392
	ab = *(*int32)(unsafe.Add(a, _consts[64]))
	w = Fn15667(m, l3, ab, v)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47393
	e = Fn22911(m, 82569200)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47394
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47395
	af = *(*int32)(unsafe.Add(a, _consts[66]))
	h = Fn1572(m, e, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47397
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47399
	if i == x {
		goto b
	}
	ai = Fn1586(m, i, 34)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47400
	y = Fn1573(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47401
	al = Fn8458(m, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = al
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47389
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 82758384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47390
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto b
	}
	u = 0
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = base.I32_div_s(l1-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47391
	Z = Fn8460(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Z
	goto c
}
func Fn8884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, A, b, B, C, n, D, E, o, F, p, G, H, q, I, r int32
	var J, c, K, L, N, f, O, g, P, s, Q, R, t, S, T, U int32
	var d, V, u, W, X, Y, Z, aa, v, ab, w, ac, e, ad, ae, af int32
	var h, ag, i, ah, x, ai, aj, y, ak, al, am, j, an, ao int32
	var k, l float64
	_, _ = Q, ai
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 202542067744771
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	if l3 == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47159
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	n = Fn15667(m, l3, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	k = Fn21108(m, n, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if base.F64_ne(k, k) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47161
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	F = *(*int32)(unsafe.Add(a, _consts[65]))
	p = Fn15667(m, l3, F, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	l = Fn21108(m, p, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if base.F64_eq(l, l) != 0 {
		goto e
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47163
	I = *(*int32)(unsafe.Add(a, _consts[65]))
	r = Fn15667(m, l3, I, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47164
	c = Fn22911(m, 82569200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47165
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47166
	N = *(*int32)(unsafe.Add(a, _consts[66]))
	f = Fn1572(m, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47168
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47170
	if g == s {
		goto b
	}
	Q = Fn1586(m, g, 34)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47171
	t = Fn1573(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47172
	T = Fn8458(m, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = T
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 32
	return j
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
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47176
	ab = *(*int32)(unsafe.Add(a, _consts[64]))
	w = Fn15667(m, l3, ab, v)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47177
	e = Fn22911(m, 82569200)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47178
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47179
	af = *(*int32)(unsafe.Add(a, _consts[66]))
	h = Fn1572(m, e, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47181
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47183
	if i == x {
		goto b
	}
	ai = Fn1586(m, i, 34)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47184
	y = Fn1573(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47185
	al = Fn8458(m, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = al
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47173
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 82759152)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47174
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto b
	}
	u = 0
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = base.I32_div_s(l1-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47175
	Z = Fn8460(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Z
	goto c
}
func Fn9390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, z, r, A, h, B, C, f, D, i, E, F, j, G int32
	var s, H, I, d, J, K, c, L, N, O, g, P, Q, R, S, t int32
	var T, k, e, U, V, W, X, l, n, Y, u, Z, v, aa, o, ab int32
	var ac, w, ad, ae, af, ag, ah, ai, p, aj, ak, al, am int32
	var q int64
	_, _, _, _ = W, ab, af, aj
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 51732881080327
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	if r&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = r | 1
	Fn9011(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12046
	h = Fn22911(m, 82646704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12047
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn3419(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12048
	f = Fn22911(m, 82907832)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12049
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	i = Fn22911(m, 82646704)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12050
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn3419(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12051
	j = Fn14626(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12053
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	s = Fn14628(m, j, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12054
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9012(m, f, i, h, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 12055
	d = Fn22911(m, 82569200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12056
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12058
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l0 == 0 {
		goto b
	}
	c = Fn3477(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12059
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12060
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(N < O) == 0 {
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12061
	g = Fn3478(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12063
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if uint32(S+-1403) < 2 {
		k = g
		goto h
	}
	t = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	k = t
h:
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12064
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	U = Fn5755(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12065
	W = Fn1723(m, d, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12066
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = Fn22911(m, 83347544)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12067
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	u = Fn1573(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12068
	Fn19194(m, n, u, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12070
	if l == o {
		goto b
	}
	ab = Fn3413(m, l, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12060
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ah < ai {
		goto g
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = b + 48
	return f
a:
	return 0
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
f:
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12075
	if p == 0 {
		goto b
	}
	aj = Fn3482(m, p, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12071
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if e == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12073
	ad = Fn1709(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn1847(m, d, e, 0, ad+-1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9570(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var g, n, b, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, c, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, f, aj, h, ak, al, am, d, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, i, aA, j, aB, aC, k, aD, l, aE, aF int32
	var aG, e, aH, aI int32
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177888
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l1 == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177889
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+208))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177890
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+160))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177891
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+100))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177892
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+180))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177893
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+204))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177894
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+164))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177895
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+128))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177896
	c = Fn22911(m, 82918320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177897
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+140))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = base.I32_div_s(c-ah, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	e = c
c:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aH
	m.G0 = b + 32
	return e
d:
	Fn22909(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177904
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+ay<<3)+208))
	i = m.T0[az].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	j = 177906
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto i
	}
	k = 68
j:
	aD = *(*int32)(unsafe.Add(a, uint32(aB+aC<<3+k)))
	l = m.T0[aD].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177907
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	aF = Fn9571(m, l0, l)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		e = aF
		goto c
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177902
	d = Fn22911(m, 82918576)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177903
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+136))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = base.I32_div_s(d-av, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	e = d
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177898
	f = Fn1944(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177900
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto d
	}
	h = Fn1945(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177901
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	al = Fn9571(m, l0, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = al
	goto c
g:
	j = 177905
	goto h
i:
	k = 144
	goto j
}
func Fn9814(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64) {
	a := m.M
	var r, s, b, t, c, u, v, w, x, y, z, A, B, C, D, E int32
	var F, k, G, i, H, l, I, J, K, L, e, N, O, P, Q, R int32
	var f, S, T, U, V, g, W, j, X, Y, Z, aa, ab, ac, ad, ae int32
	var h, d, n, o, p, q float64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 135417
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	c = Fn12007(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135418
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135420
	Fn12013(m, c, float64(0), float64(10))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135421
	h = float64(0)
	d = base.F64_mul(l2, float64(0.5))
	Fn12016(m, c, h, h, d, h, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135422
	n = float64(0)
	Fn12016(m, c, d, n, l2, n, l2, float64(10))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135423
	o = base.F64_add(l3, float64(-10))
	Fn12015(m, c, l2, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135424
	Fn12016(m, c, l2, l3, d, l3, d, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135425
	p = float64(0)
	Fn12016(m, c, d, l3, p, l3, p, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135426
	Fn12015(m, c, float64(0), float64(10))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135427
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135428
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+120))
	m.T0[E].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135429
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn9815(m, b, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135430
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	i = Fn12395(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135432
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	l = Fn12321(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135433
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	e = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l1, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135435
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+120))
	m.T0[Q].(func(*base.Module, int32, int32))(m, e, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135436
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 83039216)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135437
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135438
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+192))
	g = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135439
	j = Fn22911(m, 83113704)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	q = float64(10)
	Fn13724(m, j, q, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135442
	if g == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+120))
	m.T0[ab].(func(*base.Module, int32, int32))(m, g, j)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ad
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn10182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, f, r, g, s, t, u, v, w int32
	var x, y, z, A, B, d, C, D, E, F, h, G, H, I, J, K int32
	var L, N, e, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, i, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, j, ar, as, at, au, av, aw, ax, ay, az, aA int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k, u, w, z, E, H, K, Q, S, Y, ae, ai, ao, as, av
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64591
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64592
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64593
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64594
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[68]))
	f = Fn15668(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64595
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn5512(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	t = *(*int32)(unsafe.Add(a, _consts[69]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64597
	w = Fn1723(m, c, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64598
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = *(*int32)(unsafe.Add(a, _consts[70]))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64599
	B = *(*int32)(unsafe.Add(a, _consts[71]))
	d = Fn15668(m, l2, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	E = Fn1723(m, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64601
	h = Fn5512(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64602
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = Fn1723(m, c, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = *(*int32)(unsafe.Add(a, _consts[73]))
	K = Fn1723(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64604
	N = *(*int32)(unsafe.Add(a, _consts[74]))
	e = Fn15668(m, l2, N, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64605
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	P = *(*int32)(unsafe.Add(a, _consts[75]))
	Q = Fn1723(m, c, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64606
	S = Fn1723(m, c, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64607
	U = *(*int32)(unsafe.Add(a, _consts[76]))
	V = Fn15667(m, l2, U, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64608
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	Y = Fn1723(m, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64609
	aa = *(*int32)(unsafe.Add(a, _consts[46]))
	ab = Fn15667(m, l2, aa, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64610
	ad = *(*int32)(unsafe.Add(a, _consts[78]))
	ae = Fn1723(m, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64611
	ag = *(*int32)(unsafe.Add(a, _consts[46]))
	i = Fn15667(m, l2, ag, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64612
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	ai = Fn1723(m, c, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64613
	ak = *(*int32)(unsafe.Add(a, _consts[79]))
	al = Fn15667(m, l2, ak, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64614
	an = *(*int32)(unsafe.Add(a, _consts[80]))
	ao = Fn1723(m, c, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64615
	aq = *(*int32)(unsafe.Add(a, _consts[79]))
	j = Fn15667(m, l2, aq, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64616
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	as = Fn1723(m, c, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64617
	au = *(*int32)(unsafe.Add(a, _consts[81]))
	av = Fn1723(m, c, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64618
	ax = Fn1573(m, c)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		az = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = az
		m.G0 = b + 32
		return ax
	}
a:
	return 0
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
}
func Fn10405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, w, b, x, y, z, A, f, B, o, k, C, c, D, E, F int32
	var g, G, p, H, I, J, K, L, l, q, d, N, r, h, O, i int32
	var P, Q, R, S, T, j, U, V, W, X, Y, s, t, Z, aa, ab int32
	var ac, u, ad, ae, af, ag, ah, ai int32
	var n int64
	var aj, e, ak, al, am float64
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 700517755912198
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if l1 == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163103
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+184))
	f = m.T0[A].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163104
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	k = Fn10400(m, l0, o, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163105
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163107
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto b
	}
	c = Fn3509(m, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163109
	E = Fn3517(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	e = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163110
	g = Fn3518(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	p = 0
	if g == p {
		l = p
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-1) < 2 {
		l = g
		goto c
	}
	K = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = K
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163112
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	d = Fn13790(m, l, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163113
	if d == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163114
	h = Fn13895(m, d, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163115
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = Fn22911(m, 83039216)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163116
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163118
	ak = *(*float64)(unsafe.Add(a, uint32(h)+16))
	al = Fn13894(m, d, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_sub(base.F64_add(e, ak), al)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = float64(5)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163119
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+192))
	j = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163121
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+120))
	m.T0[X].(func(*base.Module, int32, int32))(m, j, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if base.F64_gt(e, float64(0)) == 0 {
		goto f
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163122
	t = Fn12180(m, float64(0.3))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+192))
	u = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l1, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	Fn10299(m, b, u, e, float64(0), base.F64_add(aj, float64(10)))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163109
	am = *(*float64)(unsafe.Add(a, uint32(h)+16))
	af = Fn3517(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		e = base.F64_add(e, am)
		goto e
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 48
	return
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
	return
}
func Fn11291(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var w, x, b, y, z, j, A, B, C, D, e, E, k, F, G, H int32
	var I, c, J, l, K, n, L, h, N, d, o, p, O, P, Q, q int32
	var R, f, S, T, U, V, r, s, W, X, Y, Z, g, aa, ab, ac int32
	var ad, ae, t, af, i, ag, u, ah, ai, aj, ak int32
	var v int64
	var al float64
	w = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 673313433059333
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	Fn11219(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156769
	j = Fn11215(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156770
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156771
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+192))
	e = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156772
	k = Fn12062(m, float64(6))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156774
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+192))
	c = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156775
	l = Fn13861(m, base.F64_add(l2, float64(2)))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	n = Fn11210(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156777
	h = Fn11211(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	d = n
	o = h
d:
	p = Fn2906(m, o, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156780
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156781
	P = Fn2923(m, d, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < P {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156782
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	q = Fn11777(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156784
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+100))
	al = m.T0[U].(func(*base.Module, int32, int32) float64)(m, f, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156785
	s = Fn12063(m, al)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156786
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156787
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+192))
	g = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+120))
	m.T0[ad].(func(*base.Module, int32, int32))(m, g, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156790
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	t = Fn11288(m, l0, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156777
	i = Fn11211(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i != 0 {
		d = t
		o = i
		goto d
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
a:
	return
c:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 156792
	if l0 == u {
		goto b
	}
	Fn11225(m, l0, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 156793
	Fn11289(m, l0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	m.G0 = b + 48
	return
	goto c
}
func Fn11379(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, c, y, g, z, d, A, B, C, h, D int32
	var E, F, q, G, i, H, I, J, K, j, L, N, O, e, P, Q int32
	var R, S, T, U, k, V, f, W, X, Y, l, Z, aa, ab, r, ac int32
	var n, ad, ae, af, ag, o, ah, ai, aj, p, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au int32
	var s int64
	_, _, _ = t, E, aa
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 546577538088964
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = Fn25510(m, 82509136)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = Fn22907(m, w, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127261
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = Fn22911(m, 82509904)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127263
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127264
	C = *(*int32)(unsafe.Add(a, _consts[82]))
	h = Fn1572(m, d, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127266
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	E = Fn1572(m, h, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn1573(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127268
	i = Fn22911(m, 82509392)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127269
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	I = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn413(m, i, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127270
	Fn419(m, g, q, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(j)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127271
	P = Fn415(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127272
	k = Fn22911(m, 82509904)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127273
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	f = Fn22911(m, 82569200)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127274
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1584(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127275
	Y = *(*int32)(unsafe.Add(a, _consts[84]))
	l = Fn1572(m, f, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127277
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	aa = Fn1572(m, l, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127278
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = Fn1573(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127279
	n = Fn22911(m, 82509392)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127280
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	ae = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn413(m, n, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127281
	Fn419(m, k, r, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = 0
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = base.I32_div_s(c-ai, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ah+aj))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127282
	p = Fn22911(m, 82509392)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127283
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	al = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn413(m, p, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = base.I32_div_s(c-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127284
	ar = Fn409(m, c)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = at
		m.G0 = b + 32
		return ar
	}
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
}
func Fn11947(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, E, b, F, n, G, w, f, h, d, H, o, I, p, J, i int32
	var x, K, y, L, z, N, O, P, Q, R, S, T, A, U, c, q int32
	var V, e, j, W, k, X, Y, l, Z, r, B, aa, s, ab, ac, ad int32
	var g, C, t, u, ae, af, ag, ah int32
	var D int64
	v = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 758280771076100
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if l1 == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176552
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	n = Fn1709(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n < 1 {
		t = v
		goto g
	}
	w = 0
	f = w
	h = w
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176553
	d = Fn1702(m, l1, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 92 < d {
		goto i
	}
	if d == 92 {
		goto j
	}
	if 34 < d {
		g = f
		goto d
	}
	if d == 34 {
		goto k
	}
	if 31 < d {
		g = f
		goto d
	}
	switch d + -9 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 4:
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176554
	o = Fn22907(m, 82491784, 6)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = (o + 13) & -2
	*(*int64)(unsafe.Add(a, uint32(p))) = 13511005048209500
	J = 0
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176555
	if i == J {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176556
	x = int32(uint32(d)>>4) & 15
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if K <= x {
		goto e
	}
	y = (i + 13) & -2
	L = int32(*(*uint16)(unsafe.Add(a, uint32(y+x<<1))))
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176557
	z = d & 15
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N <= z {
		goto e
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y+z<<1))))
	*(*uint16)(unsafe.Add(a, uint32(p)+10)) = uint16(O)
	c = o
c:
	if c == 0 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176559
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	Fn11975(m, q, l1, f, h-f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176560
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176562
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if W <= X-j {
		s = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176563
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn11887(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176564
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if j <= Z {
		s = l
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176566
	if r == B {
		goto b
	}
	Fn1821(m, r, c, 0, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
o:
	g = h + 1
d:
	C = h + 1
	if n != C {
		f = g
		h = C
		goto h
	}
	t = g
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176569
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	if u != 0 {
		goto p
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
p:
	Fn11975(m, u, l1, t, n-t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 32
	return
e:
	Fn22930(m)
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
i:
	if d&2147483646 != 8232 {
		g = f
		goto d
	}
	if d == 8232 {
		goto q
	}
	A = 89440116
r:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	c = U
	goto c
j:
	T = *(*int32)(unsafe.Add(a, _consts[88]))
	c = T
	goto c
k:
	S = *(*int32)(unsafe.Add(a, _consts[89]))
	c = S
	goto c
m:
	R = *(*int32)(unsafe.Add(a, _consts[90]))
	c = R
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, _consts[91]))
	c = Q
	goto c
l:
	P = *(*int32)(unsafe.Add(a, _consts[92]))
	c = P
	goto c
q:
	A = 89440112
	goto r
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 176567
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Fn2248(m, c, 0, s, ab, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad + j
	goto o
}
func Fn12382(m *base.Module, l0 int32, l1 float32) int32 {
	a := m.M
	var aJ, aK, b, aL, I, J, K, aM, aN, aO, aP, aQ, aR, X, Y, Z int32
	var aS, aa, ab, ac, aT, ad, ae, af, aU, ag, ah, ai, p, aV, e, aW int32
	var aX, aj, ak, L, al, N, am, aY, y, an, O, ao, q, d, f, c float32
	var P, F, i, ap, r, aq, ar, j, g, G, k, as, s, at, au, l float32
	var h, Q, H, n, av, t, aw, ax, o, z, ay, az, A, B, aA, aB float32
	var C, D, aC, aD, E, aE, R, S float32
	var aF, T, u, aG, U, v, aH, V, w, aI, W, x float64
	aJ = 0
	aK = m.G0
	b = aK - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 82360
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	if l0 == aJ {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82361
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I <= 0 {
		goto c
	}
	J = (l0 + 15) & -4
	aX = *(*float32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82362
	if I == 1 {
		goto c
	}
	aj = *(*float32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82363
	if uint32(I) <= 2 {
		goto c
	}
	ak = float32(0)
	if base.F32_lt(aj, ak) != 0 {
		goto w
	}
	L = aj
x:
	if base.F32_gt(L, float32(100)) != 0 {
		goto y
	}
	al = L
z:
	N = base.F32_div(al, float32(100))
	am = *(*float32)(unsafe.Add(a, uint32(J)+8))
	aY = Fn25656(m, aX, float32(360))
	a = m.M
	y = base.F32_div(aY, float32(360))
	an = float32(0)
	if base.F32_lt(am, an) != 0 {
		goto A
	}
	O = am
B:
	if base.F32_gt(O, float32(100)) != 0 {
		goto C
	}
	ao = O
D:
	q = base.F32_div(ao, float32(100))
	if base.F32_lt(q, float32(0.5)) == 0 {
		goto E
	}
	d = base.F32_mul(base.F32_add(N, float32(1)), q)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 82364
	f = float32(0)
	c = base.F32_sub(base.F32_add(q, q), d)
	P = base.F32_add(y, float32(0.33333334))
	if base.F32_lt(P, f) != 0 {
		goto G
	}
	F = P
H:
	if base.F32_gt(F, float32(1)) != 0 {
		goto I
	}
	i = F
J:
	if base.F32_lt(base.F32_mul(i, float32(6)), float32(1)) != 0 {
		goto K
	}
	if base.F32_lt(base.F32_add(i, i), float32(1)) != 0 {
		ap = d
		goto j
	}
	if base.F32_lt(base.F32_mul(i, float32(3)), float32(2)) != 0 {
		goto L
	}
	r = c
k:
	if base.F32_ne(f, f) != 0 {
		ar = f
		goto l
	}
	if base.F32_ne(base.F32_div(float32(1), f), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto d
	}
	if base.F32_ne(f, float32(0)) != 0 {
		goto d
	}
	if base.F32_ne(r, float32(0)) != 0 {
		goto d
	}
	j = r
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82365
	g = float32(0)
	if base.F32_lt(y, g) != 0 {
		goto N
	}
	G = y
O:
	if base.F32_gt(G, float32(1)) != 0 {
		goto P
	}
	k = G
Q:
	if base.F32_lt(base.F32_mul(k, float32(6)), float32(1)) != 0 {
		goto R
	}
	if base.F32_lt(base.F32_add(k, k), float32(1)) != 0 {
		as = d
		goto m
	}
	if base.F32_lt(base.F32_mul(k, float32(3)), float32(2)) != 0 {
		goto S
	}
	s = c
n:
	if base.F32_ne(g, g) != 0 {
		au = g
		goto o
	}
	if base.F32_ne(base.F32_div(float32(1), g), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto e
	}
	if base.F32_ne(g, float32(0)) != 0 {
		goto e
	}
	if base.F32_ne(s, float32(0)) != 0 {
		goto e
	}
	l = s
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82366
	h = float32(0)
	Q = base.F32_add(y, float32(-0.33333334))
	if base.F32_lt(Q, h) != 0 {
		goto U
	}
	H = Q
V:
	if base.F32_gt(H, float32(1)) != 0 {
		goto W
	}
	n = H
X:
	if base.F32_lt(base.F32_mul(n, float32(6)), float32(1)) != 0 {
		goto Y
	}
	if base.F32_lt(base.F32_add(n, n), float32(1)) != 0 {
		av = d
		goto p
	}
	if base.F32_lt(base.F32_mul(n, float32(3)), float32(2)) != 0 {
		goto Z
	}
	t = c
q:
	if base.F32_ne(h, h) != 0 {
		ax = h
		goto r
	}
	if base.F32_ne(base.F32_div(float32(1), h), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto f
	}
	if base.F32_ne(h, float32(0)) != 0 {
		goto f
	}
	if base.F32_ne(t, float32(0)) != 0 {
		goto f
	}
	o = t
aa:
	z = float32(1)
	if base.F32_ne(j, j) != 0 {
		az = j
		goto s
	}
	if base.F32_ne(j, float32(0)) != 0 {
		goto g
	}
	if base.F32_ne(z, float32(0)) != 0 {
		goto g
	}
	if base.F32_ne(base.F32_div(float32(1), z), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto g
	}
	A = z
ab:
	B = float32(1)
	if base.F32_ne(l, l) != 0 {
		aB = l
		goto t
	}
	if base.F32_ne(l, float32(0)) != 0 {
		goto h
	}
	if base.F32_ne(B, float32(0)) != 0 {
		goto h
	}
	if base.F32_ne(base.F32_div(float32(1), B), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto h
	}
	C = B
ac:
	D = float32(1)
	if base.F32_ne(o, o) != 0 {
		aD = o
		goto u
	}
	if base.F32_ne(o, float32(0)) != 0 {
		goto i
	}
	if base.F32_ne(D, float32(0)) != 0 {
		goto i
	}
	if base.F32_ne(base.F32_div(float32(1), D), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto i
	}
	E = D
ad:
	if 2139095039 < base.I32_reinterpret_f32(A)&2147483647 {
		goto a
	}
	if 2139095039 < base.I32_reinterpret_f32(C)&2147483647 {
		goto a
	}
	if 2139095039 < base.I32_reinterpret_f32(E)&2147483647 {
		goto a
	}
	aE = float32(0)
	if base.F32_lt(l1, aE) != 0 {
		goto ae
	}
	R = l1
af:
	if base.F32_gt(R, float32(1)) != 0 {
		goto ag
	}
	S = R
ah:
	if 2139095039 < base.I32_reinterpret_f32(S)&2147483647 {
		goto a
	}
	if base.F32_lt(A, float32(0)) != 0 {
		goto a
	}
	if base.F32_gt(A, float32(1)) != 0 {
		goto a
	}
	if base.F32_lt(C, float32(0)) != 0 {
		goto a
	}
	if base.F32_gt(C, float32(1)) != 0 {
		goto a
	}
	if base.F32_lt(E, float32(0)) != 0 {
		goto a
	}
	if base.F32_gt(E, float32(1)) == 0 {
		goto ai
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82373
	K = Fn22911(m, 82573472)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82374
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	Fn1610(m, K)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82375
	Fn22925(m, K)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82367
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = base.F64_promote_f32(base.F32_mul(A, float32(255)))
	T = base.F64_floor(aF)
	if base.F64_ge(base.F64_sub(aF, T), float64(0.5)) != 0 {
		goto aj
	}
	u = T
ak:
	if base.F64_lt(base.F64_abs(u), float64(2.147483648e+09)) == 0 {
		goto al
	}
	Z = base.I32_trunc_sat_f64_s(u)
am:
	*(*int32)(unsafe.Add(a, _consts[0])) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82368
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = base.F64_promote_f32(base.F32_mul(C, float32(255)))
	U = base.F64_floor(aG)
	if base.F64_ge(base.F64_sub(aG, U), float64(0.5)) != 0 {
		goto an
	}
	v = U
ao:
	if base.F64_lt(base.F64_abs(v), float64(2.147483648e+09)) == 0 {
		goto ap
	}
	ac = base.I32_trunc_sat_f64_s(v)
aq:
	*(*int32)(unsafe.Add(a, _consts[0])) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82369
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = base.F64_promote_f32(base.F32_mul(E, float32(255)))
	V = base.F64_floor(aH)
	if base.F64_ge(base.F64_sub(aH, V), float64(0.5)) != 0 {
		goto ar
	}
	w = V
as:
	if base.F64_lt(base.F64_abs(w), float64(2.147483648e+09)) == 0 {
		goto at
	}
	af = base.I32_trunc_sat_f64_s(w)
au:
	*(*int32)(unsafe.Add(a, _consts[0])) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82370
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = base.F64_promote_f32(base.F32_mul(S, float32(255)))
	W = base.F64_floor(aI)
	if base.F64_ge(base.F64_sub(aI, W), float64(0.5)) != 0 {
		goto av
	}
	x = W
aw:
	if base.F64_lt(base.F64_abs(x), float64(2.147483648e+09)) == 0 {
		goto ax
	}
	ai = base.I32_trunc_sat_f64_s(x)
ay:
	*(*int32)(unsafe.Add(a, _consts[0])) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82371
	p = Fn22911(m, 83047504)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	e = 255
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ai & e & e
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = af & e & e
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ac & e & e
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z & e & e
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aW
	m.G0 = b + 32
	return p
c:
	Fn22930(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn22909(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	L = ak
	goto x
y:
	al = float32(100)
	goto z
E:
	d = base.F32_sub(base.F32_add(N, q), base.F32_mul(N, q))
	goto F
A:
	O = an
	goto B
C:
	ao = float32(100)
	goto D
j:
	r = ap
	goto k
K:
	ap = base.F32_add(c, base.F32_mul(base.F32_mul(base.F32_sub(d, c), float32(6)), i))
	goto j
G:
	F = base.F32_add(P, float32(1))
	goto H
I:
	i = base.F32_add(F, float32(-1))
	goto J
L:
	r = base.F32_add(c, base.F32_mul(base.F32_mul(base.F32_sub(d, c), float32(6)), base.F32_sub(float32(0.6666667), i)))
	goto k
l:
	j = ar
	goto M
d:
	if base.F32_ge(f, r) != 0 {
		goto az
	}
	aq = r
aA:
	ar = aq
	goto l
az:
	aq = f
	goto aA
m:
	s = as
	goto n
R:
	as = base.F32_add(c, base.F32_mul(base.F32_mul(base.F32_sub(d, c), float32(6)), k))
	goto m
N:
	G = base.F32_add(y, float32(1))
	goto O
P:
	k = base.F32_add(G, float32(-1))
	goto Q
S:
	s = base.F32_add(c, base.F32_mul(base.F32_mul(base.F32_sub(d, c), float32(6)), base.F32_sub(float32(0.6666667), k)))
	goto n
o:
	l = au
	goto T
e:
	if base.F32_ge(g, s) != 0 {
		goto aB
	}
	at = s
aC:
	au = at
	goto o
aB:
	at = g
	goto aC
p:
	t = av
	goto q
Y:
	av = base.F32_add(c, base.F32_mul(base.F32_mul(base.F32_sub(d, c), float32(6)), n))
	goto p
U:
	H = base.F32_add(Q, float32(1))
	goto V
W:
	n = base.F32_add(H, float32(-1))
	goto X
Z:
	t = base.F32_add(c, base.F32_mul(base.F32_mul(base.F32_sub(d, c), float32(6)), base.F32_sub(float32(0.6666667), n)))
	goto q
r:
	o = ax
	goto aa
f:
	if base.F32_ge(h, t) != 0 {
		goto aD
	}
	aw = t
aE:
	ax = aw
	goto r
aD:
	aw = h
	goto aE
s:
	A = az
	goto ab
g:
	if base.F32_le(j, z) != 0 {
		goto aF
	}
	ay = z
aG:
	az = ay
	goto s
aF:
	ay = j
	goto aG
t:
	C = aB
	goto ac
h:
	if base.F32_le(l, B) != 0 {
		goto aH
	}
	aA = B
aI:
	aB = aA
	goto t
aH:
	aA = l
	goto aI
u:
	E = aD
	goto ad
i:
	if base.F32_le(o, D) != 0 {
		goto aJ
	}
	aC = D
aK:
	aD = aC
	goto u
aJ:
	aC = o
	goto aK
ae:
	R = aE
	goto af
ag:
	S = float32(1)
	goto ah
b:
	return 0
al:
	if base.F64_gt(u, float64(0)) != 0 {
		goto aL
	}
	X = -2147483648
aM:
	if base.F64_ne(u, u) != 0 {
		goto aN
	}
	Y = X
aO:
	Z = Y
	goto am
aj:
	u = base.F64_add(T, float64(1))
	goto ak
aL:
	X = 2147483647
	goto aM
aN:
	Y = 0
	goto aO
ap:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aP
	}
	aa = -2147483648
aQ:
	if base.F64_ne(v, v) != 0 {
		goto aR
	}
	ab = aa
aS:
	ac = ab
	goto aq
an:
	v = base.F64_add(U, float64(1))
	goto ao
aP:
	aa = 2147483647
	goto aQ
aR:
	ab = 0
	goto aS
at:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aT
	}
	ad = -2147483648
aU:
	if base.F64_ne(w, w) != 0 {
		goto aV
	}
	ae = ad
aW:
	af = ae
	goto au
ar:
	w = base.F64_add(V, float64(1))
	goto as
aT:
	ad = 2147483647
	goto aU
aV:
	ae = 0
	goto aW
ax:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aX
	}
	ag = -2147483648
aY:
	if base.F64_ne(x, x) != 0 {
		goto aZ
	}
	ah = ag
a0:
	ai = ah
	goto ay
av:
	x = base.F64_add(W, float64(1))
	goto aw
aX:
	ag = 2147483647
	goto aY
aZ:
	ah = 0
	goto a0
}
func Fn12424(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var I, J, b, K, h, L, N, c, O, P, r, d, Q, R, S, n int32
	var T, U, V, W, u, X, e, Y, Z, aa, ab, ac, v, f, ad, ae int32
	var af, s, o, ag, w, ah, ai, aj, ak, al, j, k, am, an, ao, ap int32
	var x, t, aq, ar, as, at int32
	var y int64
	var z, au, av, p, aw, ax, A, ay, B, az, i, l, C, D, E, g float64
	var q, F, G, H float64
	_, _, _ = I, Z, aq
	I = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 789088571490308
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	h = Fn22911(m, 82646704)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183725
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn3419(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183726
	c = Fn22911(m, 83057736)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183727
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn12426(m, c, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183729
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		goto b
	}
	d = Fn3477(m, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183730
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183731
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(R < S) == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183732
	n = Fn3478(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183734
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if 4294967293 < uint32(W+-7613) {
		e = n
		goto l
	}
	u = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	e = u
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183735
	z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	au = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(z, au) == 0 {
		goto m
	}
	av = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_le(z, av) != 0 {
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183736
	p = *(*float64)(unsafe.Add(a, uint32(c)+16))
	aw = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(p, aw) == 0 {
		goto n
	}
	ax = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_le(p, ax) != 0 {
		goto c
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183737
	A = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_le(A, p) == 0 {
		goto o
	}
	ay = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(A, ay) != 0 {
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183738
	B = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_le(B, p) == 0 {
		goto f
	}
	az = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(B, az) == 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183739
	Fn3502(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183741
	if h == 0 {
		goto b
	}
	Z = Fn3413(m, h, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183731
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab < ac {
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183743
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if h == v {
		goto b
	}
	f = Fn3477(m, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183744
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183745
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ae < af {
		goto p
	}
	x = c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183752
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if t == 0 {
		goto b
	}
	aq = Fn3413(m, t, x)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		as = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = as
		m.G0 = b + 32
		return
	}
a:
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
p:
	s = c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183746
	o = Fn3478(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183747
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	w = 0
	if o == w {
		j = w
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah+ai<<3)+16))
	if 4294967293 < uint32(aj+-7613) {
		j = o
		goto g
	}
	ak = Fn25607(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = ak
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183748
	k = Fn22911(m, 83057736)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183749
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if j == 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(j)+8))
	if base.F64_ne(i, i) != 0 {
		D = i
		goto h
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
s:
	g = *(*float64)(unsafe.Add(a, uint32(s)+16))
	q = *(*float64)(unsafe.Add(a, uint32(j)+16))
	if base.F64_ne(g, g) != 0 {
		G = g
		goto i
	}
	if base.F64_ne(base.F64_div(float64(1), g), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(q, float64(0)) != 0 {
		goto e
	}
	H = q
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183750
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn12426(m, k, E, H)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183745
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ao < ap {
		s = k
		goto r
	}
	x = k
	goto q
h:
	E = D
	goto s
d:
	if base.F64_le(i, l) != 0 {
		goto u
	}
	C = l
v:
	D = C
	goto h
u:
	C = i
	goto v
i:
	H = G
	goto t
e:
	if base.F64_ge(g, q) != 0 {
		goto w
	}
	F = q
x:
	G = F
	goto i
w:
	F = g
	goto x
}
func Fn12712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, A, b, B, f, c, C, D, E, d, F, G, q, H, I, J int32
	var r, K, L, N, s, O, P, e, Q, R, t, S, T, g, h, U int32
	var u, V, W, v, w, X, Y, Z, x, aa, ab, i, ac, ad, ae, j int32
	var af, y, ag, ah, ai, k, aj, ak, al, am, l, n, an, ao, ap int32
	var z, o int64
	p = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 793568222380038
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == p {
		goto b
	}
	c = Fn15345(m, f, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 184768
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184769
	D = Fn15346(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184770
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184771
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	d = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	F = Fn15347(m, c, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184772
	q = Fn15347(m, c, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184773
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	I = Fn21097(m, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184774
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	r = Fn15347(m, c, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	L = Fn21098(m, r, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184776
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if d == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184777
	O = Fn12935(m, d, base.F32_convert_i32_s(L))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = O
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184778
	Q = Fn15347(m, c, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		v = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184779
	t = Fn15347(m, c, 3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184781
	T = 0
	g = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == T {
		goto b
	}
	h = Fn12281(m, g, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184783
	if e == u {
		goto b
	}
	V = Fn13361(m, e, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = V
e:
	w = 0
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = base.I32_div_s(l4-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184787
	x = Fn15347(m, c, 4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184788
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	Fn12876(m, l4, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = 0
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = base.I32_div_s(l4-ad, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ac+ae))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 184789
	j = Fn15347(m, c, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184791
	if j == y {
		goto b
	}
	ag = Fn1709(m, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 48
	return ag
f:
	l = b + 24
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184784
	n = Fn22911(m, 83056168)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184785
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn1610(m, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184786
	Fn22925(m, n)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184792
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn22911(m, 82587408)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184793
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1610(m, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184794
	Fn22925(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, A, b, B, n, c, C, D, f, E, o, F, G, p, d, q int32
	var H, I, g, J, K, x, r, h, L, N, O, P, Q, R, s, S int32
	var T, e, i, U, V, W, y, j, X, Y, Z, k, aa, t, ab, ac int32
	var ad, ae, af, u, ag, l, ah, ai, aj, ak, al, am, v, an, ao, ap int32
	var aq int32
	var w int64
	z = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 793130135715847
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == z {
		goto b
	}
	c = Fn394(m, n, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184666
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184667
	D = *(*int32)(unsafe.Add(a, _consts[94]))
	f = Fn391(m, c, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184668
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = Fn405(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184669
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if G == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184670
	if l4 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	q = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if H == q {
		e = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184671
	I = *(*int32)(unsafe.Add(a, _consts[95]))
	g = Fn391(m, c, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184672
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if K < 1 {
		e = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184673
	x = 0
	r = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	h = Fn3618(m, g, x)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184675
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184676
	if h == 0 {
		s = x
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if uint32(P+-1) < 2 {
		s = h
		goto d
	}
	Q = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = Q
d:
	S = Fn12367(m, r, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184678
	if d == 0 {
		goto b
	}
	i = Fn12883(m, d, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e == 0 {
		y = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184680
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	V = Fn13362(m, i, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = V
g:
	j = 0
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = base.I32_div_s(l4-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184681
	k = Fn3618(m, f, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184683
	if k == t {
		u = t
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+16))
	if uint32(ad+-1) < 2 {
		u = k
		goto e
	}
	ae = Fn25607(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = ae
e:
	Fn12876(m, l4, u)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 0
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = base.I32_div_s(l4-ai, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ah+aj))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184685
	if o == l {
		goto b
	}
	ak = Fn1709(m, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 48
	return ak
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
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184686
	v = Fn22911(m, 82587408)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184687
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	Fn1610(m, v)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184688
	Fn22925(m, v)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, F, c, G, H, I, J, v, K, e, L, k, g, N, O, P int32
	var i, Q, l, R, b, w, f, x, y, z, n, o, p, A, S, T int32
	var U, h, q, V, W, B, X, Y, Z, aa, d, ab, C, ac, ad, j int32
	var ae, af, ag, ah, D, ai, aj, ak, al, am, r, an, ao, ap, aq int32
	var s int64
	var t, ar, as, at, au, u, av float64
	E = 0
	F = m.G0
	c = F - 48
	m.G0 = c
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 212867169124358
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	if l1 == E {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49563
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+184))
	v = m.T0[J].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49564
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	e = Fn13616(m, l0, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49566
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	if k == 0 {
		goto b
	}
	g = Fn3477(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49567
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49568
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(O < P) == 0 {
		goto e
	}
	t = float64(0)
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49569
	i = Fn3478(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49570
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if i != 0 {
		goto g
	}
	h = 0
	q = l
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49571
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(q+V<<3)+184))
	B = m.T0[W].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49572
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49573
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+152))
	d = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, h, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, _consts[96]))
	if C == ac {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, _consts[24]))
	if C != ad {
		u = float64(0)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49574
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49575
	if d == 0 {
		goto b
	}
	ar = *(*float64)(unsafe.Add(a, uint32(e)+16))
	as = *(*float64)(unsafe.Add(a, uint32(d)+16))
	u = base.F64_sub(ar, as)
d:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49578
	j = Fn22911(m, 83039216)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49579
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49580
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+192))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49581
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+148))
	m.T0[al].(func(*base.Module, int32, int32))(m, h, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49582
	if d == r {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49568
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if an < ao {
		t = base.F64_add(t, av)
		goto f
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ap
	m.G0 = c + 48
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
g:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	b = *(*int32)(unsafe.Add(a, uint32(l+R<<3)+16))
	w = -28
	f = -2
	x = -4
	y = -42
	z = -12
	n = -14
	o = -22
	p = -10
	A = -20
	if base.B2i32(uint32(b+-1415) < 6894)&base.B2i32(uint32(b+-1432) < 4294967291)&(base.B2i32(uint32(b+-1462) < uint32(w))&base.B2i32(uint32(b+-1839) < 4294966921))&(base.B2i32(uint32(b+-1843) < uint32(f))&base.B2i32(uint32(b+-2051) < uint32(f)))&(base.B2i32(uint32(b+-2183) < 4294967166)&base.B2i32(uint32(b+-3705) < 4294965776))&(base.B2i32(uint32(b+-3769) < 4294967234)&base.B2i32(uint32(b+-4049) < 4294967018))&(base.B2i32(uint32(b+-4371) < 4294966976)&base.B2i32(uint32(b+-4381) < uint32(x)))&(base.B2i32(uint32(b+-4719) < 4294966960)&base.B2i32(uint32(b+-4865) < 4294967152))&(base.B2i32(uint32(b+-4875) < 4294967288)&base.B2i32(uint32(b+-5019) < 4294967154))&(base.B2i32(uint32(b+-5109) < 4294967208)&base.B2i32(uint32(b+-5607) < 4294966800))&(base.B2i32(uint32(b+-5703) < 4294967202)&base.B2i32(uint32(b+-5711) < uint32(f)))&base.B2i32(uint32(b&-9+-5717) < uint32(f))&(base.B2i32(uint32(b+-5771) < uint32(y))&base.B2i32(uint32(b+-6061) < 4294967090))&(base.B2i32(uint32(b+-6529) < 4294966832)&base.B2i32(uint32(b+-6763) < 4294967064))&(base.B2i32(uint32(b+-6819) < 4294967246)&base.B2i32(uint32(b+-6835) < uint32(z)))&(base.B2i32(uint32(b+-6857) < 4294967278)&base.B2i32(uint32(b+-6873) < uint32(n)))&(base.B2i32(uint32(b+-6901) < uint32(o))&base.B2i32(uint32(b+-6915) < uint32(p)))&(base.B2i32(uint32(b+-6925) < uint32(f))&base.B2i32(uint32(b+-6955) < uint32(w)))&(base.B2i32(uint32(b+-7069) < 4294967226)&base.B2i32(uint32(b+-7073) < uint32(f)))&(base.B2i32(uint32(b+-7191) < 4294967180)&base.B2i32(uint32(b+-7203) < uint32(p)))&(base.B2i32(uint32(b+-7221) < 4294967280)&base.B2i32(uint32(b+-7247) < 4294967272))&(base.B2i32(uint32(b+-7341) < 4294967204)&base.B2i32(uint32(b+-7363) < uint32(A)))&(base.B2i32(uint32(b+-7377) < uint32(z))&base.B2i32(uint32(b+-7391) < uint32(x)))&(base.B2i32(uint32(b+-7431) < 4294967258)&base.B2i32(uint32(b+-7447) < uint32(p)))&(base.B2i32(uint32(b+-7455) < 4294967290)&base.B2i32(uint32(b+-7483) < uint32(o)))&(base.B2i32(uint32(b+-7641) < 4294967140)&base.B2i32(uint32(b+-7707) < uint32(y)))&(base.B2i32(uint32(b+-7717) < uint32(f))&base.B2i32(uint32(b+-7741) < uint32(o)))&(base.B2i32(uint32(b+-7797) < uint32(A))&base.B2i32(uint32(b+-7813) < uint32(n)))&(base.B2i32(uint32(b+-7817) < uint32(f))&base.B2i32(uint32(b+-7833) < uint32(n)))&base.B2i32(uint32(b+-8307) < 4294966824) != 0 {
		h = i
		q = l
		goto c
	}
	S = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	h = S
	q = U
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49576
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 49577
	if d == 0 {
		goto b
	}
	at = *(*float64)(unsafe.Add(a, uint32(e)+16))
	au = *(*float64)(unsafe.Add(a, uint32(d)+16))
	u = base.F64_mul(base.F64_sub(at, au), float64(0.5))
	goto d
}
func Fn14041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, f, z, c, d, A, e, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, i, P, Q, R, g, S int32
	var T, U, V, W, X, Y, Z, j, aa, ab, ac, h, ad, ae, af, ag int32
	var k, ah, ai, aj, l, ak, n, al, am, an, ao, ap, o, aq, ar, as int32
	var p, at, q, au, av, aw, ax, ay, az, aA int32
	var r, s float32
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 6748
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6749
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
d:
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-1495) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	c = l2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6750
	d = Fn5754(m, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6751
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn5742(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6752
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6753
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	D = Fn1952(m, e, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6754
	F = *(*int32)(unsafe.Add(a, _consts[98]))
	G = Fn1952(m, e, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6755
	I = *(*int32)(unsafe.Add(a, _consts[99]))
	J = Fn1952(m, e, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6756
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	N = Fn1952(m, e, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6758
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6759
	P = *(*int32)(unsafe.Add(a, _consts[100]))
	Q = Fn1709(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Fn1703(m, d, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6760
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	T = Fn21105(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6761
	r = Fn2029(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if base.F32_gt(r, float32(0)) == 0 {
		goto b
	}
	*(*float32)(unsafe.Add(a, uint32(c)+36)) = base.F32_div(r, float32(96))
b:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = az
	m.G0 = b + 32
	return c
e:
	f = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6749
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	c = f
	goto f
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6772
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if d == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6773
	aq = *(*int32)(unsafe.Add(a, _consts[97]))
	ar = Fn1709(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	p = Fn1703(m, d, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6774
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = Fn14037(m, b, p)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = base.I32_div_s(c-ax, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aw+ay))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6768
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if d == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6769
	ah = *(*int32)(unsafe.Add(a, _consts[98]))
	ai = Fn1709(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = Fn1703(m, d, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn14037(m, b, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = base.I32_div_s(c-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6763
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6764
	aa = *(*int32)(unsafe.Add(a, _consts[99]))
	ab = Fn1709(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = Fn1703(m, d, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6765
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	ae = Fn21105(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6766
	s = Fn2029(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if base.F32_gt(s, float32(0)) == 0 {
		goto b
	}
	*(*float32)(unsafe.Add(a, uint32(c)+36)) = s
	goto b
j:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = base.I32_div_s(c-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	goto b
}
func Fn14050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, f, z, c, d, A, e, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, i, P, Q, R, g, S int32
	var T, U, V, W, X, Y, Z, j, aa, ab, ac, h, ad, ae, af, ag int32
	var k, ah, ai, aj, l, ak, n, al, am, an, ao, ap, o, aq, ar, as int32
	var p, at, q, au, av, aw, ax, ay, az, aA int32
	var r, s float32
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 6677
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6678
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
d:
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-1493) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	c = l2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6679
	d = Fn5754(m, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6680
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn5742(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6682
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	D = Fn1952(m, e, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6683
	F = *(*int32)(unsafe.Add(a, _consts[98]))
	G = Fn1952(m, e, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6684
	I = *(*int32)(unsafe.Add(a, _consts[99]))
	J = Fn1952(m, e, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6685
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	N = Fn1952(m, e, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6687
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6688
	P = *(*int32)(unsafe.Add(a, _consts[100]))
	Q = Fn1709(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Fn1703(m, d, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6689
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	T = Fn21105(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6690
	r = Fn2029(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if base.F32_gt(r, float32(0)) == 0 {
		goto b
	}
	*(*float32)(unsafe.Add(a, uint32(c)+36)) = base.F32_div(r, float32(96))
b:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = az
	m.G0 = b + 32
	return c
e:
	f = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6678
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	c = f
	goto f
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6701
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if d == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6702
	aq = *(*int32)(unsafe.Add(a, _consts[97]))
	ar = Fn1709(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	p = Fn1703(m, d, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6703
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = Fn14046(m, b, p)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = base.I32_div_s(c-ax, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aw+ay))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6697
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if d == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6698
	ah = *(*int32)(unsafe.Add(a, _consts[98]))
	ai = Fn1709(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = Fn1703(m, d, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6699
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn14046(m, b, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = base.I32_div_s(c-ao, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6692
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6693
	aa = *(*int32)(unsafe.Add(a, _consts[99]))
	ab = Fn1709(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = Fn1703(m, d, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6694
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	ae = Fn21105(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6695
	s = Fn2029(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if base.F32_gt(s, float32(0)) == 0 {
		goto b
	}
	*(*float32)(unsafe.Add(a, uint32(c)+36)) = s
	goto b
j:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = base.I32_div_s(c-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	goto b
}
func Fn14439(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, b, C, c, j, s, D, f, E, F, G, H, k, I, J int32
	var K, L, N, O, d, P, Q, R, l, g, e, S, T, U, t, u int32
	var V, W, n, v, w, X, Y, Z, o, aa, ab, ac, ad, ae, h, af int32
	var x, y, i, ag, ah, p, ai, aj, q, ak, r, al, z, am, an, ao int32
	var ap, aq, ar int32
	_, _, _, _, _, _, _ = A, G, J, V, Y, ab, am
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114489
	s = Fn1583(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114490
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	f = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114491
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114492
	G = Fn1586(m, f, 39)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114493
	k = Fn1572(m, f, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114495
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	J = Fn1586(m, k, 39)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 114496
	L = Fn1573(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = L
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114507
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if af != 0 {
		goto f
	}
	x = 8
g:
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	i = Fn22911(m, 82569200)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114508
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1584(m, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114509
	p = Fn1572(m, i, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114511
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[102]))
	q = Fn1572(m, p, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114513
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	r = Fn1572(m, q, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114515
	if r == z {
		goto b
	}
	am = Fn1586(m, r, 41)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 114516
	ao = Fn1573(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aq
	m.G0 = b + 32
	return ao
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114497
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 82569200)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114498
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Q = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn1721(m, d, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114499
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	g = l
	e = 0
h:
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if S <= e {
		goto i
	}
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114503
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	v = g
k:
	w = Fn3618(m, v, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	Y = Fn1572(m, d, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114499
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o != 0 {
		g = o
		e = e + 1
		goto h
	}
	goto b
e:
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	h = O
	goto c
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 114505
	aa = *(*int32)(unsafe.Add(a, _consts[104]))
	ab = Fn1723(m, d, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114506
	ad = Fn1573(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = ad
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	T = Fn14437(m, c, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114501
	if T != 0 {
		goto l
	}
	t = 752
m:
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	V = Fn1723(m, d, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114503
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	v = n
	goto k
l:
	t = 54744
	goto m
f:
	x = 40552
	goto g
}
func Fn15768(m *base.Module) {
	a := m.M
	var x, y, b, z, q, A, r, c, B, C, D, E, g, F, e, G int32
	var h, H, s, I, J, t, u, K, L, N, i, O, P, j, Q, R int32
	var S, T, v, k, U, V, W, l, X, Y, n, Z, aa, o, d, ab int32
	var ac, ad, ae, p, af, f, ag, ah, ai, aj, ak, al int32
	var w int64
	_ = ak
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 418059231690757
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	if q&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = q | 1
	Fn15768(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97338
	r = 0
	c = Fn5107(m, r, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97339
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn5109(m, c, 9, 14)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97340
	Fn5109(m, c, 32, 33)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97341
	Fn5109(m, c, 160, 161)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97342
	g = Fn5120(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97343
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	e = Fn5134(m, g, -536870870)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97344
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	h = Fn5127(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	s = Fn5133(m, e, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97346
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	J = *(*int32)(unsafe.Add(a, _consts[106]))
	t = -1
	u = Fn5102(m, J, 2, s, 0, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97347
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	Fn5103(m, g, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 97348
	N = *(*int32)(unsafe.Add(a, _consts[107]))
	i = Fn5119(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn5103(m, e, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97350
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	j = Fn5115(m, 101)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97351
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn5103(m, i, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 97352
	S = *(*int32)(unsafe.Add(a, _consts[108]))
	T = *(*int32)(unsafe.Add(a, _consts[109]))
	v = 0
	k = Fn5117(m, S, T, 1, 2, v, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97353
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn5103(m, j, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97354
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	l = Fn5119(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97355
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	Fn5103(m, k, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 97356
	n = Fn5115(m, 101)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn5103(m, l, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97358
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	d = Fn5107(m, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97359
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn5109(m, d, 9, 14)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97360
	Fn5109(m, d, 32, 33)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97361
	Fn5109(m, d, 160, 161)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97362
	p = Fn5120(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97363
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	f = Fn5134(m, p, -536870870)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97364
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	Fn5103(m, n, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 97365
	Fn5103(m, p, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97366
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn5103(m, f, h)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		ak = 0
		*(*int32)(unsafe.Add(a, _consts[111])) = u
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn15820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, B, b, C, D, E, p, F, G, H, I, e, J, f, K, g int32
	var L, q, N, O, r, s, c, P, h, Q, R, S, T, t, i, U int32
	var V, W, X, u, j, Y, Z, k, aa, ab, ac, ad, v, ae, l, af int32
	var w, ag, ah, ai, aj, n, ak, al, d, am, an, ao, ap, aq, o, ar int32
	var as, x, y, at, au, av, aw, ax, ay, az, aA int32
	var z int64
	_ = A
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 687701573500932
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = Fn12900(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = base.I32_div_s(l0-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	if l3 == p {
		goto c
	}
	I = 0
	e = *(*int32)(unsafe.Add(a, _consts[112]))
	if e == I {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160129
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	u = e
e:
	j = Fn5061(m, u, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160131
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[113]))
	k = Fn5020(m, j, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160132
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if ab&1 != 0 {
		goto f
	}
	Fn12826(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160134
	ad = 0
	v = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if k == ad {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	l = Fn2191(m, k, v, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160136
	if l == w {
		goto b
	}
	ag = Fn1709(m, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 160137
	ai = Fn5754(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = ai
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160138
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	ak = Fn25510(m, 82583304)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = Fn22907(m, ak, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = base.I32_div_s(d-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160139
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	o = Fn12483(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160141
	as = 0
	x = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if o == as {
		goto b
	}
	at = Fn12499(m, o, y, x, l4)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		av = 0
		aw = *(*int32)(unsafe.Add(a, _consts[10]))
		ax = *(*int32)(unsafe.Add(a, _consts[11]))
		ay = base.I32_div_s(l0-ax, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(aw+ay))) = uint8(av)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
		az = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = az
		m.G0 = b + 32
		return
	}
a:
	return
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
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	n = l1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160119
	J = *(*int32)(unsafe.Add(a, _consts[117]))
	f = Fn5116(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160120
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	g = Fn5127(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160121
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	q = Fn5133(m, f, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160122
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	O = *(*int32)(unsafe.Add(a, _consts[118]))
	r = 0
	s = -1
	c = Fn5102(m, O, r, q, r, s, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160123
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn5114(m, 38)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn5103(m, f, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 160125
	S = *(*int32)(unsafe.Add(a, _consts[119]))
	T = *(*int32)(unsafe.Add(a, _consts[120]))
	t = 0
	i = Fn5117(m, S, T, 1, 3, t, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160126
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn5103(m, h, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160127
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn5103(m, i, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 160129
	if c == X {
		goto b
	}
	u = c
	goto e
}
func Fn16285(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, b, N, l, f, r, O, P, Q, s, R, t, c, S, n int32
	var T, U, o, u, g, V, v, W, X, Y, Z, aa, h, w, ab, x int32
	var ac, y, ad, z, ae, p, af, A, d, e, B, ag, C, ah, D, ai int32
	var i, aj, j, ak, al, am, an, E, ao, F, G, ap, H, aq, I, k int32
	var ar, as int32
	var q, J int64
	K = 0
	L = m.G0
	b = L - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 770564377542663
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == K {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179413
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	r = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if uint32(Q+-5351) < 2 {
		t = f
		goto e
	}
	s = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	t = s
e:
	c = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if c == 0 {
		k = r
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S == 0 {
		k = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179414
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	n = Fn22911(m, 83110224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179415
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn13628(m, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	u = b + 32
	g = Fn24721(m, o, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	v = 0
	if g == v {
		h = v
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if Y&-2 == 5414 {
		h = g
		goto d
	}
	Z = Fn25607(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179419
	w = Fn16287(m, b, c, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179420
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	x = Fn16287(m, b, c, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179421
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	y = Fn16287(m, b, c, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179422
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	z = Fn16287(m, b, c, 3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179423
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	p = Fn13630(m, n, w, x, y, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = J
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179424
	if h == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if A < 5 {
		k = p
		goto c
	}
	d = p
	e = 4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179425
	B = Fn16287(m, b, c, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179426
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = Fn16287(m, b, c, e+1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179427
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = Fn16287(m, b, c, e+2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179428
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179429
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179430
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = Fn3618(m, i, aj+-1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179433
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(al+am<<3)+16))
	if uint32(an+-6265) < 2 {
		F = j
		goto g
	}
	E = Fn25607(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	F = E
g:
	G = Fn13574(m, F)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179434
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	H = Fn13630(m, d, G, B, C, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = e + 3
	if I < A {
		d = H
		e = I
		goto f
	}
	k = H
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ar
	m.G0 = b + 48
	return k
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
	return 0
}
func Fn16321(m *base.Module) int32 {
	a := m.M
	var g, E, b, i, j, r, s, d, h, t, u, F, G, v, w, H int32
	var I, J, K, L, x, c, e, k, f, y, l, N, n, o, O, P int32
	var Q, R, S, z, T, A, U, V, W, X, Y, Z, B, C, p, D int32
	var aa, q, ab, ac, ad, ae, af int32
	var ag int64
	_ = F
	g = 0
	E = m.G0
	b = E - 208
	m.G0 = b
	i = b + 184
	j = b + 188
	r = -1
	s = g
	d = g
	h = g
	t = g
	u = g
d:
	if r == 1 {
		c = s
		e = h
		k = t
		f = u
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 41719
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	v = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
	w = *(*int32)(unsafe.Add(a, _consts[121]))
	if w&v != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = w | 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	Fn16340(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 41720
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	I = Fn25522(m, 83235264)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	Fn1612(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 4
	x = b + 4
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = b
	c = i
	e = b + 176
	k = 0
	f = j
e:
	if k != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, _consts[122]))
	if y != 0 {
		n = d
		o = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 41721
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	l = Fn16357(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = l
	n = l
	o = l
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 41722
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	O = Fn25522(m, 83235264)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	Fn1614(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 208
	return o
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto j
b:
	goto k
a:
	Z = int32(m.ExcTag)
	ag = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return 0
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(S)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if k != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	T = 0
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = T
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = 41723
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	U = Fn25522(m, 83235264)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	Fn1614(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 41724
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	Fn22925(m, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	Fn95(m, z, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
l:
	B = int32(ag)
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	p = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if D == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if aa == b {
		goto o
	}
	q = 0
p:
	if q != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+204))
		ac = *(*int32)(unsafe.Add(a, uint32(b)+200))
		ad = *(*int32)(unsafe.Add(a, uint32(b)+196))
		ae = *(*int32)(unsafe.Add(a, uint32(b)+192))
		r = q
		s = ac
		d = ae
		h = ad
		t = C
		u = ab
		goto d
	}
	Fn95(m, p, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	q = D
	goto p
}
func Fn16673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, F, b, G, H, I, J, K, L, c, N, v, O, w, P, Q int32
	var R, d, S, g, T, U, V, W, X, h, Y, x, Z, y, aa, z int32
	var ab, i, ac, j, ad, k, l, A, ae, af, ag, n, e, ah, o, ai int32
	var p, q, B, aj, ak, al, r, s, am, an, ao, C, ap, aq, f, ar int32
	var as int32
	var t, D, E int64
	u = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 255636453457926
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if l1 == u {
		c = u
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if J&-2 == 1436 {
		c = l1
		goto d
	}
	K = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59521
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	N = *(*int32)(unsafe.Add(a, _consts[123]))
	v = Fn15667(m, l3, N, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59523
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	w = Fn5741(m, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59524
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Q = Fn25522(m, 83239952)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Fn2007(m, Q, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59525
	if d == g {
		h = g
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+16))
	if V&-2 == 526 {
		h = d
		goto e
	}
	W = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59526
	Y = *(*int32)(unsafe.Add(a, _consts[124]))
	x = Fn15667(m, l3, Y, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59527
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	y = Fn5512(m, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59528
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59529
	z = Fn16599(m, c, l2, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59530
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	i = 0
	ac = *(*int32)(unsafe.Add(a, _consts[125]))
	j = Fn15667(m, l3, ac, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if j == 0 {
		n = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59531
	k = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59533
	l = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto b
	}
	A = Fn12281(m, l, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if A != 0 {
		n = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 59534
	af = Fn8461(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = af
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ar
	m.G0 = b + 48
	return f
a:
	return 0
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
f:
	e = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59535
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	ah = *(*int32)(unsafe.Add(a, _consts[126]))
	o = Fn15667(m, l3, ah, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if o == 0 {
		r = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59536
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59538
	q = *(*int32)(unsafe.Add(a, uint32(p)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if q == 0 {
		goto b
	}
	B = Fn12281(m, q, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if B != 0 {
		r = B
		goto g
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59539
	ak = Fn8461(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = ak
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59540
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	s = Fn16613(m, c, z, h, n, r)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if s != 0 {
		goto h
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59541
	an = Fn8460(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = an
	goto c
h:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59542
	ap = Fn8458(m, s)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = ap
	goto c
}
func Fn16921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, A, g, B, C, q, D, E, d, F, G, e, H, I int32
	var J, k, K, L, N, O, r, P, h, l, Q, R, n, S, T, U int32
	var V, W, X, o, Y, Z, aa, s, ab, ac, ad int32
	var t int64
	var u, c, i, j, v, w, ae, af, f, p, x float64
	_, _, _ = y, U, ab
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 808149636349956
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	g = Fn22911(m, 82646704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188163
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn3617(m, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188164
	q = Fn22911(m, 83260296)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188165
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn3706(m, g, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188166
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 82646704)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188167
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188169
	if g == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = Fn3477(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188170
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188171
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(I < J) == 0 {
		p = u
		goto e
	}
	c = u
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188176
	k = Fn3478(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188178
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if 4294967293 < uint32(O+-7487) {
		h = k
		goto h
	}
	r = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	h = r
h:
	i = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_lt(base.F64_abs(base.F64_sub(i, c)), float64(0.001)) != 0 {
		goto d
	}
	if base.F64_lt(i, c) != 0 {
		f = c
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_gt(i, j) == 0 {
		goto i
	}
	if base.F64_lt(c, j) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 188179
	l = Fn22911(m, 83260040)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188180
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn16915(m, l, c, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188182
	if d == 0 {
		goto b
	}
	s = l
j:
	ab = Fn3413(m, d, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return d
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
	x = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_lt(p, x) == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 188172
	o = Fn22911(m, 83260040)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188173
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Fn16915(m, o, p, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188175
	if d != 0 {
		s = o
		goto j
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188171
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if W < X {
		c = f
		goto g
	}
	p = f
	goto e
d:
	af = *(*float64)(unsafe.Add(a, uint32(h)+16))
	f = af
	goto c
i:
	if base.F64_le(i, j) == 0 {
		f = c
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ge(i, v) == 0 {
		f = c
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(h)+16))
	if base.F64_ge(w, v) == 0 {
		f = c
		goto c
	}
	if base.F64_le(w, j) == 0 {
		f = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188185
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188186
	n = Fn22911(m, 83260040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188187
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn16915(m, n, c, ae)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188189
	if d == 0 {
		goto b
	}
	U = Fn3413(m, d, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, J, b, K, k, l, L, N, t, u, c, n, O, P, v, w int32
	var d, g, o, Q, x, R, S, T, y, U, z, V, A, B, C, D int32
	var p, h, q, i, W, r, X, Y, j, Z, s, aa, E, F, G, ab int32
	var H, ac, ad, ae, af int32
	var e, f float64
	_ = R
	I = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 642660251467779
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == I {
		goto b
	}
	l = Fn16991(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149633
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto b
	}
	e = Fn15477(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto e
	}
	c = base.I32_trunc_sat_f64_s(e)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 149634
	n = Fn16987(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149636
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto b
	}
	f = Fn15477(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(f), float64(2.147483648e+09)) == 0 {
		goto g
	}
	d = base.I32_trunc_sat_f64_s(f)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149637
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149639
	o = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 149641
	x = *(*int32)(unsafe.Add(a, uint32(g)+76))
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[127]))
	T = *(*int32)(unsafe.Add(a, _consts[128]))
	y = base.B2i32(x == S) | base.B2i32(x == T)
	U = *(*int32)(unsafe.Add(a, _consts[129]))
	z = Fn16985(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c <= d {
		goto i
	}
	A = c + -1
	if y == 0 {
		goto j
	}
	p = A
	h = c + -2
	q = 62
	i = d
c:
	if h < i {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149642
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149643
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn7885(m, l1, i, h, z, base.B2i32(Q == U))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149645
	r = Fn7812(m, l1, p, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149647
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if r == 0 {
		goto b
	}
	Fn7814(m, r, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 149648
	j = Fn16984(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149649
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149650
	s = Fn7838(m, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149651
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if E < 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149653
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if d < c {
		goto n
	}
	F = c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149654
	if c < d {
		goto p
	}
	G = c
q:
	ab = base.I32_div_s(F+G, int32(2))
	H = Fn7812(m, l1, ab-int32(uint32(E)>>1), 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149655
	Fn7844(m, j, H)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
e:
	if base.F64_gt(e, float64(0)) != 0 {
		goto r
	}
	t = -2147483648
s:
	if base.F64_ne(e, e) != 0 {
		goto t
	}
	u = t
u:
	c = u
	goto f
r:
	t = 2147483647
	goto s
t:
	u = 0
	goto u
g:
	if base.F64_gt(f, float64(0)) != 0 {
		goto v
	}
	v = -2147483648
w:
	if base.F64_ne(f, f) != 0 {
		goto x
	}
	w = v
y:
	d = w
	goto h
v:
	v = 2147483647
	goto w
x:
	w = 0
	goto y
d:
	p = d
	h = B
	q = C
	i = D
	goto c
i:
	if y == 0 {
		goto z
	}
	p = c + 1
	h = d
	q = 60
	i = c + 2
	goto c
j:
	B = A
	C = 60
	D = d + 1
	goto d
z:
	B = d + -1
	C = 62
	D = c + 1
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 149644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	goto l
n:
	F = d
	goto o
p:
	G = d
	goto q
}
func Fn17105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, b, D, k, l, E, s, F, f, G, t, H, g, I, h int32
	var J, n, K, L, o, N, u, c, O, P, v, p, i, Q, j, R int32
	var S, T, U, d, V, w, W, e, X, q, x, Y, Z, aa, ab, ac int32
	var ad int32
	var y int64
	var ae, z, A, r, af, ag float64
	B = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 638129060970501
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == B {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148578
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	ae = Fn15477(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148579
	s = Fn12062(m, ae)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148581
	if l1 == 0 {
		goto b
	}
	f = Fn16962(m, l1, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148583
	if f == 0 {
		goto b
	}
	t = Fn13004(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148584
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	g = Fn17100(m, l0, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148586
	h = Fn16958(m, g, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148587
	n = Fn17106(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148589
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	z = Fn15477(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148591
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	N = 0
	u = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if o == N {
		goto b
	}
	c = Fn16969(m, o, l0, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148593
	P = 0
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == P {
		goto b
	}
	i = Fn16969(m, p, l0, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148594
	j = Fn22911(m, 83264160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148595
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn21080(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148596
	T = Fn17107(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		r = z
		goto c
	}
	A = base.F64_add(z, base.F64_mul(base.F64_convert_i32_u(c), float64(5)))
	if uint32(i) <= uint32(c) {
		r = A
		goto c
	}
	r = base.F64_add(A, base.F64_mul(base.F64_convert_i32_u(i-c), float64(5)))
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148597
	if h == 0 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148598
	ag = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d = Fn16970(m, af, ag)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148599
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4617315517961601024
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_mul(base.F64_convert_i32_s(c-i), float64(5))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148600
	w = Fn12063(m, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148602
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	e = Fn16962(m, f, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148604
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if q == 0 {
		goto b
	}
	x = Fn16424(m, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148605
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148606
	Fn13010(m, e, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148607
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn16971(m, g, e, d, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148608
	Fn13001(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	m.G0 = b + 48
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
}
func Fn17653(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, g, u, d, v, w, x, f, y, z, A, B, C int32
	var e, D, h, E, F, G, H, I, J, K, L, N, O, P, Q, l int32
	var R, S, T, U, V, W, c, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, i, ah, ai, aj, ak, al, am, j, an, ao, ap, aq, ar, as, k int32
	var at, au, n, o, av, aw, p, ax, ay, az, aA, aB, aC int32
	var q int64
	_ = R
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186401580646405
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	g = Fn17649(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43402
	d = Fn22911(m, 83282928)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43403
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn17654(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	f = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43404
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43405
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+112))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		n = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43407
	e = Fn22911(m, 82646704)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43409
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+116))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43411
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+116))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn3412(m, e, H+O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if e == 0 {
		goto b
	}
	R = Fn3482(m, e, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43414
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(V+T<<3)+224))
	c = m.T0[W].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43415
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43416
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+108))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43417
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+104))
	i = m.T0[ag].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43419
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		j = ad
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<3)+16))
	if 4294967293 < uint32(ak+-3669) {
		j = i
		goto c
	}
	al = Fn25607(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = al
c:
	Fn17655(m, e, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43416
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+108))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43420
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	k = Fn22911(m, 83283440)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43421
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn17656(m, k, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = k
d:
	o = 0
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	p = 2048
	ax = base.I32_div_s(d-aw, p)
	*(*uint8)(unsafe.Add(a, uint32(av+ax))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = base.I32_div_s(l0-az, p)
	*(*uint8)(unsafe.Add(a, uint32(ay+aA))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aB
	m.G0 = b + 48
	return
a:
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
}
func Fn17854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, b, z, c, A, B, C, d, D, h, e, E, F, G, f int32
	var H, I, J, K, L, k, N, l, O, P, Q, R, n, o, S, T int32
	var p, U, V, W, X, q, Y, Z, aa, ab, ac, r, g, ad, ae, s int32
	var t, af, ag, ah, u, ai, i, j, aj, ak, al int32
	var v int64
	var am, an, w, ao, ap, aq, ar float64
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799319183589381
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	if l0 == x {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186107
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+184))
	d = m.T0[C].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186110
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	e = Fn18430(m, h, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	am = Fn17855(m, l0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186112
	if e == 0 {
		goto b
	}
	an = *(*float64)(unsafe.Add(a, uint32(e)+8))
	w = base.F64_mul(base.F64_sub(am, an), float64(0.5))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186113
	f = Fn22911(m, 83039216)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186114
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	ao = Fn17856(m, l0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186115
	ap = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = ap
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186116
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	k = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186118
	if c == l {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+148))
	m.T0[Q].(func(*base.Module, int32, int32))(m, c, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186119
	o = Fn12063(m, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	s = o
	t = 186120
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+192))
	u = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l1, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186131
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == i {
		goto b
	}
	Fn18429(m, j, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	m.G0 = b + 48
	return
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
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aq = Fn17856(m, l0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = Fn12063(m, aq)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+192))
	q = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+148))
	m.T0[ab].(func(*base.Module, int32, int32))(m, c, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186126
	g = Fn22911(m, 83039216)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	ar = Fn17505(m, l0, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186128
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = ar
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = w
	s = g
	t = 186129
	goto d
}
func Fn17861(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, b, z, c, A, B, C, d, D, h, e, E, F, G, f int32
	var H, I, J, K, L, k, N, l, O, P, Q, R, n, o, S, T int32
	var p, U, V, W, X, q, Y, Z, aa, ab, ac, r, g, ad, ae, s int32
	var t, af, ag, ah, u, ai, i, j, aj, ak, al int32
	var v int64
	var am, an, w, ao, ap, aq, ar float64
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799499572215813
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	if l0 == x {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186149
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186150
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+184))
	d = m.T0[C].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186152
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	e = Fn18545(m, h, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186153
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	am = Fn17862(m, l0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186154
	if e == 0 {
		goto b
	}
	an = *(*float64)(unsafe.Add(a, uint32(e)+8))
	w = base.F64_mul(base.F64_sub(am, an), float64(0.5))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186155
	f = Fn22911(m, 83039216)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186156
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	ao = Fn17863(m, l0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186157
	ap = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = ap
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186158
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	k = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186160
	if c == l {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+148))
	m.T0[Q].(func(*base.Module, int32, int32))(m, c, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186161
	o = Fn12063(m, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	s = o
	t = 186162
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+192))
	u = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l1, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186173
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == i {
		goto b
	}
	Fn18544(m, j, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	m.G0 = b + 48
	return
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
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aq = Fn17863(m, l0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = Fn12063(m, aq)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+192))
	q = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186167
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+148))
	m.T0[ab].(func(*base.Module, int32, int32))(m, c, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186168
	g = Fn22911(m, 83039216)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186169
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	ar = Fn17505(m, l0, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186170
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = ar
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = w
	s = g
	t = 186171
	goto d
}
func Fn17907(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, b, z, c, A, B, C, d, D, h, e, E, F, G, f int32
	var H, I, J, K, L, k, N, l, O, P, Q, R, n, o, S, T int32
	var p, U, V, W, X, q, Y, Z, aa, ab, ac, r, g, ad, ae, s int32
	var t, af, ag, ah, u, ai, i, j, aj, ak, al int32
	var v int64
	var am, an, w, ao, ap, aq, ar float64
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799679960842245
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	if l0 == x {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186191
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+184))
	d = m.T0[C].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186194
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	e = Fn18564(m, h, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186195
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	am = Fn17908(m, l0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186196
	if e == 0 {
		goto b
	}
	an = *(*float64)(unsafe.Add(a, uint32(e)+8))
	w = base.F64_mul(base.F64_sub(am, an), float64(0.5))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186197
	f = Fn22911(m, 83039216)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186198
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	ao = Fn17909(m, l0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186199
	ap = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = ap
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186200
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	k = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186202
	if c == l {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+148))
	m.T0[Q].(func(*base.Module, int32, int32))(m, c, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186203
	o = Fn12063(m, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	s = o
	t = 186204
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+192))
	u = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l1, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186215
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == i {
		goto b
	}
	Fn18563(m, j, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	m.G0 = b + 48
	return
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
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186206
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aq = Fn17909(m, l0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = Fn12063(m, aq)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+192))
	q = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l1, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+148))
	m.T0[ab].(func(*base.Module, int32, int32))(m, c, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186210
	g = Fn22911(m, 83039216)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	ar = Fn17505(m, l0, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186212
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = ar
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = w
	s = g
	t = 186213
	goto d
}
func Fn18478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, b, w, d, x, y, z, A, B, c, C, D, E, F, G int32
	var H, I, J, K, L, h, n, N, O, P, Q, e, R, o, S, T int32
	var U, f, V, i, p, W, X, Y, Z, g, aa, q, ab, ac, ad, ae int32
	var af, ag int32
	var ah, r, ai, aj, ak, al, am, j, s, an, ao, ap, aq, ar, k, l float64
	var as, t, at, au float64
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 782822214205443
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == u {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+188))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182266
	c = Fn12007(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182267
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182268
	r = float64(0)
	Fn12013(m, c, r, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182269
	ai = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Fn12015(m, c, ai, float64(0))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182270
	aj = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	al = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	Fn12015(m, c, aj, base.F64_sub(ak, base.F64_mul(al, float64(0.5))))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182271
	am = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	j = base.F64_mul(am, float64(0.5))
	s = float64(0)
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn12152(m, c, j, j, s, s, float64(1), base.F64_sub(an, j), ao)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182272
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	aq = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn12015(m, c, base.F64_mul(ap, float64(0.5)), aq)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182273
	ar = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	k = base.F64_mul(ar, float64(0.5))
	l = float64(0)
	as = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn12152(m, c, k, k, l, l, float64(1), l, base.F64_sub(as, k))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182274
	t = float64(0)
	Fn12015(m, c, t, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182276
	n = Fn12181(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182277
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182278
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+192))
	e = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l1, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182280
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if e == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+192))
	f = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182282
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	p = Fn12321(m, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if f == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+192))
	g = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, f, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182286
	if g == q {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+120))
	m.T0[ad].(func(*base.Module, int32, int32))(m, g, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182275
	at = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	au = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	K = Fn13684(m, at, au)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
	goto e
}
func Fn18705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, b, A, c, B, d, C, e, D, f, E, g, F, h, G int32
	var i, H, o, I, p, J, q, K, r, L, s, N, t, O, j, P int32
	var u, k, Q, v, l, R, S, T int32
	var n int64
	var U, w, x, V, W, X, Y, Z, aa float64
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 815266397159431
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	U = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = Fn12193(m, U)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189820
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83102656)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189821
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	w = float64(-4)
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189822
	e = Fn22911(m, 83102656)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189823
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = float64(4)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = float64(-4)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189824
	f = Fn22911(m, 83102656)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189825
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = float64(-4)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = float64(-7)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189826
	g = Fn22911(m, 83102656)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189827
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = float64(4)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = float64(-7)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189828
	h = Fn22911(m, 83102656)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189829
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	x = float64(0)
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = x
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189830
	i = Fn22911(m, 83102656)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189831
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = float64(0)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = float64(-8)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189832
	o = Fn13563(m, h, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189833
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	p = Fn13563(m, i, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189834
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn13563(m, d, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189835
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	r = Fn13563(m, e, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189836
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	s = Fn13563(m, f, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189837
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	t = Fn13563(m, g, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189838
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189839
	W = *(*float64)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn18706(m, l1, V, W, q, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189840
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == u {
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189841
	Y = *(*float64)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn18706(m, l1, X, Y, s, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189842
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == v {
		goto b
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189843
	aa = *(*float64)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn18706(m, l1, Z, aa, p, o)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 48
		return
	}
a:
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
}
func Fn18753(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var y, z, b, A, c, B, C, g, D, E, F, G, H, I, f, J int32
	var h, K, L, N, O, i, P, j, Q, k, R, l, S, n, T, o int32
	var U, p, t, V, q, W, X, Y, r, Z, aa, ab, s, ac, ad, ae int32
	var af, ag, ah, ai, aj int32
	var ak, al, u, d, v, e, w, x, am, an float64
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188661
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	c = Fn22911(m, 83325808)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188662
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	g = Fn22911(m, 83119808)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188663
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn13868(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188664
	f = Fn22911(m, 83102656)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188665
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188666
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	ak = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = al
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ak
	h = 0
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188668
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	u = base.F64_add(l2, float64(-1.5707963267948966))
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	d = base.F64_div(base.F64_mul(u, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(d)), float64(0.05)) == h {
		goto d
	}
	e = float64(0)
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188670
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	w = float64(0)
	Fn13873(m, i, w, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188672
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	Fn13873(m, j, float64(-6), float64(-4))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188674
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	Fn13873(m, k, float64(-12), float64(0))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188676
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	Fn13873(m, l, float64(-6), float64(4))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188678
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	x = float64(0)
	Fn13873(m, n, x, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188680
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	Fn13876(m, o, base.F64_add(e, float64(1.5707963267948966)))
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188682
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	t = Fn13872(m, p, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188683
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	q = Fn12025(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188685
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == 0 {
		goto b
	}
	X = Fn12189(m, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = 0
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = base.I32_div_s(c-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188687
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if s == r {
		goto b
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	an = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	ac = Fn13875(m, s, am, an)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = 0
		af = *(*int32)(unsafe.Add(a, _consts[10]))
		ag = *(*int32)(unsafe.Add(a, _consts[11]))
		ah = base.I32_div_s(c-ag, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(ae)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
		ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ai
		m.G0 = b + 32
		return c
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
d:
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), d)), float64(0.05)) != 0 {
		e = float64(1.5707963267948966)
		goto c
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), d)), float64(0.05)) != 0 {
		e = float64(3.141592653589793)
		goto c
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), d)), float64(0.05)) != 0 {
		e = float64(4.71238898038469)
		goto c
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), d)), float64(0.05)) != 0 {
		goto e
	}
	v = u
f:
	e = v
	goto c
e:
	v = float64(0)
	goto f
}
func Fn19069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, b, H, I, J, h, K, L, N, i, O, j, P, Q, R int32
	var c, S, e, T, f, s, t, n, U, V, W, k, X, Y, Z, o int32
	var aa, l, ab, ac, ad, u, ae, p, af, v, ag, q, ah, w, ai, aj int32
	var ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, x, az, y float64
	var z, g, d, A, B, C, D, r, E float64
	_ = F
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if I != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if J == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168656
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+152))
	i = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168658
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+152))
	c = m.T0[R].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168659
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn19068(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if i == 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168661
	if e == 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(i)+16))
	ap = *(*float64)(unsafe.Add(a, uint32(e)+24))
	aq = *(*float64)(unsafe.Add(a, uint32(e)+32))
	ar = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f == 0 {
		goto g
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168662
	if c == s {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(c)+16))
	at = *(*float64)(unsafe.Add(a, uint32(f)+8))
	au = *(*float64)(unsafe.Add(a, uint32(f)+24))
	av = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aw = *(*float64)(unsafe.Add(a, uint32(f)+32))
	ax = *(*float64)(unsafe.Add(a, uint32(f)+16))
	z = base.F64_add(base.F64_add(as, at), au)
	g = base.F64_add(base.F64_add(av, aw), ax)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 168664
	n = Fn22911(m, 83101624)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	d = base.F64_add(base.F64_add(am, aq), ar)
	if base.F64_ne(d, d) != 0 {
		B = d
		goto d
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
	C = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168665
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if V != 0 {
		goto j
	}
	D = float64(0)
k:
	Fn13485(m, n, C, base.F64_add(base.F64_add(base.F64_add(base.F64_add(ao, an), ap), z), D))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168666
	w = n
l:
	E = float64(50)
	ai = Fn13587(m, w, E, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ak
	m.G0 = b + 32
	return ai
a:
	Fn22909(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168668
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+152))
	o = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, k, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168670
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+152))
	u = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168672
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if o == 0 {
		goto a
	}
	p = Fn13584(m, o, u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168674
	if p == v {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ag&255 != 0 {
		goto m
	}
	r = float64(20)
n:
	q = Fn13583(m, p, r, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168676
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == 0 {
		goto a
	}
	w = q
	goto l
b:
	return 0
g:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 168663
	if c == t {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(c)+16))
	x = float64(5)
	az = *(*float64)(unsafe.Add(a, uint32(c)+8))
	y = float64(10)
	z = base.F64_add(base.F64_add(ay, x), x)
	g = base.F64_add(base.F64_add(az, y), y)
	goto h
d:
	C = B
	goto i
c:
	if base.F64_ge(d, g) != 0 {
		goto o
	}
	A = g
p:
	B = A
	goto d
o:
	A = d
	goto p
j:
	D = float64(10)
	goto k
m:
	r = float64(30)
	goto n
}
func Fn19101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, D, b, E, F, G, H, q, I, c, J, d, K, i, j, L int32
	var N, O, P, k, l, r, s, Q, t, e, R, S, u, f, T, n int32
	var v, U, V, W, o, X, Y, w, x, Z, aa, ab, ac, g, ad, y int32
	var z, ae, A, af, ag, ah, h, ai, B, aj, ak, al, am, an, ao int32
	var C int64
	var ap, aq, ar float64
	p = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 741517513719813
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172649
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+184))
	q = m.T0[H].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172650
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	c = Fn13616(m, l0, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172651
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172652
	aq = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	d = Fn13684(m, ap, aq)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172654
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	j = Fn17649(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172655
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	N = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if N&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172656
	P = 0
	k = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == P {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172658
	r = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if k == 0 {
		goto b
	}
	s = Fn18001(m, k, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172660
	if j == t {
		goto b
	}
	e = Fn17680(m, j, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172661
	S = 0
	u = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	if e == S {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172662
	f = Fn17681(m, e, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172663
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172665
	v = *(*int32)(unsafe.Add(a, uint32(n)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	if f == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+100))
	o = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172666
	ar = Fn17892(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172667
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	if d == w {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172668
	x = Fn12395(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+192))
	g = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l1, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172671
	if o == y {
		goto b
	}
	z = Fn12321(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172673
	if g == A {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+192))
	h = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 172675
	if h == B {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<3)+120))
	m.T0[al].(func(*base.Module, int32, int32))(m, h, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	m.G0 = b + 48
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
func Fn19495(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, b, y, z, A, B, l, C, n, D, E, F, o, G, c int32
	var H, d, I, p, J, K, L, N, e, O, P, Q, R, q, S, r int32
	var T, U, V, W, X, g, Y, Z, aa, s, ab, ac, ad, h, ae, af int32
	var ag, ah, i, ai, t, f, aj, ak, j, al, am, an, u, ao, ap, k int32
	var aq, ar, as, at, au, av int32
	var v int64
	_, _ = ac, am
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 54434415509508
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if l1 == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12675
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+100))
	l = m.T0[B].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[135]))
	if l != n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12677
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967293 < uint32(F+-1785) {
		c = l1
		goto d
	}
	o = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	c = o
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if H != l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12678
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I != 1 {
		goto c
	}
	p = 0
	J = *(*int32)(unsafe.Add(a, _consts[136]))
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12679
	e = Fn3618(m, d, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12681
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if uint32(R+-1403) < 2 {
		r = e
		goto f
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
	r = q
f:
	T = *(*int32)(unsafe.Add(a, uint32(r)+8))
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = base.I32_div_s(c-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12685
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+128))
	s = m.T0[aa].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12687
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if g == 0 {
		goto b
	}
	ac = Fn3462(m, g, s, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12688
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+ae<<3)+128))
	i = m.T0[ah].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12689
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12690
	f = Fn22911(m, 82569200)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12691
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12692
	j = Fn1572(m, f, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12694
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	am = Fn1586(m, j, 40)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12695
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = Fn1573(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12697
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if h != 0 {
		goto g
	}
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
	Fn19496(m, h, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12698
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn19497(m, l0, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = av
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 12682
	k = Fn22911(m, 82591976)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12683
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn1610(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12684
	Fn22925(m, k)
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
func Fn20235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, s, b, t, u, v, w, x, f, y, z, A, B, l, C, d int32
	var c, D, E, F, G, H, I, J, K, L, N, O, P, n, Q, o int32
	var R, S, T, U, g, V, W, X, Y, p, Z, q, aa, ab, ac, ad int32
	var h, ae, i, af, ag, ah, ai, aj, j, ak, al, am, k, an, ao, ap int32
	var aq, e, ar int32
	_, _, _, _ = T, ac, ai, al
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14680
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if l4 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14681
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	f = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l4, u)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14683
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if 4294967293 < uint32(B+-1777) {
		d = f
		goto e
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
	d = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14684
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14685
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != 0 {
		goto d
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14690
	ap = Fn19986(m, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = ap
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ar
	m.G0 = b + 48
	return e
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
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14699
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15358
	k = Fn22911(m, 83387520)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	e = k
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14695
	i = Fn19924(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14697
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	ag = Fn1709(m, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14698
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15358
	j = Fn22911(m, 83387520)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ag
	e = j
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14685
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if I&-2 == 1552 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if base.B2i32(L&-2 == 1548) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14688
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if P&-2 == 1548 {
		o = c
		goto j
	}
	n = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
j:
	R = Fn11942(m, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14689
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15358
	g = Fn22911(m, 83387520)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	e = g
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if Y&-2 == 1552 {
		q = c
		goto k
	}
	p = Fn25607(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	q = p
k:
	aa = Fn11880(m, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14694
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15358
	h = Fn22911(m, 83387520)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aa
	e = h
	goto c
}
func Fn20683(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, b, L, q, r, s, N, g, O, P, t, h, d, Q, i int32
	var u, R, S, T, v, U, V, w, j, e, W, k, x, X, Y, Z int32
	var y, aa, l, z, ab, f, ac, A, B, ad, C, n, ae, D, E, af int32
	var o, ag, ah, ai, p, aj, F, G, ak, al, c, am, H, an, ao, ap int32
	var aq, ar int32
	var I int64
	var as float64
	J = 0
	K = m.G0
	b = K - 48
	m.G0 = b
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 465411246129159
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = Fn13355(m, r, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108364
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	as = Fn17892(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108366
	P = 0
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == P {
		goto b
	}
	d = Fn17681(m, h, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108367
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108369
	u = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if d == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+100))
	v = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108371
	V = 0
	w = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == V {
		goto b
	}
	e = Fn17681(m, j, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108372
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108374
	x = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	if e == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+100))
	y = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108376
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto b
	}
	z = Fn18269(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108377
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	ac = 0
	A = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if f == ac {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108378
	B = Fn17700(m, f, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108379
	C = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	n = Fn17737(m, f, s, B, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108381
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	if n == 0 {
		goto b
	}
	E = Fn12890(m, n, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108382
	o = Fn22911(m, 83058936)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108383
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if ah&1 != 0 {
		goto c
	}
	Fn12095(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108385
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	aj = 0
	F = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	if p == aj {
		goto b
	}
	G = Fn17724(m, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108386
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	Fn12462(m, o, E, F, G)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 108387
	c = Fn22911(m, 83341016)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108388
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
		H = 0
		*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4616189618054758400
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 5
		an = *(*int32)(unsafe.Add(a, _consts[10]))
		ao = *(*int32)(unsafe.Add(a, _consts[11]))
		ap = base.I32_div_s(c-ao, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(an+ap))) = uint8(H)
		*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(H)
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
		*(*float64)(unsafe.Add(a, uint32(c)+32)) = as
		*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
		aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aq
		m.G0 = b + 48
		return c
	}
a:
	return 0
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
func Fn20805(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, b, y, g, z, A, c, B, C, D, E, F, d, G, H int32
	var I, J, K, L, N, O, P, h, Q, R, S, T, p, U, q, r int32
	var V, W, X, Y, Z, aa, ab, s, t, i, ac, ad, ae, e, u, af int32
	var k, ag, ah, ai, l, aj, ak, al, am, j, an, ao, ap, f, v, aq int32
	var n, ar, as, at, o, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	_, _, _ = w, V, az
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 191834714275843
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	z = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if z&1 != 0 {
		goto d
	}
	Fn12513(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44666
	c = Fn22911(m, 82646704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44667
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44669
	if g == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+224))
	d = m.T0[F].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44670
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44671
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+108))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44672
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+104))
	h = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44674
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if uint32(T+-1403) < 2 {
		q = h
		goto g
	}
	p = Fn25607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	q = p
g:
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44676
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if c == 0 {
		goto b
	}
	V = Fn3413(m, c, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44671
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+108))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44677
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if c == s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44678
	i = Fn3618(m, c, t+-1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44681
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+16))
	if base.B2i32(uint32(e+-1) < 7076)&base.B2i32(uint32(e+-841) < 4294966458)&(base.B2i32(uint32(e+-964) < 4294967179)&base.B2i32(uint32(e+-3637) < 4294964629))&base.B2i32(uint32(e+-3983) < 4294966952)&(base.B2i32(uint32(e+-6483) < 4294964798)&base.B2i32(uint32(e+-7075) < 4294966706)) != 0 {
		k = i
		goto h
	}
	u = Fn25607(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	k = u
h:
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<3)+68))
	l = m.T0[ai].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44683
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto b
	}
	ak = Fn1708(m, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44684
	j = Fn3618(m, c, am+-2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44687
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(ao+ap<<3)+16))
	if base.B2i32(uint32(f+-1) < 7076)&base.B2i32(uint32(f+-841) < 4294966458)&(base.B2i32(uint32(f+-964) < 4294967179)&base.B2i32(uint32(f+-3637) < 4294964629))&base.B2i32(uint32(f+-3983) < 4294966952)&(base.B2i32(uint32(f+-6483) < 4294964798)&base.B2i32(uint32(f+-7075) < 4294966706)) != 0 {
		n = j
		goto i
	}
	v = Fn25607(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	n = v
i:
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(ar+as<<3)+68))
	o = m.T0[at].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44689
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[142]))
	aw = Fn1714(m, o, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44690
	az = Fn3624(m, c, ay+-1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44691
	aB = Fn12484(m, c)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aD
		m.G0 = b + 32
		return aB
	}
a:
	return 0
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
}
func Fn20985(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, b, F, n, G, d, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, c, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, l, i, ab, ac, j, ad, ae, af int32
	var k, ag, B, ah, ai, aj, ak, al, am, an, ao int32
	var C int64
	var e, f, g, h float64
	_, _, _, _, _, _, _, _, _, _, _ = D, J, L, O, Q, S, U, W, ae, ah, aj
	D = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 545795854041092
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	n = Fn1568(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127079
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if d == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(e, float64(1.7976931348623157e+308)) != 0 {
		goto c
	}
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto d
	}
	r = base.I32_trunc_sat_f64_s(e)
e:
	f = *(*float64)(unsafe.Add(a, uint32(d)+24))
	if base.F64_lt(base.F64_abs(f), float64(2.147483648e+09)) == 0 {
		goto f
	}
	u = base.I32_trunc_sat_f64_s(f)
g:
	g = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_lt(base.F64_abs(g), float64(2.147483648e+09)) == 0 {
		goto h
	}
	x = base.I32_trunc_sat_f64_s(g)
i:
	h = *(*float64)(unsafe.Add(a, uint32(d)+32))
	if base.F64_lt(base.F64_abs(h), float64(2.147483648e+09)) == 0 {
		goto j
	}
	A = base.I32_trunc_sat_f64_s(h)
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127080
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127081
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127082
	J = Fn1626(m, c, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127083
	L = Fn1586(m, c, 44)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127084
	O = Fn1626(m, c, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127085
	Q = Fn1586(m, c, 44)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127086
	S = Fn1626(m, c, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127087
	U = Fn1586(m, c, 44)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127088
	W = Fn1626(m, c, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127089
	Y = Fn1573(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = Y
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	i = Fn22911(m, 82569200)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127091
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1584(m, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127092
	j = Fn1572(m, i, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127093
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127094
	ae = Fn1586(m, j, 32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127095
	k = Fn1572(m, j, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127096
	if k == B {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127097
	ah = Fn1586(m, k, 32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127098
	aj = Fn1572(m, k, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127099
	al = Fn1573(m, i)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		an = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = an
		m.G0 = b + 32
		return al
	}
a:
	return 0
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
c:
	aa = *(*int32)(unsafe.Add(a, _consts[143]))
	l = aa
	goto l
d:
	if base.F64_gt(e, float64(0)) != 0 {
		goto m
	}
	p = -2147483648
n:
	if base.F64_ne(e, e) != 0 {
		goto o
	}
	q = p
p:
	r = q
	goto e
m:
	p = 2147483647
	goto n
o:
	q = 0
	goto p
f:
	if base.F64_gt(f, float64(0)) != 0 {
		goto q
	}
	s = -2147483648
r:
	if base.F64_ne(f, f) != 0 {
		goto s
	}
	t = s
t:
	u = t
	goto g
q:
	s = 2147483647
	goto r
s:
	t = 0
	goto t
h:
	if base.F64_gt(g, float64(0)) != 0 {
		goto u
	}
	v = -2147483648
v:
	if base.F64_ne(g, g) != 0 {
		goto w
	}
	w = v
x:
	x = w
	goto i
u:
	v = 2147483647
	goto v
w:
	w = 0
	goto x
j:
	if base.F64_gt(h, float64(0)) != 0 {
		goto y
	}
	y = -2147483648
z:
	if base.F64_ne(h, h) != 0 {
		goto A
	}
	z = y
B:
	A = z
	goto k
y:
	y = 2147483647
	goto z
A:
	z = 0
	goto B
}
func Fn21039(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, K, b, L, h, N, p, c, e, d, q, O, r, P, Q, s int32
	var R, z, S, j, l, A, T, U, t, n, V, B, W, u, C, v int32
	var X, D, Y, k, o, E, Z, aa, ab, F, G, ac, H, ad, I, f int32
	var g, i, J, w, ae, af, x, ag, ah, ai int32
	y = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 184267
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if l0 == y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184268
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	h = Fn1709(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h < 1 {
		x = l0
		goto e
	}
	p = 0
	c = p
	e = p
	d = p
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184269
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = Fn1702(m, l0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q == 126 {
		goto k
	}
	if q != 92 {
		goto d
	}
	r = e + 1
	if h <= r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184270
	P = Fn1702(m, l0, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 126 {
		goto d
	}
	if c == 0 {
		goto l
	}
	j = c
	l = d
	A = d + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184273
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if l < 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if T <= l {
		goto b
	}
	U = 57470
	*(*uint16)(unsafe.Add(a, uint32((j+13)&-2+l<<1))) = uint16(U)
	f = j
	g = A
	i = 2
c:
	J = e + i
	if J < h {
		c = f
		e = J
		d = g
		goto j
	}
	if f == 0 {
		x = l0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 184281
	w = Fn22911(m, 82575928)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184282
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	Fn1587(m, w, f, 0, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = w
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 32
	return x
i:
	Fn22909(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22930(m)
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
	if c != 0 {
		goto n
	}
	f = c
	g = d
	i = 2
	goto c
g:
	if c == 0 {
		goto o
	}
	k = c
	o = d
	E = d + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184277
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if o < 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if Z <= o {
		goto b
	}
	aa = n + -8192
	*(*uint16)(unsafe.Add(a, uint32((k+13)&-2+o<<1))) = uint16(aa)
	f = k
	g = E
	i = 2
	goto c
h:
	C = n + -91
	if 4 < uint32(C) {
		goto f
	}
	if int32(1)<<(uint(C)%32)&21 == 0 {
		goto f
	}
	goto g
q:
	if int32(1)<<(uint(B)%32)&67123459 != 0 {
		goto g
	}
	goto h
d:
	if c != 0 {
		goto r
	}
	f = c
	g = d
	i = 1
	goto c
k:
	t = e + 1
	if h <= t {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184274
	n = Fn1702(m, l0, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	B = n + -34
	if uint32(B) <= 26 {
		goto q
	}
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184271
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = Fn22907(m, 82491784, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184272
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	z = 0
	Fn2166(m, l0, z, e, s, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = s
	l = e
	A = r
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184280
	if d < 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W <= d {
		goto b
	}
	u = 1
	*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+d<<(uint(u)%32)))) = uint16(q)
	f = c
	g = d + u
	i = u
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	v = Fn22907(m, 82491784, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	D = 0
	Fn2166(m, l0, D, e, v, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = v
	o = e
	E = t
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184278
	if d < 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab <= d {
		goto b
	}
	F = (c + 13) & -2
	G = 1
	ac = 126
	*(*uint16)(unsafe.Add(a, uint32(F+d<<(uint(G)%32)))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184279
	H = d + G
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= H {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(F+H<<1))) = uint16(n)
	I = 2
	f = c
	g = d + I
	i = I
	goto c
}
func Fn21164(m *base.Module) int32 {
	a := m.M
	var A, B, b, u, v, f, C, g, D, w, E, F, h, G, H, i int32
	var I, J, j, K, L, k, N, O, l, P, Q, n, R, S, o, c int32
	var T, U, V, W, X, p, Y, Z, q, aa, ab, r, d, ac, ad, ae int32
	var s, af, e, ag, ah, ai, t, aj, ak, al, am, x, y int32
	var z int64
	_ = A
	A = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[144]))
	if v != 0 {
		x = u
		y = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5919
	f = Fn5123(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn5127(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5921
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	w = Fn5133(m, f, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	F = *(*int32)(unsafe.Add(a, _consts[145]))
	h = Fn5102(m, F, 2, w, 0, -1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5923
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	H = *(*int32)(unsafe.Add(a, _consts[146]))
	i = Fn5119(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5924
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	Fn5103(m, f, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 5925
	j = Fn5115(m, 105)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5926
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn5103(m, i, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5927
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	N = *(*int32)(unsafe.Add(a, _consts[147]))
	O = *(*int32)(unsafe.Add(a, _consts[148]))
	l = Fn5117(m, N, O, 1, 3, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5928
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	Fn5103(m, j, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 5929
	n = Fn5115(m, 110)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5930
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn5103(m, l, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5931
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	c = Fn5107(m, o, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5932
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn5109(m, c, 67, 68)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5933
	Fn5109(m, c, 83, 84)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5934
	Fn5109(m, c, 99, 100)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5935
	Fn5109(m, c, 115, 116)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5936
	p = Fn5120(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5937
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	Fn5103(m, n, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 5938
	q = Fn5115(m, 101)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5939
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	Fn5103(m, p, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5940
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	d = Fn5107(m, r, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5941
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn5109(m, d, 9, 14)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5942
	Fn5109(m, d, 32, 33)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5943
	s = Fn5120(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5944
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	e = Fn5134(m, s, -536870870)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5945
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	Fn5103(m, q, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 5946
	Fn5103(m, s, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5947
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	t = Fn5124(m, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5948
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Fn5103(m, e, t)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5949
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn5103(m, t, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = h
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = am
	y = h
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	m.G0 = b + 48
	return y
a:
	return 0
}
func Fn21289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, C, b, D, j, E, F, r, f, G, s, H, I, J, t, K int32
	var L, N, O, d, P, Q, R, k, g, S, T, U, V, u, W, v int32
	var w, X, l, n, Y, Z, o, e, aa, ab, ac, h, ad, ae, af, ag int32
	var x, ah, i, c, ai, p, aj, ak, al, am, y, z, an, A, ao, ap int32
	var aq, ar, as, at, au, av int32
	var B int64
	q = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 534779262926853
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	if l0 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124514
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = Fn21244(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124516
	F = 0
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if j == F {
		goto b
	}
	f = Fn17681(m, j, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124518
	if f == s {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+144))
	t = m.T0[J].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124519
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	L = *(*int32)(unsafe.Add(a, _consts[150]))
	N = Fn1736(m, L, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124521
	d = Fn3477(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124522
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124523
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(Q < R) == 0 {
		o = 0
		goto d
	}
	k = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124524
	g = Fn3478(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124526
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+16))
	if 4294967293 < uint32(V+-6247) {
		v = g
		goto f
	}
	u = Fn25607(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	v = u
f:
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w != 0 {
		goto g
	}
	l = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124527
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if l < k {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124523
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Y < Z {
		k = n
		goto e
	}
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124528
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = Fn3477(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124529
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124530
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(ab < ac) == 0 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124531
	h = Fn3478(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124533
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<3)+16))
	if 4294967293 < uint32(ag+-6247) {
		i = h
		goto l
	}
	x = Fn25607(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	i = x
l:
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ai < o {
		goto n
	}
	A = c
o:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = base.I32_div_s(i-aq, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ap+ar))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124530
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if as < at {
		goto k
	}
c:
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
a:
	return
g:
	X = *(*int32)(unsafe.Add(a, uint32(w)+24))
	l = X
	goto h
i:
	n = k
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	p = Fn22911(m, 82841392)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+13)))
	am = int32(*(*int8)(unsafe.Add(a, uint32(c)+12)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124535
	Fn7829(m, p, y, am, al, z, ak, o)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	A = p
	goto o
}
func Fn21379(m *base.Module) {
	a := m.M
	var p, q, b, r, e, s, t, o, u, v, w, f, x, y, z, A int32
	var B, C, g, D, E, F, G, H, I, h, J, K, L, N, O, P int32
	var i, Q, R, S, T, U, V, j, W, X, Y, Z, aa, ab, k, ac int32
	var ad, ae, af, ag, ah, l, ai, aj, ak, al, am, an, d, ao, ap, aq int32
	var ar, as, at, au, av, n, aw, ax, ay, az, aA, aB, c, aC, aD, aE int32
	var aF, aG, aH, aI, aJ int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42476
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	e = Fn22911(m, 83450336)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42477
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	o = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = base.I32_div_s(e-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[152])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42478
	f = Fn22911(m, 83450336)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42479
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	y = *(*int32)(unsafe.Add(a, _consts[153]))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = base.I32_div_s(f-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[154])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42480
	g = Fn22911(m, 83450336)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42481
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	E = *(*int32)(unsafe.Add(a, _consts[155]))
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = base.I32_div_s(g-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, _consts[156])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42482
	h = Fn22911(m, 83450336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	K = *(*int32)(unsafe.Add(a, _consts[157]))
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = base.I32_div_s(h-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, _consts[158])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42484
	i = Fn22911(m, 83450336)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	R = *(*int32)(unsafe.Add(a, _consts[159]))
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = base.I32_div_s(i-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int32)(unsafe.Add(a, _consts[160])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42486
	j = Fn22911(m, 83450336)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42487
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	X = *(*int32)(unsafe.Add(a, _consts[161]))
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = base.I32_div_s(j-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, _consts[162])) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42488
	k = Fn22911(m, 83450336)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	ad = *(*int32)(unsafe.Add(a, _consts[163]))
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = base.I32_div_s(k-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, _consts[164])) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42490
	l = Fn22911(m, 83450336)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42491
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	aj = *(*int32)(unsafe.Add(a, _consts[165]))
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	an = base.I32_div_s(l-am, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(al+an))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aj
	*(*int32)(unsafe.Add(a, _consts[166])) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42492
	d = Fn22911(m, 83450336)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42493
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ap = *(*int32)(unsafe.Add(a, _consts[167]))
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	at = base.I32_div_s(d-as, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ar+at))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, _consts[168])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42494
	au = Fn25510(m, 83450336)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = Fn22907(m, au, 9)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[152]))
		az = *(*int32)(unsafe.Add(a, _consts[10]))
		aA = *(*int32)(unsafe.Add(a, _consts[11]))
		aB = base.I32_div_s(n-aA, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(az+aB))) = uint8(ax)
		c = (n + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(c))) = ay
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
		*(*int32)(unsafe.Add(a, _consts[169])) = n
		aC = *(*int32)(unsafe.Add(a, _consts[154]))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC
		aD = *(*int32)(unsafe.Add(a, _consts[156]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
		aE = *(*int32)(unsafe.Add(a, _consts[158]))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
		aF = *(*int32)(unsafe.Add(a, _consts[160]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
		aG = *(*int32)(unsafe.Add(a, _consts[162]))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG
		aH = *(*int32)(unsafe.Add(a, _consts[164]))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = aH
		aI = *(*int32)(unsafe.Add(a, _consts[166]))
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = aI
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aJ
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, O, b, r, d, j, s, l, P, t, u, g, Q, R, v, S int32
	var w, T, U, V, x, n, c, W, y, z, A, X, Y, Z, aa, k int32
	var ab, B, C, e, ac, o, D, ad, E, ae, F, af, ag, G, ah, ai int32
	var aj, ak, al, am, h, p, f, an, ao, H, ap, q, aq, ar, I, as int32
	var at, au, av, aw, J, K, ax, ay int32
	var L int64
	var az, i float32
	N = 0
	O = m.G0
	b = O - 48
	m.G0 = b
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 387599323627525
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == N {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90246
	s = l1 & 2147483647
	l = base.I32_rem_s(s, j)
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P <= l {
		goto b
	}
	t = (d + 15) & -4
	u = *(*int32)(unsafe.Add(a, uint32(t+l<<2)))
	if u == 0 {
		goto d
	}
	g = u
f:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Q != l1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if R == l1 {
		goto h
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if v == 0 {
		goto d
	}
	g = v
	goto f
c:
	Fn22909(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22930(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
	return K
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T <= w {
		goto i
	}
	h = d
	p = l
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90252
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	f = Fn22911(m, 83458144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90253
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ao <= p {
		goto b
	}
	H = (h+15)&-4 + p<<2
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	q = 0
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	I = 2048
	as = base.I32_div_s(f-ar, I)
	*(*uint8)(unsafe.Add(a, uint32(aq+as))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ap
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	au = *(*int32)(unsafe.Add(a, _consts[11]))
	av = base.I32_div_s(h-au, I)
	*(*uint8)(unsafe.Add(a, uint32(at+av))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = aw
	K = q
	goto e
h:
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l2
	J = r
	K = S
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90247
	U = Fn25510(m, 83458144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 1
	n = j<<(uint(x)%32) | x
	c = Fn22907(m, U, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	az = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	i = base.F32_mul(az, base.F32_convert_i32_s(n))
	if base.F32_lt(base.F32_abs(i), float32(2.1474836e+09)) == 0 {
		goto k
	}
	A = base.I32_trunc_sat_f32_s(i)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = base.I32_div_s(l0-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if j < 1 {
		goto m
	}
	k = j
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90249
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab < k {
		goto b
	}
	B = k + -1
	C = *(*int32)(unsafe.Add(a, uint32(t+B<<2)))
	if C == 0 {
		goto o
	}
	e = C
p:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90250
	D = base.I32_rem_s(ac&2147483647, n)
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90251
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= D {
		goto b
	}
	E = (c+15)&-4 + D<<2
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	F = 0
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	G = 2048
	ah = base.I32_div_s(e-ag, G)
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = base.I32_div_s(c-aj, G)
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	if o != 0 {
		e = o
		goto p
	}
o:
	if 2 <= k {
		k = B
		goto n
	}
m:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = base.I32_rem_s(s, al)
	h = c
	p = am
	goto j
a:
	return 0
k:
	if base.F32_gt(i, float32(0)) != 0 {
		goto q
	}
	y = -2147483648
r:
	if base.F32_ne(i, i) != 0 {
		goto s
	}
	z = y
t:
	A = z
	goto l
q:
	y = 2147483647
	goto r
s:
	z = 0
	goto t
}
func Fn21943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, y, b, z, f, A, B, C, d, D, c, E, F, G, i, H int32
	var I, g, J, K, s, j, h, L, N, e, O, k, P, Q, R, t int32
	var S, l, n, T, U, V, o, W, X, Y, Z, u, aa, ab int32
	var v int64
	var w, p, ac, ad, q, ae, x, af float32
	r = 0
	y = m.G0
	b = y - 64
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 894585853181958
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == r {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+100))
	d = m.T0[C].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208288
	c = Fn22911(m, 83491128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208289
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn22249(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208290
	Fn22244(m, c, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208291
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208293
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[170]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = Fn21858(m, i, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208294
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208295
	K = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 910795059757057
	if j == K {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208296
	w = *(*float32)(unsafe.Add(a, uint32(j)+20))
	h = Fn22911(m, 83472496)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208297
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	Fn21862(m, h, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if base.F32_gt(base.F32_abs(w), float32(1e-07)) != 0 {
		goto c
	}
	l = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208304
	n = Fn22911(m, 83472760)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208305
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208306
	ac = *(*float32)(unsafe.Add(a, uint32(d)+20))
	Fn21865(m, n, l, ac, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208307
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ad = Fn22243(m, 5, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208308
	o = Fn22911(m, 83490600)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208309
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	q = float32(0)
	Fn22245(m, o, q, base.F32_mul(ad, float32(-0.4)), q, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208310
	Fn22244(m, c, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208311
	Fn22244(m, c, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208312
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	if c != u {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aa
		ae = *(*float32)(unsafe.Add(a, uint32(c)+24))
		x = *(*float32)(unsafe.Add(a, uint32(d)+24))
		*(*float32)(unsafe.Add(a, uint32(c)+24)) = x
		af = *(*float32)(unsafe.Add(a, uint32(c)+28))
		*(*float32)(unsafe.Add(a, uint32(c)+28)) = base.F32_sub(base.F32_add(ae, af), x)
		m.G0 = b + 64
		return c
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
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208298
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = Fn22911(m, 83472760)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208299
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	k = Fn22911(m, 83490600)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208300
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	p = float32(0)
	Fn22245(m, k, base.F32_neg(w), p, p, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208301
	Fn21863(m, e, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208303
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if e == t {
		goto b
	}
	Fn21864(m, e, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = e
	goto d
}
func Fn22326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, A, i, B, C, c, j, k, D, E, F, l, G, n int32
	var H, I, J, o, K, p, L, N, O, q, P, r, Q, R, S, T int32
	var e, U, g, V, W, s, X, t, u, Y, Z, aa, ab, ac, ad, f int32
	var h, ae, af, v, ag, w, d, ah, ai, aj, ak, al, x, am, an, ao int32
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197211
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	i = *(*int32)(unsafe.Add(a, _consts[171]))
	if i&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = i | 1
	Fn22516(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197212
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197213
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C <= 0 {
		goto b
	}
	c = (l1 + 15) & -4
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197214
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197215
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	D = *(*int32)(unsafe.Add(a, _consts[172]))
	E = Fn1714(m, D, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197216
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G <= l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197217
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	H = *(*int32)(unsafe.Add(a, _consts[173]))
	I = Fn1714(m, H, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197218
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K <= o {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197219
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	L = *(*int32)(unsafe.Add(a, _consts[174]))
	N = Fn1714(m, L, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197220
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P <= q {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197221
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	Q = *(*int32)(unsafe.Add(a, _consts[175]))
	R = Fn1714(m, Q, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		f = j
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[176]))
	f = T
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197227
	h = Fn22911(m, 83494752)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af <= 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197229
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	Fn22521(m, h, l0, v, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197230
	w = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	d = Fn22911(m, 83496544)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197231
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = *(*int32)(unsafe.Add(a, _consts[11]))
	al = base.I32_div_s(d-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	x = d
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 32
	return x
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = *(*int32)(unsafe.Add(a, _consts[177]))
	f = ad
	goto c
g:
	ac = *(*int32)(unsafe.Add(a, _consts[178]))
	f = ac
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197222
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn22911(m, 83474392)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197223
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = Fn22911(m, 83494752)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W <= 1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197225
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	Fn22521(m, g, l0, s, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197226
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = base.I32_div_s(e-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(u)
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	x = e
	goto i
}
func Fn23685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, b, w, x, d, y, k, l, z, A, f, B, C, D, g int32
	var E, F, G, H, h, I, J, K, L, n, N, O, P, q, Q, R int32
	var S, T, o, c, U, V, W, i, X, Y, Z, aa, r, ab, s, j int32
	var e, ac, t, ad, ae, af, ag, ah, p, ai, aj, ak, al int32
	_, _, _ = F, J, O
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 24270
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if l1 == u {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if y == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d < 0 {
		goto f
	}
	if d == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24271
	l = Fn22911(m, 82587408)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24272
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24273
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24274
	D = *(*int32)(unsafe.Add(a, _consts[179]))
	g = Fn1572(m, f, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24276
	F = Fn1626(m, g, A)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24277
	H = *(*int32)(unsafe.Add(a, _consts[180]))
	h = Fn1572(m, g, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24278
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24279
	J = Fn1626(m, h, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24280
	L = *(*int32)(unsafe.Add(a, _consts[181]))
	n = Fn1572(m, h, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24282
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	O = Fn1626(m, n, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn1573(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	Fn1605(m, l, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24285
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3626(m, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = b + 32
	return
d:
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24287
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	c = Fn3477(m, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24288
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24289
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(V < W) == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24290
	i = Fn3478(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24292
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+16))
	if aa&-2 == 738 {
		s = i
		goto j
	}
	r = Fn25607(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	s = r
j:
	j = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24293
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24294
	if j < 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ac <= j {
		goto d
	}
	t = (e+15)&-4 + j<<2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24295
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ae <= j {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = af<<8 | ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24289
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ag < ah {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24297
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p != 0 {
		goto g
	}
	goto b
e:
	if d < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(T)
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	goto c
a:
	return
}
func Fn23936(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, q, r, s, t, u, v, d, w, x, y, z int32
	var f, A, B, C, D, E, F, G, H, c, g, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, e, ag, h, ah, i, ai, aj, j, ak, al, am, an, ao, k int32
	var ap, aq, ar, as, at, au int32
	var av int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = s, J, N, Q, T, W, Z, ab, ae, ai, ak, an, ar
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32526
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32527
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l0 == 0 {
		goto c
	}
	av = int64(*(*int32)(unsafe.Add(a, uint32(l1)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32529
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	p = Fn1709(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn24246(m, av+base.I64_extend_i32_s(p))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32530
	s = Fn1586(m, l1, 34)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32531
	u = Fn1709(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 1 {
		goto f
	}
	d = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32532
	w = Fn1702(m, l0, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32533
	y = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if y&1 != 0 {
		goto h
	}
	Fn24614(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32534
	f = d + 1
	A = Fn1709(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32535
	C = Fn1702(m, l0, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32536
	E = Fn1702(m, l0, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if C&-32 != 55296 {
		goto d
	}
	if E&-64 != 55552 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32537
	G = Fn24221(m, l0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G & 65535
	g = f
i:
	switch c + -8 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto e
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
	if c == 34 {
		goto o
	}
	if c != 92 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32543
	I = *(*int32)(unsafe.Add(a, _consts[183]))
	J = Fn1723(m, l1, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32531
	k = g + 1
	ap = Fn1709(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if k < ap {
		d = k
		goto g
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32552
	ar = Fn1586(m, l1, 34)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = at
	m.G0 = b + 32
	return
c:
	Fn22909(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	c = w
	g = d
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32551
	am = *(*int32)(unsafe.Add(a, _consts[184]))
	an = Fn1723(m, l1, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
e:
	if 94 < uint32(c+-32) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32544
	ab = Fn1586(m, l1, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32542
	Y = *(*int32)(unsafe.Add(a, _consts[185]))
	Z = Fn1723(m, l1, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32541
	V = *(*int32)(unsafe.Add(a, _consts[186]))
	W = Fn1723(m, l1, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32540
	S = *(*int32)(unsafe.Add(a, _consts[187]))
	T = Fn1723(m, l1, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32539
	P = *(*int32)(unsafe.Add(a, _consts[188]))
	Q = Fn1723(m, l1, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32538
	L = *(*int32)(unsafe.Add(a, _consts[189]))
	N = Fn1723(m, l1, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32545
	ad = *(*int32)(unsafe.Add(a, _consts[190]))
	ae = Fn1723(m, l1, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32546
	e = Fn2049(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32547
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32548
	h = Fn1709(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 3 < h {
		goto q
	}
	i = h + -4
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32549
	ai = Fn1586(m, l1, 48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = i + 1
	if j != 0 {
		i = j
		goto r
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32550
	ak = Fn1723(m, l1, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24106(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, G, b, H, n, I, f, J, K, L, N, o, c, O, P, Q int32
	var R, S, p, q, r, s, t, u, T, g, v, U, w, V, h, x int32
	var W, X, Y, d, Z, aa, ab, ac, y, i, j, e, ad, ae, af, k int32
	var ag, ah, z, A, ai, aj, ak, al, am, an, ao, B, C, ap, aq, ar int32
	var as, at, l, au, av, D, aw int32
	var E int64
	_, _, _ = F, aj, al
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 162706246074372
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	n = *(*int32)(unsafe.Add(a, _consts[191]))
	if n&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[191])) = n | 1
	Fn23996(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37884
	f = Fn24294(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37885
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	K = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	if K&1 != 0 {
		goto f
	}
	Fn4157(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37887
	N = 0
	o = *(*int32)(unsafe.Add(a, _consts[193]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if f == N {
		goto b
	}
	c = Fn2188(m, f, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37888
	P = Fn24217(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 37889
	if base.B2i32(uint32(l0) < 1114112) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37890
	R = Fn1929(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[194]))
	if p != 0 {
		h = p
		goto h
	}
	q = *(*int32)(unsafe.Add(a, _consts[195]))
	if q != 0 {
		s = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37891
	r = 82592236
	*(*int32)(unsafe.Add(a, _consts[195])) = r
	s = r
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37892
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if u == t {
		g = t
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	g = T
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37893
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	v = Fn23090(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37894
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = Fn23091(m, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = w
	h = w
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37895
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	x = Fn1918(m, h, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x != l0 {
		l = x
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 37896
	X = Fn1920(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = X
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37897
	au = Fn24294(m, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = au
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aw
	m.G0 = b + 32
	return D
a:
	return 0
c:
	l = l0
	goto d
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37898
	d = Fn22911(m, 82569200)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37899
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 37900
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37901
	ab = Fn1709(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 1 {
		goto l
	}
	y = 0
	i = y
	j = y
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37902
	e = Fn24221(m, c, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37903
	ae = Fn24222(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37904
	k = Fn24294(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37906
	ah = 0
	z = *(*int32)(unsafe.Add(a, _consts[193]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if k == ah {
		goto b
	}
	A = Fn2186(m, k, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37907
	aj = Fn1723(m, d, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37909
	an = Fn24103(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 37901
	if an != 0 {
		goto p
	}
	B = i
q:
	C = ae + j
	ap = Fn1709(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if C < ap {
		i = B
		j = C
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37910
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ar = Fn1573(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	D = ar
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37908
	al = Fn24295(m, d, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
p:
	B = 1
	goto q
}
func Fn24403(m *base.Module, l0 int32) {
	a := m.M
	var D, E, b, F, G, H, s, I, J, c, g, t, h, u, i, j int32
	var K, L, N, v, O, d, w, k, x, l, n, P, Q, R, y, o int32
	var S, p, T, U, V, W, e, X, Y, Z, f, aa, ab, ac, ad, ae int32
	var z, af, q, ag, ah, A, ai, aj, ak, B, al, am, C, an, ao, r int32
	var ap, aq, ar int32
	_, _, _ = D, ab, ad
	D = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26632
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, _consts[196]))
	if s&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[196])) = s | 1
	Fn24393(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26633
	J = 0
	c = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == J {
		goto b
	}
	g = H - G
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < 1 {
		goto e
	}
	h = (c + 15) & -4
	u = t
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26654
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26656
	if j == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = Fn1955(m, j, i, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto g
	}
	v = u + -1
	if v != 0 {
		h = h + 4
		u = v
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26634
	O = 0
	d = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == O {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w < 1 {
		goto h
	}
	k = (d + 15) & -4
	x = w
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26650
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26652
	if n == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = Fn1955(m, n, l, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto j
	}
	y = x + -1
	if y != 0 {
		k = k + 4
		x = y
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26636
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = Fn1702(m, o, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26637
	U = *(*int32)(unsafe.Add(a, _consts[199]))
	V = Fn1732(m, U, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if -1 < V {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26638
	e = Fn22911(m, 82569200)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26639
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26640
	Z = *(*int32)(unsafe.Add(a, _consts[200]))
	f = Fn1572(m, e, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26641
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26642
	ab = Fn1586(m, f, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26643
	ad = Fn1586(m, f, 39)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26644
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	z = Fn1573(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26645
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	q = Fn24397(m, l0, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26647
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == 0 {
		goto b
	}
	Fn22925(m, q)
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
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq + r
	m.G0 = b + 32
	return
g:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26657
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn24396(m, l0, 5, i, an, g, C)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = 3
	goto c
j:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26653
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn24396(m, l0, 5, l, al, g, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = 2
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26648
	A = Fn1744(m, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26649
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn24396(m, l0, 5, A, aj, g, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = 1
	goto c
}
func Fn24515(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, p, b, q, r, g, s, t, u, h, v, w, x, i, y, z int32
	var A, j, B, C, D, k, E, F, G, l, H, I, J, n, o, K int32
	var L, N, e, f, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, d, ar int32
	c = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 23395
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if l0 == c {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch r + -1 {
	case 0, 2, 3:
		goto b
	case 1:
		goto e
	case 4:
		goto f
	default:
		d = c
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ar
	m.G0 = b + 32
	return d
b:
	d = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23416
	ao = *(*int32)(unsafe.Add(a, _consts[201]))
	ap = Fn1714(m, e, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		d = c
		goto c
	}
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23410
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23411
	f = Fn1741(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 122 < f {
		goto h
	}
	switch f + -40 {
	case 0:
		goto i
	case 1, 4:
		d = c
		goto c
	case 2:
		goto j
	case 3:
		goto k
	case 5:
		goto l
	default:
	}
	if f == 91 {
		goto g
	}
	d = c
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23397
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[202]))
	t = Fn1714(m, g, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23399
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[203]))
	w = Fn1714(m, h, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23401
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[204]))
	z = Fn1714(m, i, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23403
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[205]))
	C = Fn1714(m, j, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23405
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[206]))
	F = Fn1714(m, k, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23407
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[207]))
	I = Fn1714(m, l, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23409
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == n {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[208]))
	L = Fn1714(m, o, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		d = n
		goto c
	}
	goto b
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23419
	ak = *(*int32)(unsafe.Add(a, _consts[209]))
	al = Fn1714(m, e, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto b
	}
	d = c
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23418
	ah = *(*int32)(unsafe.Add(a, _consts[210]))
	ai = Fn1714(m, e, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	d = c
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23417
	ae = *(*int32)(unsafe.Add(a, _consts[211]))
	af = Fn1714(m, e, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	d = c
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23415
	ab = *(*int32)(unsafe.Add(a, _consts[212]))
	ac = Fn1714(m, e, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto b
	}
	d = c
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23414
	Y = *(*int32)(unsafe.Add(a, _consts[213]))
	Z = Fn1714(m, e, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	d = c
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23413
	V = *(*int32)(unsafe.Add(a, _consts[214]))
	W = Fn1714(m, e, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	d = c
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23412
	S = *(*int32)(unsafe.Add(a, _consts[215]))
	T = Fn1714(m, e, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	d = c
	goto c
h:
	switch f + -123 {
	case 0:
		goto o
	case 1, 2:
		d = c
		goto c
	case 3:
		goto n
	default:
	}
	if f == 1344 {
		goto m
	}
	if f != 45678 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23420
	P = *(*int32)(unsafe.Add(a, _consts[216]))
	Q = Fn1714(m, e, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	d = c
	goto c
}
func Fn24651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, y, b, z, c, A, B, h, C, D, i, d, E, F, G, f int32
	var H, t, I, J, K, L, N, j, O, P, Q, k, R, l, e, S int32
	var T, U, g, V, u, W, X, Y, Z, aa, n, ab, ac, ad, o, ae int32
	var p, af, q, ag, ah, ai, aj, ak, r, al, v, s, am, an, ao, ap int32
	var aq, ar, as int32
	var w int64
	_, _ = x, C
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 116698556399620
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	c = Fn22911(m, 83708760)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27172
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn24648(m, c, 1, l2, l1, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27174
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto b
	}
	C = Fn3413(m, h, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 27175
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27177
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	i = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	d = Fn3477(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27178
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27179
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(F < G) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27180
	f = Fn3478(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27182
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	t = 0
	if f == t {
		j = t
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if K&-2 == 2430 {
		j = f
		goto c
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = L
c:
	Fn24656(m, b, c, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27179
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P < Q {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27183
	k = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27185
	l = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	e = Fn3477(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27186
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27187
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(T < U) == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27188
	g = Fn3478(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27190
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = 0
	if g == u {
		n = u
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+16))
	if Y&-2 == 2430 {
		n = g
		goto d
	}
	Z = Fn25607(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = Z
d:
	Fn24656(m, b, c, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27187
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ac < ad {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27191
	o = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	p = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if p == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27192
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn24656(m, b, c, p)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27193
	q = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = base.I32_div_s(c-aj, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ai+ak))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag
i:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if r == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27194
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Fn24656(m, b, c, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27195
	s = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if s == v {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+16))
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = base.I32_div_s(c-ap, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = am
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ar
	m.G0 = b + 32
	return c
a:
	return 0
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
}
