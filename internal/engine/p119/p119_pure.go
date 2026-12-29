package p119

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p118"
	"math"
	"unsafe"
)

func Fn129(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, C, b, D, e, E, o, p, q, c, r, i, f, j, F, s int32
	var G, H, I, t, J, K, u, L, d, g, N, v, O, w, P, Q int32
	var h, R, x, S, T, y, z, A, k, l, n, U, V, W, X int32
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 748823253090305
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	e = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == B {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174350
	if l2 < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E <= l2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+l2<<2)))
	p = l2 << 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if p <= q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = l2
	n = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174362
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if !(U <= l) {
		*(*int32)(unsafe.Add(a, uint32((n+15)&-4+l<<2))) = o
		V = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = V
		m.G0 = b + 32
		return
	}
a:
	Fn22930(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = p
	r = q
	i = l2
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if c < r {
		goto g
	}
	d = c
	g = f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174355
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174356
	if d < 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if N <= d {
		goto a
	}
	v = d << 2
	O = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+v)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174357
	P = Fn130(m, l1, o, O, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		goto i
	}
	A = i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174361
	k = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	l = A
	n = k
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174351
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174352
	if c < 0 {
		goto a
	}
	j = c | 1
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if F <= j {
		goto a
	}
	s = (f + 15) & -4
	G = *(*int32)(unsafe.Add(a, uint32(s+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174353
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H <= c {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+c<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174354
	J = Fn130(m, l1, G, I, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J != 0 {
		goto k
	}
	u = c
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	d = u
	g = L
	goto h
c:
	return
k:
	u = j
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174358
	h = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174359
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if R <= d {
		goto a
	}
	x = (h + 15) & -4
	S = *(*int32)(unsafe.Add(a, uint32(x+v)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174360
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if T <= i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x+i<<2))) = S
	y = d << 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if y <= z {
		c = y
		r = z
		i = d
		goto f
	}
	A = d
	goto j
}
func Fn285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, E, b, F, G, H, c, I, d, p, J, K, q, h, r, i int32
	var s, L, e, N, O, P, f, Q, t, R, u, S, j, T, U, V int32
	var v, w, x, W, X, Y, k, Z, y, aa, z, A, ab, B, C, D int32
	var l, n, ac, g, ad, ae, af int32
	var ag int64
	o = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104223
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	if l1 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G-H == l2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104225
	c = Fn220(m, l1, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104226
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104227
	if uint32(c+-65) < 26 {
		goto g
	}
	p = c
h:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if J == K {
		goto i
	}
	q = c
j:
	h = q + -32
	if 128 < h {
		goto k
	}
	if 63 < h {
		goto l
	}
	r = 16
m:
	ag = *(*int64)(unsafe.Add(a, uint32(d+r)))
	if base.I32_wrap_i64(int64(uint64(ag)>>(uint(base.I64_extend_i32_u(h))%64)))&1 != 0 {
		k = 1
		goto e
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104229
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if s&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = s | 1
	Fn284(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104231
	if i == 0 {
		goto b
	}
	e = Fn3591(m, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104232
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104233
	O = Fn3592(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		k = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104234
	f = Fn3593(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	u = R << 3
	S = *(*int32)(unsafe.Add(a, uint32(t+u)+16))
	if 4294967279 < uint32(S+-568) {
		v = f
		w = t
		x = u
		goto p
	}
	j = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	v = j
	w = V
	x = U << 3
p:
	W = *(*int32)(unsafe.Add(a, uint32(w+x)+132))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, v, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto o
	}
	k = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if k == Z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104238
	y = 89434444
	aa = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z&1 == aa {
		l = y
		n = z
		goto c
	}
	g = y
d:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return ad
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
c:
	*(*int32)(unsafe.Add(a, _consts[4])) = n | 1
	Fn277(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = l
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104240
	C = 89434436
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	if D&1 != 0 {
		g = C
		goto d
	}
	l = C
	n = D
	goto c
a:
	return 0
g:
	p = c | 32
	goto h
i:
	q = p
	goto j
l:
	r = 24
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104239
	A = 89434436
	ab = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B&1 == ab {
		l = A
		n = B
		goto c
	}
	g = A
	goto d
}
func Fn293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, b, D, o, E, h, F, e, c, G, H, I, i, j, f int32
	var J, p, K, q, d, k, L, N, O, r, s, t, P, g, Q, u int32
	var v, R, S, w, l, T, x, U, V, y, z, n, W, X, A, Y int32
	var Z int32
	_ = B
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90861
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	if o&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = o | 1
	Fn253(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90863
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	F = 0
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if h == F {
		goto b
	}
	c = Fn3477(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90864
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H < I {
		goto f
	}
	y = e
	z = l2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90874
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = Fn22911(m, 82503560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90875
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn294(m, n, z-l2, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = n
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return A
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
f:
	i = e
	j = l2
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90866
	f = Fn3478(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90869
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	q = K << 3
	d = *(*int32)(unsafe.Add(a, uint32(p+q)+16))
	if uint32(d+-4935) < 2 {
		goto c
	}
	if uint32(d+-4939) < 154 {
		goto c
	}
	if uint32(d+-5097) < 4294966722 {
		goto c
	}
	if uint32(d+-4525) < 2 {
		goto c
	}
	if uint32(d+-4531) < 40 {
		goto c
	}
	if 343 < uint32(d+-4573) {
		r = f
		s = p
		t = q
		goto j
	}
c:
	k = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	r = k
	s = O
	t = N << 3
j:
	P = *(*int32)(unsafe.Add(a, uint32(s+t)+100))
	g = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, r, l1, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90870
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if -1 < u {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90871
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if v&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = v | 1
	Fn277(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	A = S
	goto h
d:
	y = l
	z = x
	goto g
k:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90873
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if i == 0 {
		goto b
	}
	l = Fn257(m, i, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	x = u + j
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U < V {
		i = l
		j = x
		goto i
	}
	goto d
	goto d
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, y, b, z, g, A, c, B, l, h, C, n, i, o, d, p int32
	var e, D, q, r, E, F, s, t, G, H, f, I, u, v, J, K int32
	var w, x, L, N, O, P int32
	var j int64
	k = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 477256765931527
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if l2 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111121
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if A == 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111123
	c = Fn24800(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111124
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	i = c
	o = l
	d = l2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111126
	p = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	e = Fn527(m, l0, l1, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 111127
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111128
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111129
	r = Fn1379(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111130
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	Fn562(m, l0, q, r, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111131
	s = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	t = Fn1377(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	Fn562(m, l0, s, t, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111133
	f = Fn527(m, l0, l1, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111134
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111135
	v = Fn1378(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111136
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	Fn562(m, l0, u, v, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111137
	w = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = Fn1376(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111138
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	Fn562(m, l0, w, x, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 48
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111122
	h = Fn24799(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 111125
	n = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if h == 0 {
		goto b
	}
	i = l2
	o = n
	d = h
	goto d
a:
	return
}
func Fn693(m *base.Module) {
	a := m.M
	var l, n, b, o, c, p, q, r, s, t, u, d, v, w, x, y int32
	var z, A, e, B, C, D, E, F, G, f, H, I, J, K, L, N int32
	var g, O, P, Q, R, S, T, h, U, V, W, X, Y, Z, i, aa int32
	var ab, ac, ad, ae, af, j, ag, ah, ai, aj, ak, al, k, am, an, ao int32
	var ap, aq, ar, as, at int32
	_, _ = l, as
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114839
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = Fn22911(m, 82525648)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[11])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114841
	d = Fn22911(m, 82525904)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114842
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(d-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, _consts[13])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114843
	e = Fn22911(m, 82526160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114844
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	C = *(*int32)(unsafe.Add(a, _consts[14]))
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = base.I32_div_s(e-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, _consts[15])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114845
	f = Fn22911(m, 82526416)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114846
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = base.I32_div_s(f-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114847
	g = Fn22911(m, 82526672)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114848
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = base.I32_div_s(g-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, _consts[19])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114849
	h = Fn22911(m, 82526928)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114850
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	V = *(*int32)(unsafe.Add(a, _consts[20]))
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = base.I32_div_s(h-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int32)(unsafe.Add(a, _consts[21])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114851
	i = Fn22911(m, 82527184)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114852
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	af = base.I32_div_s(i-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*int32)(unsafe.Add(a, _consts[23])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114853
	j = Fn22911(m, 82527440)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114854
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	ah = *(*int32)(unsafe.Add(a, _consts[24]))
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = base.I32_div_s(j-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ah
	*(*int32)(unsafe.Add(a, _consts[25])) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 114855
	k = Fn22911(m, 82527696)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114856
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
		an = *(*int32)(unsafe.Add(a, _consts[26]))
		ao = 0
		ap = *(*int32)(unsafe.Add(a, _consts[9]))
		aq = *(*int32)(unsafe.Add(a, _consts[10]))
		ar = base.I32_div_s(k-aq, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ap+ar))) = uint8(ao)
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
		as = 0
		*(*int32)(unsafe.Add(a, _consts[27])) = k
		at = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = at
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, b, v, w, c, d, x, y, z, A, B, i, C, e, D int32
	var E, F, G, H, j, I, f, J, K, L, n, N, o, O, P, g int32
	var Q, R, S, T, U, k, V, p, h, q, W, X, Y, Z, aa, l int32
	var ab, ac, ad, ae, af, ag, ah int32
	var r, s int64
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 520043230134276
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if l2 == t {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121083
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w <= 0 {
		goto b
	}
	c = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121084
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto h
	}
	i = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121085
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C <= 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121086
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto i
	}
	j = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121087
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I <= 2 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121089
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if L&-2 == 738 {
		o = f
		goto j
	}
	n = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	o = n
j:
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121090
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P <= 3 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121091
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto k
	}
	k = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121092
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V <= 4 {
		goto b
	}
	p = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121094
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	q = 0
	if h == q {
		l = q
		goto g
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+32))
	if Y == 83717680 {
		l = h
		goto g
	}
	Z = Fn25607(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = Z
g:
	ab = Fn835(m, i, j, O, k, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(p))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121095
	ad = Fn2054(m, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	m.G0 = b + 32
	return ad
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
h:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-5333) < 2 {
		i = d
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		i = A
		goto d
	}
a:
	return 0
i:
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if F&-2 == 5386 {
		j = e
		goto e
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = G
	goto e
k:
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if S&-2 == 5358 {
		k = g
		goto f
	}
	T = Fn25607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = T
	goto f
}
func Fn937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, b, s, t, u, h, v, i, w, j, x, k, y, l, z int32
	var c, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var n, Q, R, S, o, T, U, p, V, e, W, f, d, X, Y, Z int32
	var aa, ab, ac, g, ad, ae int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147259
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if t&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147260
	h = Fn536(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147261
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn24810(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147262
	j = Fn537(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147263
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn24810(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 147264
	if k < i {
		goto e
	}
	l = k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147265
	Fn24962(m, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = l2
g:
	if l3 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147267
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	A = Fn24942(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147268
	C = Fn24942(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn24943(m, c, A+C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147270
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	F = Fn24964(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147271
	H = Fn24964(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn24965(m, c, F+H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147273
	K = Fn24968(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147274
	N = Fn24968(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn24969(m, c, K+N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147275
	n = Fn537(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	R = Fn24810(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147277
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn537(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147278
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn931(m, l0, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147279
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = Fn537(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147280
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	e = Fn24916(m, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147281
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147283
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	d = Fn24729(m, f, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 147284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+16))
	if uint32(aa+-5335) < 2 {
		g = d
		goto i
	}
	ab = Fn25607(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = ab
i:
	if g != 0 {
		c = g
		goto g
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return
a:
	return
e:
	l = i
	goto f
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
}
func Fn985(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, j, e, k, l, f, n, c, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, d, an, ao int32
	var ap int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g, u, x, A, D, G, J, N, Q, T, W, Z, ac, af, ai, al
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 140128
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if k&e != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140129
	f = Fn22911(m, 82545344)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140130
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 140131
	c = Fn24817(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140132
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+48))
	q = *(*int32)(unsafe.Add(a, _consts[29]))
	if p == q {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 140133
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	u = Fn24794(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140134
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	x = Fn24794(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140135
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	A = Fn24794(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140136
	C = *(*int32)(unsafe.Add(a, _consts[33]))
	D = Fn24794(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140137
	F = *(*int32)(unsafe.Add(a, _consts[34]))
	G = Fn24794(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140138
	I = *(*int32)(unsafe.Add(a, _consts[35]))
	J = Fn24794(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140139
	L = *(*int32)(unsafe.Add(a, _consts[36]))
	N = Fn24794(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140140
	P = *(*int32)(unsafe.Add(a, _consts[37]))
	Q = Fn24794(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140141
	S = *(*int32)(unsafe.Add(a, _consts[38]))
	T = Fn24794(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140142
	V = *(*int32)(unsafe.Add(a, _consts[39]))
	W = Fn24794(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140143
	Y = *(*int32)(unsafe.Add(a, _consts[40]))
	Z = Fn24794(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140144
	ab = *(*int32)(unsafe.Add(a, _consts[41]))
	ac = Fn24794(m, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140145
	ae = *(*int32)(unsafe.Add(a, _consts[42]))
	af = Fn24794(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140146
	ah = *(*int32)(unsafe.Add(a, _consts[43]))
	ai = Fn24794(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140147
	ak = *(*int32)(unsafe.Add(a, _consts[44]))
	al = Fn24794(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140148
	d = Fn22911(m, 82591976)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 140150
	Fn22925(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn988(m *base.Module, l0 int32) {
	a := m.M
	var u, v, b, w, x, y, c, z, o, A, B, C, d, i, D, j int32
	var f, E, F, G, p, H, q, I, g, J, K, L, N, r, O, s int32
	var k, h, P, Q, R, S, T, U, e, l, V, W, X, Y, n, Z int32
	var aa, t, ab, ac, ad int32
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 140182
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if x&1 != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140183
	c = Fn24864(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140184
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = Fn24853(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140185
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	B = Fn24849(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < o {
		goto c
	}
	d = o
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 140186
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140187
	i = Fn24721(m, c, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140189
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	j = i
	f = 0
g:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if G&-2 == 5442 {
		q = j
		goto h
	}
	p = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	q = p
h:
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if I <= f {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 140190
	g = Fn24721(m, c, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140192
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if N&-2 == 5442 {
		s = g
		goto j
	}
	r = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	s = r
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140194
	k = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	h = Fn24729(m, k, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140195
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h != 0 {
		goto k
	}
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140196
	l = Fn24882(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140197
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	W = Fn24810(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140198
	if l == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_s(W)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140199
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn24926(m, e, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 140187
	n = Fn24721(m, c, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140189
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n != 0 {
		j = n
		f = f + 1
		goto g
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
a:
	return
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 140185
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	t = d + 1
	ab = Fn24849(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if t <= ab {
		d = t
		goto f
	}
	goto c
k:
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+16))
	if uint32(S+-5333) < 2 {
		e = h
		goto d
	}
	T = Fn25607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	goto d
}
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, v, b, w, i, x, j, y, k, z, l, A, e, B, n, C int32
	var o, D, p, E, q, F, c, G, H, I, f, J, g, K, r, L int32
	var h, N, O, P, s, Q, R, S, d, T, U, V, W, X, Y, Z int32
	var t int64
	_ = O
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 608145894277125
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	i = *(*int32)(unsafe.Add(a, _consts[45]))
	if i&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = i | 1
	Fn994(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141596
	j = Fn25007(m, l0, l1, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141597
	k = Fn25007(m, l0, l1, l3, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141598
	l = Fn1001(m, l0, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141599
	e = Fn22911(m, 82587408)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = Fn595(m, l0, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141601
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	o = Fn1583(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141602
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = Fn595(m, l0, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	q = Fn1583(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	c = Fn22911(m, 82569200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141605
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141606
	I = *(*int32)(unsafe.Add(a, _consts[46]))
	f = Fn1572(m, c, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141608
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto c
	}
	g = Fn1572(m, f, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141610
	if g == r {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[47]))
	h = Fn1572(m, g, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141612
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto c
	}
	O = Fn1572(m, h, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141613
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	s = Fn1573(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141614
	Fn1605(m, e, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141615
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn22925(m, e)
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141617
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	T = Fn24811(m, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141618
	V = Fn24968(m, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn1153(m, d, T, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 48
	return
}
func Fn1066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, y, z, k, A, g, B, l, n, c, h, i, f int32
	var C, D, E, F, o, G, d, p, H, I, J, q, K, L, N, O int32
	var P, Q, R, r, S, T, U, s, V, W, X, t, Y, Z, aa, e int32
	var u, ab, j, ac, ad, ae int32
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 118798
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	y = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 118799
	k = Fn536(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118800
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	g = Fn24916(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118801
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	l = 0
	n = g
	c = l
	h = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118803
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto c
	}
	f = Fn24729(m, i, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118804
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-5335) < 2 {
		d = f
		goto g
	}
	o = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	d = o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118805
	p = Fn537(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118806
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	I = Fn24913(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn537(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118808
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	L = Fn24913(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if (I-L)*l1 < 1 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = Fn24955(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118810
	Q = Fn24959(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118811
	r = Fn24959(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	T = Fn24955(m, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		e = c
		goto b
	}
h:
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118813
	s = Fn537(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	W = Fn24913(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118815
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn537(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Z = Fn24913(m, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if (W-Z)*l1 < 1 {
		e = c
		goto b
	}
i:
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118799
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	u = Fn536(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118800
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	j = Fn24916(m, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118801
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j != 0 {
		n = j
		c = e
		h = h + 1
		goto f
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
a:
	return 0
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return c
}
func Fn1067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, y, z, k, A, g, B, l, n, c, h, i, f int32
	var C, D, E, F, o, G, d, p, H, I, J, q, K, L, N, O int32
	var P, Q, R, r, S, T, U, s, V, W, X, t, Y, Z, aa, e int32
	var u, ab, j, ac, ad, ae int32
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 118817
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	y = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 118818
	k = Fn537(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118819
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	g = Fn24891(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118820
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	l = 0
	n = g
	c = l
	h = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118822
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto c
	}
	f = Fn24729(m, i, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118823
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-5335) < 2 {
		d = f
		goto g
	}
	o = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	d = o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118824
	p = Fn536(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118825
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	I = Fn24913(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118826
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = Fn536(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118827
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	L = Fn24913(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if (I-L)*l1 < 1 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118828
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = Fn24955(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118829
	Q = Fn24959(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118830
	r = Fn24959(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118831
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	T = Fn24955(m, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		e = c
		goto b
	}
h:
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118832
	s = Fn536(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118833
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	W = Fn24913(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118834
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = Fn536(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118835
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Z = Fn24913(m, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if (W-Z)*l1 < 1 {
		e = c
		goto b
	}
i:
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118818
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	u = Fn537(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118819
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	j = Fn24891(m, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118820
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j != 0 {
		n = j
		c = e
		h = h + 1
		goto f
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
a:
	return 0
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return c
}
func Fn1162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, f, q, r, s, g, t, u, v, w, x int32
	var c, y, h, z, A, B, C, D, i, E, F, G, H, I, d, J int32
	var e, K, L, N, O, P, Q, j, R, S, T, U, V, W int32
	_, _, _ = k, w, U
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109389
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if o&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109390
	f = Fn22911(m, 83713752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109391
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn24747(m, f, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109392
	g = Fn22911(m, 83713752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109393
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	u = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn24747(m, g, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109394
	w = Fn512(m, l0, 0, 1, f, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109395
	c = Fn22911(m, 82558096)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109396
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109397
	h = Fn22911(m, 82557832)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109398
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109399
	i = Fn22911(m, 82564200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109400
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109401
	if d != 0 {
		goto c
	}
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
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	K = *(*int32)(unsafe.Add(a, _consts[50]))
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = base.I32_div_s(d-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(e)
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109402
	Q = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	j = Fn22911(m, 83713752)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109403
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	S = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn24747(m, j, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109404
	U = Fn1163(m, c, b, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return c
}
func Fn1984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, G, b, c, j, k, H, r, l, I, s, t, f, g, u, n int32
	var o, p, h, J, v, i, K, w, L, N, O, P, Q, R, x, y int32
	var z, A, B, q, C, D, E, S, d, e, T, U int32
	F = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if F <= l4|l2 {
		goto g
	}
	d = c
	e = 0
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 48
	return e
c:
	Fn22930(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 89
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if k == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if H < l5+l2 {
		d = c
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90
	if l3 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91
	r = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if l == r {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	I = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if I < l5+l4 {
		d = c
		e = r
		goto b
	}
	s = 1
	if l5 < s {
		d = c
		e = s
		goto b
	}
	t = 1
	f = l2
	g = l4
	u = l5
	n = l4 << (uint(t) % 32)
	o = l2 << (uint(t) % 32)
	p = b + 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 92
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93
	if f < 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if J <= f {
		goto c
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32((h+13)&-2+o))))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95
	if g < 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if K <= g {
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32((i+13)&-2+n))))
	if l1 == 0 {
		z = v
		A = w
		B = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 56715043143680
	N = Fn1738(m, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 97
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 56715043143680
	Q = Fn1738(m, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	y = 65535
	z = N & y
	A = Q & y
	B = x
i:
	if z != A {
		goto e
	}
	q = 1
	C = 2
	D = u + -1
	if D == 0 {
		E = q
		goto f
	}
	f = f + q
	g = g + q
	u = D
	n = n + C
	o = o + C
	p = B
	goto h
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = S
	e = E
	goto b
e:
	E = 0
	goto f
d:
	return 0
	goto e
}
func Fn2371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, b, F, g, G, o, H, h, i, I, J, p, K, q, r int32
	var s, t, L, u, v, w, d, N, c, O, x, P, Q, R, y, S int32
	var T, U, j, e, V, W, z, f, X, Y int32
	var A, B, k, C int64
	var l, n float64
	_ = D
	D = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 21825
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	g = Fn2365(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21826
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21827
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = Fn2365(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g != o {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if h != i {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 63 < I {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 63 < J {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	f = base.B2i32(B < A) - base.B2i32(A < B)
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
	return f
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
	if g < o {
		goto g
	}
	z = 1
h:
	f = z
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < p {
		s = p
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = base.F64_mul(base.F64_convert_i32_s(K+-1), float64(0.3010299956639812))
	if base.F64_gt(l, float64(0)) != 0 {
		goto j
	}
	q = -2147483648
k:
	if base.F64_lt(base.F64_abs(l), float64(2.147483648e+09)) != 0 {
		goto l
	}
	r = q
m:
	s = r + 1
i:
	k = base.I64_extend_i32_s(h) - base.I64_extend_i32_s(i)
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < t {
		w = t
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = base.F64_mul(base.F64_convert_i32_s(L+-1), float64(0.3010299956639812))
	if base.F64_gt(n, float64(0)) != 0 {
		goto o
	}
	u = -2147483648
p:
	if base.F64_lt(base.F64_abs(n), float64(2.147483648e+09)) != 0 {
		goto q
	}
	v = u
r:
	w = v + 1
n:
	C = base.I64_extend_i32_s(s - w)
	if k+1 < C {
		f = g
		goto c
	}
	if C < k+-1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21830
	d = Fn2336(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21831
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn2336(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i <= h {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21832
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	x = Fn2341(m, 0-k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21834
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if d == 0 {
		goto b
	}
	Q = Fn2317(m, d, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = c
	e = Q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21839
	if e == 0 {
		goto b
	}
	V = Fn2359(m, e, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = V
	goto c
j:
	q = 2147483647
	goto k
l:
	r = base.I32_trunc_sat_f64_s(l)
	goto m
o:
	u = 2147483647
	goto p
q:
	v = base.I32_trunc_sat_f64_s(n)
	goto r
s:
	f = 0 - g
	goto c
t:
	if h == i {
		j = c
		e = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21835
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	y = Fn2341(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 21837
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if c == 0 {
		goto b
	}
	T = Fn2317(m, c, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = T
	e = d
	goto e
g:
	z = -1
	goto h
}
func Fn2819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, b, q, d, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, f, I, J, K, L, N, c, O, j, g int32
	var P, Q, R, S, T, U, k, V, h, W, X, l, Y, e, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, an int32
	var n int64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 429256211431428
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	d = Fn22911(m, 82615784)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99945
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = base.I32_div_s(d-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99946
	w = Fn3690(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(l0-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99947
	C = Fn2736(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(l0-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 99948
	f = Fn4153(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = base.I32_div_s(l0-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99949
	c = Fn22911(m, 82619536)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99950
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	g = Fn22911(m, 82646704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99951
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn3419(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99952
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn2820(m, c, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 99953
	W = Fn25510(m, 82611920)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = Fn22907(m, W, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99955
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if h == 0 {
		goto c
	}
	e = Fn3416(m, h, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 99956
	aa = Fn25510(m, 82611920)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e == 0 {
		i = o
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = Fn25509(m, aa, ac+ad<<3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		i = e
		goto b
	}
	ag = Fn25607(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = ag
b:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = base.I32_div_s(l0-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn2879(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, j, w, x, k, y, z, A, c, B, C, D, E int32
	var l, F, e, G, n, H, f, I, o, J, d, K, L, N, g, O int32
	var h, P, p, Q, i, R, S, T, q, U, V, W, r, X, Y int32
	var s int64
	_ = S
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 234367775408133
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	if j&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = j | 1
	Fn2870(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54569
	x = 0
	k = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if l0 == x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54570
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+116))
	c = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54571
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if E&-2 == 3960 {
		r = c
		goto c
	}
	l = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		r = l
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54572
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = Fn22911(m, 82620576)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54573
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	n = Fn1583(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	f = Fn1944(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54576
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	o = Fn1569(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54577
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	d = Fn22911(m, 82569200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54578
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn1584(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54579
	N = *(*int32)(unsafe.Add(a, _consts[55]))
	g = Fn1572(m, d, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54581
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54583
	if h == p {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
	i = Fn1572(m, h, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	S = Fn1572(m, i, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54586
	q = Fn1573(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54587
	Fn1605(m, e, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54588
	Fn22925(m, e)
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
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 48
	return r
}
func Fn2983(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, b, A, c, B, C, k, l, n, d, e, o, D, E, F int32
	var G, p, q, H, I, J, K, r, s, L, N, O, P, Q, R, t int32
	var u, v, w, f, S, g, T, h, U, i, j, x, V, W, X, Y int32
	var Z, aa, ab int32
	_, _, _, _, _, _, _, _ = D, F, H, J, L, O, Q, W
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 55117
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	c = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55118
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1571(m, c, 18)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55119
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	if k < 10 {
		goto e
	}
	l = 8
f:
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+9)))
	D = Fn1723(m, c, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = Fn1626(m, c, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55121
	if o < 10 {
		goto g
	}
	p = 132
h:
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	H = Fn1723(m, c, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = Fn1626(m, c, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 < e {
		goto i
	}
	if d < 1 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55123
	if e < 10 {
		goto j
	}
	r = 132
k:
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	L = Fn1723(m, c, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = Fn1626(m, c, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55125
	Q = Fn1586(m, c, 46)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 1000000
	u = base.I32_div_u_s(d, t)
	if d-u*t == 0 {
		goto l
	}
	v = 1000
	w = base.I32_div_u_s(d, v)
	if d-w*v != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55126
	f = Fn1868(m, w+1000000)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	i = f
	j = 55129
d:
	x = Fn1703(m, i, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	W = Fn1723(m, c, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55138
	Y = Fn1573(m, c)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = aa
		m.G0 = b + 32
		return Y
	}
a:
	return 0
e:
	l = 3448
	goto f
g:
	p = 37864
	goto h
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
j:
	r = 37864
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55134
	h = Fn1868(m, u+1000)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55136
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = h
	j = 55137
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55130
	g = Fn1868(m, d+1000000000)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55132
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	i = g
	j = 55133
	goto d
}
func Fn4010(m *base.Module, l0 int32) {
	a := m.M
	var D, E, b, F, i, p, q, g, r, s, t, u, v, w, h, G int32
	var H, c, I, j, f, e, J, K, x, k, L, y, d, N, l, n int32
	var O, z, P, A, Q, R, B, S, T, U, V, o, W, X, C, Y int32
	var Z, aa, ab, ac int32
	D = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 55774445305859
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == D {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	q = 1
	if p != 0 {
		goto e
	}
	g = q
f:
	if g <= 1073741823 {
		goto g
	}
	h = 1073741824
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12988
	G = Fn25510(m, 82668728)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = Fn22907(m, G, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12989
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto c
	}
	f = j
	e = 0
h:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J <= e {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12990
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K <= e {
		goto b
	}
	x = (f+15)&-4 + e<<2
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12991
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if L <= e {
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if k == y {
		goto j
	}
	d = k
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12992
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12993
	n = N & (h + -1)
	if n < 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O <= n {
		goto b
	}
	z = (c+15)&-4 + n<<2
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	B = 2048
	S = base.I32_div_s(d-R, B)
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = base.I32_div_s(c-U, B)
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	if l != 0 {
		d = l
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12989
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o != 0 {
		f = o
		e = e + 1
		goto h
	}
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
i:
	C = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = base.I32_div_s(l0-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 12994
	Fn4002(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	m.G0 = b + 32
	return
b:
	Fn22930(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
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
	goto d
e:
	g = p << (uint(q) % 32)
	goto f
l:
	r = g + -1
	s = 1
	t = r>>(uint(s)%32) | r
	u = t>>2 | t
	v = u>>4 | u
	w = v>>8 | v
	h = w>>16 | w + s
	goto d
a:
	return
}
func Fn4831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, q, b, r, s, d, t, e, u, v, w, x, y, j, z, A int32
	var B, f, C, D, E, n, F, o, G, k, H, p, I, J, g, K int32
	var L, N, O, P, Q, h, R, S, T, U, V, i, W, X, Y, Z int32
	var aa, c, ab, ac int32
	l = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38869
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l3 == l {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38870
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	d = Fn4832(m, l3, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38872
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+188))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, e, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38873
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if z <= d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38874
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4833(m, l3, A, d+1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38876
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+116))
	n = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if -1 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38877
	Fn4833(m, l3, o, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38878
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if H <= d {
		goto g
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38879
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4833(m, l3, I, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = -1
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38886
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+116))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l1, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38884
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+116))
	U = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l1, l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = U
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38882
	Fn4833(m, l3, o, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = n
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38881
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+116))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l1, l2, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	goto c
}
func Fn5019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, e, x, y, z, A, B, h, C, D, k, E, F int32
	var G, c, l, n, o, p, f, H, I, J, q, K, i, L, N, d int32
	var O, P, j, Q, r, R, S, T, g, s, t, U, V int32
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 15414637625347
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == u {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+100))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 < 0 {
		goto c
	}
	if A < l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3591
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 16793322127360
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	k = -1
	Fn5005(m, h, C, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3592
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l < 0 {
		goto d
	}
	n = l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3595
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+136))
	q = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, p, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q != -1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3596
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+46)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = N
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3599
	if g == 0 {
		goto b
	}
	s = g
h:
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = -1
	t = 0
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 48
	return t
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3600
	j = Fn22911(m, 82571680)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3601
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	r = Fn2182(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3602
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Fn1605(m, j, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3603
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
d:
	n = l1
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q < 0 {
		g = d
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3597
	if d == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if O == 0 {
		s = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3598
	Fn5004(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 1
	goto i
}
func Fn5065(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 10900626997248
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn25510(m, 82718584)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22907(m, f, 10)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[9]))
		l = *(*int32)(unsafe.Add(a, _consts[10]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = o
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn5454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, c, l, w, n, x, y, z, o, d, g, h, A int32
	var B, C, i, D, E, F, p, G, q, e, H, I, r, j, J, f int32
	var K, L, N, k, O, P, Q, s, R, S, T, U int32
	var V, W, X, Y int64
	_ = P
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 169405
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == t {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l < 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169407
	V = *(*int64)(unsafe.Add(a, uint32(c)+48))
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	n = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169408
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == o {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if g != 0 {
		goto f
	}
	r = -2
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 169410
	j = Fn22911(m, 82576768)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169411
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	f = Fn22911(m, 82569200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169412
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169413
	N = *(*int32)(unsafe.Add(a, _consts[58]))
	k = Fn1572(m, f, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169415
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	P = Fn1626(m, k, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169416
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	s = Fn1573(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169417
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	Fn1605(m, j, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169418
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169409
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	p = Fn157(m, g, w)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch p {
	case 0:
		goto c
	case 1:
		goto h
	default:
		r = p
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169423
	i = Fn22911(m, 82587408)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169424
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn1610(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169425
	Fn22925(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169420
	h = Fn22911(m, 82572448)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169421
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1610(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169422
	Fn22925(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169419
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H + base.I32_wrap_i64(X-W)
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	Y = *(*int64)(unsafe.Add(a, uint32(e)+48))
	m.G0 = b + 32
	return base.I32_wrap_i64(Y - V)
h:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(q)
	goto c
}
func Fn5499(m *base.Module) {
	a := m.M
	var t, u, b, v, n, w, o, e, x, y, z, f, A, g, B, h int32
	var C, p, D, E, q, r, F, c, G, d, H, I, J, K, i, L int32
	var N, j, O, P, Q, R, s, k, S, T, U, V, W, X int32
	var l int64
	_ = W
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(t)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 415731359416326
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	if n&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = n | 1
	Fn5499(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96796
	o = 0
	e = Fn5107(m, o, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96797
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn5109(m, e, 43, 44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96798
	Fn5109(m, e, 45, 46)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96799
	f = Fn5120(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96800
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn5136(m, f, -536870849)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn5127(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96802
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	p = Fn5133(m, g, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96803
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	q = -1
	r = Fn5102(m, E, 0, p, 1, q, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96804
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	c = Fn5126(m, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96805
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	d = Fn5130(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96806
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	Fn5103(m, f, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 96807
	Fn5103(m, g, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96808
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn5103(m, c, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96809
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	L = *(*int32)(unsafe.Add(a, _consts[62]))
	N = *(*int32)(unsafe.Add(a, _consts[63]))
	j = Fn5117(m, L, N, 1, 3, i, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96810
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn5104(m, d, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96811
	Q = *(*int32)(unsafe.Add(a, _consts[62]))
	R = *(*int32)(unsafe.Add(a, _consts[64]))
	s = 0
	k = Fn5117(m, Q, R, 1, 3, s, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn5104(m, d, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96813
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn5103(m, j, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 96814
	Fn5103(m, k, c)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		W = 0
		*(*int32)(unsafe.Add(a, _consts[65])) = r
		X = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = X
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn6112(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, i, F, G, H, f, I, J int32
	var K, j, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, k, ah, ai, aj int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74162
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[66]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = g | 1
	Fn6162(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74163
	q = Fn25522(m, 82780312)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = Fn1569(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74164
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 6)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74165
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74166
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74167
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn15622(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74168
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn22911(m, 83202184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn15622(m, f, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74170
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	P = Fn15626(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74171
	V = Fn18068(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74172
	ab = Fn15631(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = base.I32_div_s(c-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74173
	k = Fn15228(m, h, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74174
	Fn9042(m, l0, k)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aj
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6118(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, i, F, G, H, f, I, J int32
	var K, j, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, k, ah, ai, aj int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74445
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[69]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = g | 1
	Fn6169(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74446
	q = Fn25522(m, 82781848)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = Fn1569(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74447
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 6)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74448
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74449
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74450
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn15622(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn22911(m, 83202184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74452
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn15622(m, f, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74453
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	P = Fn15626(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74454
	V = Fn18068(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74455
	ab = Fn15631(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = base.I32_div_s(c-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74456
	k = Fn15228(m, h, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74457
	Fn9042(m, l0, k)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aj
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6119(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, i, F, G, H, f, I, J int32
	var K, j, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, k, ah, ai, aj int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74492
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[71]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = g | 1
	Fn6170(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74493
	q = Fn25522(m, 82782104)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = Fn1569(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74494
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 6)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74495
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74496
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn15622(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74498
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn22911(m, 83202184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74499
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn15622(m, f, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	P = Fn15626(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74501
	V = Fn18068(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74502
	ab = Fn15631(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = base.I32_div_s(c-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74503
	k = Fn15228(m, h, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74504
	Fn9042(m, l0, k)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aj
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6122(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, i, F, G, H, f, I, J int32
	var K, j, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, k, ah, ai, aj int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74615
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[73]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = g | 1
	Fn6173(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74616
	q = Fn25522(m, 82782872)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = Fn1569(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74617
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 6)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74618
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74619
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn15622(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn22911(m, 83202184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn15622(m, f, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74623
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	P = Fn15626(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74624
	V = Fn18068(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74625
	ab = Fn15631(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = base.I32_div_s(c-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74626
	k = Fn15228(m, h, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74627
	Fn9042(m, l0, k)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aj
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6158(m *base.Module) {
	a := m.M
	var s, t, b, u, v, w, d, x, y, z, A, n, f, B, g, h int32
	var o, p, q, C, r, D, E, i, F, G, H, c, I, j, J, K int32
	var L, N, O, P, Q, R, e, k, S, T, U, V, W, X, Y, l int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	_, _ = s, an
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 73681
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = Fn25510(m, 82575928)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = Fn22907(m, v, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = A - 16
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	if n < 1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = (d + 15) & -4
	h = B
	o = n
c:
	p = 4
	q = h + p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	r = o + -1
	if r != 0 {
		g = g + p
		h = q
		o = r
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 73682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	D = Fn3469(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 73683
	i = Fn22911(m, 83201928)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 73684
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	G = Fn25510(m, 83183456)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = Fn22907(m, G, 4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 73685
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	j = Fn22911(m, 83202184)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 73686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	K = *(*int32)(unsafe.Add(a, _consts[78]))
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn15624(m, j, 1, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 73687
	k = Fn22911(m, 83202184)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 73688
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	T = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn15622(m, k, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 73689
	l = Fn22911(m, 83202184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 73690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	aa = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn15622(m, l, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	af = base.I32_div_s(c-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 73691
	ag = Fn15631(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = base.I32_div_s(c-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 73692
	Fn15239(m, i, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 73693
	ao = *(*int32)(unsafe.Add(a, _consts[82]))
	ap = Fn15447(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		*(*int32)(unsafe.Add(a, _consts[83])) = ap
		ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, _consts[0])) = ar
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn6874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, t, u, v, e, w, x, y, z, c, A, k, B int32
	var C, D, E, F, l, G, H, I, f, J, n, K, L, g, N, O int32
	var d, h, P, Q, i, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var j, ac, ad, ae int32
	var o, p int64
	_ = R
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 865324240994308
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if l1 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201475
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+220))
	e = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201477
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201478
	if c == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201479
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
		goto e
	}
	l = b + 16
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201480
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+104))
	f = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201481
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	n = 0
	if f == n {
		d = n
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if uint32(g+-7665) < 168 {
		goto d
	}
	if uint32(g+-7835) < 4294965232 {
		goto d
	}
	if 1785 < uint32(g+-5855) {
		d = f
		goto c
	}
d:
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201483
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	P = Fn3917(m, h, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201488
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	R = Fn3462(m, i, d, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn6874(m, l0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201479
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
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 32
	return
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201484
	j = Fn22911(m, 82573472)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201485
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn1610(m, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 201486
	Fn22925(m, j)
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
func Fn7144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, c, x, d, y, l, z, n, A, B, e, C, D int32
	var E, f, F, o, G, p, g, h, H, I, J, q, r, s, K, i int32
	var L, j, N, O, k, P, Q, t, R, S int32
	var T, U, V, W float64
	_, _ = u, A
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 202274
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	c = Fn7141(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202275
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 82646704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202276
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn3617(m, d, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202278
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if d == 0 {
		goto b
	}
	A = Fn3413(m, d, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202280
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn3477(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202281
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202282
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(D < E) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202283
	f = Fn3478(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202286
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	p = G << 3
	g = *(*int32)(unsafe.Add(a, uint32(o+p)+16))
	if uint32(g+-7665) < 168 {
		goto c
	}
	if uint32(g+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(g+-5855) {
		q = o
		r = f
		s = p
		goto f
	}
c:
	h = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	q = J
	r = h
	s = I << 3
f:
	K = *(*int32)(unsafe.Add(a, uint32(q+s)+228))
	i = m.T0[K].(func(*base.Module, int32, int32) int32)(m, r, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202288
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(i)+40))
	if base.F64_eq(T, float64(2.2250738585072014e-308)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202289
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn22911(m, 82797704)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202291
	U = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = *(*float64)(unsafe.Add(a, uint32(c)+16))
	Fn6766(m, j, c, base.F64_mul(U, float64(0.5)), float64(0), V)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = j
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return t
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202292
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn22911(m, 82797704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202293
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202294
	W = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Fn6762(m, k, c, base.F64_mul(W, float64(0.5)), float64(0))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = k
	goto g
}
func Fn7181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, w, b, x, e, f, y, z, g, c, A, o, B, p, h, i int32
	var C, D, E, q, r, s, F, j, G, H, I, J, k, K, l, L int32
	var N, t, d, O, P, n, Q, R, S, T int32
	var U, u, V, W, X float64
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 869778122080259
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == v {
		goto b
	}
	f = Fn3491(m, e, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if f == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202512
	U = Fn7185(m, l0, f, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202514
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	c = Fn3618(m, g, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202517
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	p = B << 3
	h = *(*int32)(unsafe.Add(a, uint32(o+p)+16))
	if uint32(h+-7665) < 168 {
		goto c
	}
	if uint32(h+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(h+-5855) {
		q = c
		r = o
		s = p
		goto e
	}
c:
	i = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	q = i
	r = E
	s = D << 3
e:
	F = *(*int32)(unsafe.Add(a, uint32(r+s)+228))
	j = m.T0[F].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 202518
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202519
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+228))
	k = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202520
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = Fn7186(m, l0, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202521
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	u = Fn7184(m, l0, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202522
	if l == 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202523
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if k == t {
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 202524
	d = Fn22911(m, 83039216)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202525
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202526
		X = *(*float64)(unsafe.Add(a, uint32(j)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(U, X)
		*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(u, base.F64_mul(base.F64_sub(base.F64_sub(V, u), W), float64(0.5)))
		P = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = P
		m.G0 = b + 32
		return d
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
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202527
	n = Fn22911(m, 82573472)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202528
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	Fn1610(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202529
	Fn22925(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, c, x, d, y, l, z, n, A, B, e, C, D int32
	var E, f, F, o, G, p, g, h, H, I, J, q, r, s, K, i int32
	var L, j, N, O, k, P, Q, t, R, S int32
	var T, U, V, W float64
	_, _ = u, A
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 202616
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	c = Fn7186(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202617
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 82646704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202618
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn3617(m, d, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202620
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if d == 0 {
		goto b
	}
	A = Fn3413(m, d, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn3477(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202623
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202624
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(D < E) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202625
	f = Fn3478(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202628
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	p = G << 3
	g = *(*int32)(unsafe.Add(a, uint32(o+p)+16))
	if uint32(g+-7665) < 168 {
		goto c
	}
	if uint32(g+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(g+-5855) {
		q = o
		r = f
		s = p
		goto f
	}
c:
	h = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	q = J
	r = h
	s = I << 3
f:
	K = *(*int32)(unsafe.Add(a, uint32(q+s)+228))
	i = m.T0[K].(func(*base.Module, int32, int32) int32)(m, r, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202630
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(i)+40))
	if base.F64_eq(T, float64(2.2250738585072014e-308)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202631
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn22911(m, 82797704)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202632
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202633
	U = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = *(*float64)(unsafe.Add(a, uint32(c)+16))
	Fn6766(m, j, c, base.F64_mul(U, float64(0.5)), float64(0), V)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = j
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return t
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202634
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn22911(m, 82797704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202635
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202636
	W = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Fn6762(m, k, c, base.F64_mul(W, float64(0.5)), float64(0))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = k
	goto g
}
func Fn7850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, H, b, I, h, J, c, K, L, i, e, j, f, t, u, k int32
	var N, O, P, v, Q, w, l, g, n, R, x, y, o, p, S, T int32
	var z, A, q, d, B, C, D, E, r, U, s, V, W, F, X, Y int32
	var Z int32
	G = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 533619621756931
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == G {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124244
	c = Fn22907(m, 82492552, J+1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124245
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= 0 {
		goto c
	}
	i = 0
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124246
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == i {
		goto b
	}
	f = 0
	t = i
	u = j
	k = e + 4
e:
	N = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if N <= f {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124247
	O = Fn7849(m, l0, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124248
	v = f + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= v {
		goto c
	}
	w = t + O + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124246
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l != 0 {
		f = v
		t = w
		u = l
		k = k + 4
		goto e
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
a:
	return
c:
	Fn22930(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124249
	n = g + -1
	if n < 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R <= n {
		goto c
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(e+n<<2)))
	if y < x {
		goto g
	}
	o = x
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124250
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124251
	p = Fn7812(m, l1, l2+o, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124253
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		goto b
	}
	Fn7814(m, p, 45)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = o + 1
	if z <= y {
		o = z
		goto h
	}
	if g < 1 {
		goto i
	}
g:
	A = g + -1
	q = e
	d = 0
j:
	if l4 < 0 {
		goto k
	}
	if l4 != 0 {
		goto l
	}
	r = 43
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124254
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124255
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124256
	s = Fn7812(m, l1, U+l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124258
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if s == 0 {
		goto b
	}
	Fn7814(m, s, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	F = d + 1
	if g != F {
		q = q + 4
		d = F
		goto j
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
	return
k:
	if A == d {
		goto m
	}
	D = 43
n:
	if d != 0 {
		goto o
	}
	E = 44
p:
	r = E
	goto d
l:
	if A == d {
		goto q
	}
	B = 43
r:
	if d != 0 {
		goto s
	}
	C = 96
t:
	r = C
	goto d
q:
	B = 39
	goto r
s:
	C = B
	goto t
m:
	D = 46
	goto n
o:
	E = D
	goto p
}
func Fn8670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, y, e, z, d, A, f, g, B, h, C, n, i, D int32
	var c, E, o, p, F, G, q, r, H, I, J, K, j, L, N, O int32
	var P, Q, s, t, R, S, k, l, T, U, V, W, X, Y, u, Z int32
	var aa int32
	var v int64
	_, _, _, _ = N, P, R, U
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 394295177641988
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if l1 == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91805
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	e = Fn21023(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91807
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	d = Fn21024(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91808
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91809
	g = Fn20799(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91811
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	h = Fn19197(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91812
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91814
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if f == 0 {
		goto b
	}
	i = Fn15613(m, f, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91815
	c = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91817
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	p = Fn8664(m, b, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91818
	Fn1721(m, c, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91819
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	q = 89360556
	r = 91825
	H = Fn20800(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 3 {
		k = r
		l = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91820
	J = Fn20800(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = J + -2
	if j < 1 {
		k = r
		l = q
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 91821
	L = *(*int32)(unsafe.Add(a, _consts[84]))
	N = Fn1723(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91822
	P = Fn1626(m, c, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 91823
	if j == 1 {
		goto e
	}
	s = 40884
f:
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	R = Fn1723(m, c, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 91824
	l = 89360552
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 91826
	W = Fn1573(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = W
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return u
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
	Y = *(*int32)(unsafe.Add(a, _consts[85]))
	u = Y
	goto g
e:
	s = 40880
	goto f
}
func Fn8824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, u, v, f, w, d, x, y, e, z, A int32
	var B, C, D, E, F, G, g, h, i, j, H, I, J, K, L, k int32
	var l, N, O, P, n, Q, R, S, T, U, V, W, o, X, Y, Z int32
	var aa, ab, ac, ad int32
	var p int64
	_, _, _, _, _, _, _, _ = q, D, F, I, K, O, U, Y
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 278863636594692
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	c = Fn22911(m, 82569200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64929
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64930
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64931
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	v = *(*int32)(unsafe.Add(a, _consts[86]))
	f = Fn15667(m, l2, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64932
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn5512(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	y = *(*int32)(unsafe.Add(a, _consts[87]))
	e = Fn15667(m, l2, y, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64934
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64935
	A = Fn1709(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	k = 89352924
	l = 64939
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = Fn1723(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64945
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Q = *(*int32)(unsafe.Add(a, _consts[88]))
	R = Fn15667(m, l2, Q, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64946
	T = *(*int32)(unsafe.Add(a, _consts[89]))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64947
	W = *(*int32)(unsafe.Add(a, _consts[88]))
	o = Fn15667(m, l2, W, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64948
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Y = Fn1723(m, c, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 64949
	aa = Fn1573(m, c)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(b)))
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
c:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = Fn1723(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	K = Fn1723(m, c, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = g
	l = h
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64940
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	C = *(*int32)(unsafe.Add(a, _consts[90]))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64941
	F = Fn1723(m, c, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64942
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = 89313588
	h = 64944
	i = 89352876
	j = 64943
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 64936
	g = 89311708
	h = 64938
	i = 89352920
	j = 64937
	goto c
}
func Fn8890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, v, b, w, x, h, y, z, i, A, j, B, C, D, E, k int32
	var l, F, n, G, o, H, p, I, c, J, K, L, e, N, f, O int32
	var q, P, Q, r, R, S, T, g, U, s, V, W, X, Y, Z, t int32
	var aa int32
	var d float64
	_ = P
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 202825535586307
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if l3 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47225
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	x = *(*int32)(unsafe.Add(a, _consts[91]))
	h = Fn15667(m, l3, x, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn21108(m, h, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47227
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	A = *(*int32)(unsafe.Add(a, _consts[92]))
	j = Fn15667(m, l3, A, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47228
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	C = *(*int32)(unsafe.Add(a, _consts[93]))
	D = Fn1736(m, C, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if D == k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47229
	l = Fn22911(m, 82758896)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47230
	g = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if l1 != 0 {
		goto g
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
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 32
	return t
g:
	s = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = base.I32_div_s(l1-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47233
	Y = Fn8460(m)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		t = Y
		goto c
	}
a:
	return 0
d:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47234
	H = *(*int32)(unsafe.Add(a, _consts[91]))
	p = Fn15667(m, l3, H, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47235
	c = Fn22911(m, 82569200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47236
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47237
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	e = Fn1572(m, c, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47239
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47241
	if f == q {
		goto b
	}
	P = Fn1586(m, f, 34)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47242
	r = Fn1573(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47243
	S = Fn8458(m, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = S
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47231
	n = Fn22911(m, 82757616)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47232
	g = n
	goto f
}
func Fn10242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, k, h, x, y, z, e, A, B, C, f, D, E int32
	var F, G, c, H, I, J, K, L, N, l, O, P, Q, g, R, S int32
	var T, U, d, n, o, V, p, i, q, W, X, Y, r, Z, s, aa int32
	var ab, ac, t, ad, ae, af, ag, ah, j, ai, aj int32
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130635
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if l1 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130636
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	h = Fn5752(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130637
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	y = Fn10239(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		j = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130639
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+128))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130641
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+224))
	c = m.T0[G].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130642
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130643
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+108))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		j = h
		goto c
	}
	l = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130644
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+104))
	g = m.T0[Q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130645
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130647
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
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
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 32
	return j + 3
f:
	j = t
	goto c
e:
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+16))
	if base.B2i32(uint32(d+-1) < 7076)&base.B2i32(uint32(d+-841) < 4294966458)&(base.B2i32(uint32(d+-964) < 4294967179)&base.B2i32(uint32(d+-3637) < 4294964629))&base.B2i32(uint32(d+-3983) < 4294966952)&(base.B2i32(uint32(d+-6483) < 4294964798)&base.B2i32(uint32(d+-7075) < 4294966706)) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130647
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	i = g
	q = n
h:
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+68))
	r = m.T0[Y].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130648
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = Fn12457(m, q, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130649
	ab = Fn5752(m, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130643
	t = ab + l
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+108))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		l = t
		goto d
	}
	goto f
g:
	o = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130647
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if o == 0 {
		goto b
	}
	i = o
	q = p
	goto h
}
func Fn10391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, y, b, z, e, A, B, C, c, D, E, F, G, H, I, J int32
	var K, L, N, f, O, P, Q, R, S, T, i, j, o, U, V, W int32
	var X, g, Y, p, Z, aa, ab, ac, ad, k, ae, af, ag, ah int32
	var q, r, d, s, h, t, u, l, ai, v, w, x float64
	n = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 699950820229124
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == n {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+224))
	c = m.T0[C].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 162971
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162972
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+108))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	q = float64(0)
	w = q
	x = q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162980
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn22911(m, 83101624)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162981
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn13485(m, k, w, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 32
	return k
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
	return 0
f:
	r = float64(0)
	d = r
	s = r
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162973
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+104))
	f = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162974
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		i = J
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if uint32(R+-1) < 2 {
		i = f
		goto d
	}
	S = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = S
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162976
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	o = Fn12854(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162977
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162978
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+100))
	g = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, l1, o, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162979
	if g == p {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_ne(d, d) != 0 {
		u = d
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	l = h
i:
	ai = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 162972
	v = base.F64_add(s, ai)
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+108))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		d = l
		s = v
		goto h
	}
	w = l
	x = v
	goto g
e:
	l = u
	goto i
c:
	if base.F64_ge(d, h) != 0 {
		goto j
	}
	t = h
k:
	u = t
	goto e
j:
	t = d
	goto k
}
func Fn10484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, d, e, n, w, x, y, z, o, f, A, g, B int32
	var h, C, i, D, j, E, F, p, k, c, G, H, I, J, K, L int32
	var l, N, O, P, q, Q, R int32
	var S, T, U, V, r, s float64
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d == t {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58658
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	n = Fn12367(m, e, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if base.B2i32(z&-2 == 2170) == 0 {
		goto c
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58659
	f = Fn10485(m, b, 2, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58660
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	S = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58661
	g = Fn10485(m, b, 3, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58662
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58663
	h = Fn10485(m, b, 0, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58664
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58665
	i = Fn10486(m, b, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58669
	j = Fn22911(m, 83101624)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58670
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	r = float64(60)
	s = float64(1)
	Fn13485(m, j, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_add(S, T), float64(0.5)), float64(259.80762113533154)), r), s), base.F64_add(base.F64_add(base.F64_add(base.F64_add(U, V), float64(180)), r), s))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = j
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return q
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
c:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58672
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == p {
		goto b
	}
	c = Fn12366(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58674
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+116))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58675
	l = Fn22911(m, 83101624)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58676
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	O = base.I32_div_s(K+20, int32(21))
	Fn13485(m, l, base.F64_mul(base.F64_convert_i32_s(O), float64(175)), float64(588))
	a = m.M
	P = m.ExcPending
	if P == 0 {
		q = l
		goto d
	}
a:
	return 0
}
func Fn10513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var S, T, c, U, h, V, t, u, W, v, g, X, Y, Z, k, l int32
	var aa, ab, ac, a, F, d, G, H, I, w, x, y, J, K, ad, z int32
	var ae, af, ag, A, ah, L, ai, aj, B, ak, al, am, an int32
	var ao, C, D, n, o, p, E, q, r, s, e, i, f, N, O, j float64
	var P, Q, R float64
	_ = S
	S = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 3
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 58971
	U = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c + 4
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = U
	h = Fn10514(m, l0)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 58972
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	if h == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 58974
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = t
	if t == 0 {
		goto b
	}
	u = Fn13616(m, t, l1)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 58975
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = u
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 58977
	ao = *(*float64)(unsafe.Add(b, uint32(u)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = v
	if v == 0 {
		goto b
	}
	g = Fn3477(m, v)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 58978
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 58979
	Y = *(*int32)(unsafe.Add(b, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if Y < Z {
		goto h
	}
	C = float64(0)
	e = C
	i = C
	f = C
i:
	if base.F64_ne(e, e) != 0 {
		O = e
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto c
	}
	j = i
j:
	if base.F64_ne(f, f) != 0 {
		Q = f
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto d
	}
	R = j
k:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 58985
	B = Fn22911(m, 83101624)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 58986
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = B
	Fn13485(m, B, float64(1500), base.F64_add(ao, R))
	b = m.M
	al = m.ExcPending
	if al == 0 {
		am = *(*int32)(unsafe.Add(b, uint32(c)+4))
		*(*int32)(unsafe.Add(b, _consts[0])) = am
		m.G0 = c + 32
		return B
	}
a:
	return 0
b:
	Fn22909(m)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = float64(0)
	k = 0
	n = D
	o = D
	p = D
l:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 58980
	l = Fn3478(m, g)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 58983
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l
	if l == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, _consts[3]))
	ac = *(*int32)(unsafe.Add(b, uint32(l)))
	a = *(*int32)(unsafe.Add(b, uint32(ab+ac<<3)+16))
	F = -28
	d = -2
	G = -4
	H = -42
	I = -12
	w = -14
	x = -22
	y = -10
	J = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(F))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(d))&base.B2i32(uint32(a+-2051) < uint32(d)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(G)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(d)))&base.B2i32(uint32(a&-9+-5717) < uint32(d))&(base.B2i32(uint32(a+-5771) < uint32(H))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(I)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(w)))&(base.B2i32(uint32(a+-6901) < uint32(x))&base.B2i32(uint32(a+-6915) < uint32(y)))&(base.B2i32(uint32(a+-6925) < uint32(d))&base.B2i32(uint32(a+-6955) < uint32(F)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(d)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(y)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(J)))&(base.B2i32(uint32(a+-7377) < uint32(I))&base.B2i32(uint32(a+-7391) < uint32(G)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(y)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(x)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(H)))&(base.B2i32(uint32(a+-7717) < uint32(d))&base.B2i32(uint32(a+-7741) < uint32(x)))&(base.B2i32(uint32(a+-7797) < uint32(J))&base.B2i32(uint32(a+-7813) < uint32(w)))&(base.B2i32(uint32(a+-7817) < uint32(d))&base.B2i32(uint32(a+-7833) < uint32(w)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		z = l
		goto m
	}
	K = Fn25607(m)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	z = K
m:
	ae = *(*int32)(unsafe.Add(b, _consts[3]))
	af = *(*int32)(unsafe.Add(b, uint32(z)))
	ag = *(*int32)(unsafe.Add(b, uint32(ae+af<<3)+152))
	A = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, z, l1)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 58984
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = A
	if A == 0 {
		goto b
	}
	E = *(*float64)(unsafe.Add(b, uint32(A)+16))
	L = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if k < L {
		goto n
	}
	if L<<1 <= k {
		goto o
	}
	q = base.F64_add(n, E)
	r = o
	s = p
g:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 58979
	ai = *(*int32)(unsafe.Add(b, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if ai < aj {
		k = k + 1
		n = q
		o = r
		p = s
		goto l
	}
	e = q
	i = r
	f = s
	goto i
n:
	q = n
	r = o
	s = base.F64_add(p, E)
	goto g
o:
	q = n
	r = base.F64_add(o, E)
	s = p
	goto g
e:
	j = O
	goto j
c:
	if base.F64_ge(e, i) != 0 {
		goto p
	}
	N = i
q:
	O = N
	goto e
p:
	N = e
	goto q
f:
	R = Q
	goto k
d:
	if base.F64_ge(f, j) != 0 {
		goto r
	}
	P = j
s:
	Q = P
	goto f
r:
	P = f
	goto s
}
func Fn10812(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, g, o, p, q, h, r, s, t, c, u, v, w int32
	var x, y, z, A, d, B, C, D, E, F, G, e, H, I, J, i int32
	var K, L, N, O, P, Q, R, S, T, f, U, V, W, j, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75415
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[95]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = g | 1
	Fn10811(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75416
	p = Fn25522(m, 82981600)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75417
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	s = Fn25510(m, 83183456)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn22907(m, s, 7)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75418
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	v = Fn15630(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75419
	B = Fn15626(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75420
	e = Fn22911(m, 83202184)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75421
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	I = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn15622(m, e, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75422
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = Fn15626(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = base.I32_div_s(c-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75423
	f = Fn22911(m, 83202184)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75424
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	V = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn15622(m, f, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = 0
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = base.I32_div_s(c-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75425
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	aa = Fn15626(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	af = base.I32_div_s(c-ae, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75426
	ag = Fn15631(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = base.I32_div_s(c-ak, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aj+al))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75427
	am = Fn15228(m, h, c)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ao
		m.G0 = b + 32
		return am
	}
a:
	return 0
}
func Fn10987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, u, b, v, w, x, y, z, A, c, B, k, C, l, D, E int32
	var g, F, n, G, e, H, I, J, h, K, i, L, o, N, O, p int32
	var P, Q, R, S, q, f, d, T, U, V, W, X, r, s, Y, Z int32
	var aa, ab, ac, t, ad, ae int32
	_ = N
	j = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75359
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == j {
		c = j
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 1458 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75360
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75361
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	B = *(*int32)(unsafe.Add(a, _consts[97]))
	k = Fn15667(m, l3, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75362
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = Fn11768(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75363
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	E = *(*int32)(unsafe.Add(a, _consts[98]))
	g = Fn15667(m, l3, E, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75364
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	n = Fn21101(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75365
	e = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75366
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75367
	J = *(*int32)(unsafe.Add(a, _consts[94]))
	h = Fn1572(m, e, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75371
	if i == o {
		goto b
	}
	N = Fn1586(m, i, 34)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75372
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = Fn1573(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75373
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	Q = Fn8458(m, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = Q
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return t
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
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75374
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if c == q {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75375
	f = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn22911(m, 83030000)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75376
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = base.I32_div_s(d-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75377
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if f == r {
		goto b
	}
	s = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = base.I32_div_s(f-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75378
	ab = Fn8460(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = ab
	goto e
}
func Fn11159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var q, r, b, s, t, j, c, u, v, w, x, y, k, e, z, A int32
	var B, C, l, f, D, E, F, G, H, I, J, K, n, g, L, N int32
	var O, P, o, h, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, d, p, i float64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, _consts[99]))
	if l2 == t {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	u = *(*int32)(unsafe.Add(a, _consts[100]))
	if l2 == u {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161074
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	aa = m.T0[x].(func(*base.Module, int32, int32) float64)(m, c, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161076
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+100))
	ab = m.T0[B].(func(*base.Module, int32, int32) float64)(m, e, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161078
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+104))
	ac = m.T0[F].(func(*base.Module, int32, int32) float64)(m, f, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = base.F64_mul(base.F64_add(base.F64_add(aa, ab), ac), float64(0.5))
d:
	U = *(*int32)(unsafe.Add(a, _consts[101]))
	if l3 != U {
		i = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161085
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = Fn11152(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[99]))
	if l2 != W {
		goto g
	}
	i = base.F64_add(d, base.F64_mul(p, float64(0.5)))
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return i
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161084
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+100))
	af = m.T0[S].(func(*base.Module, int32, int32) float64)(m, h, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = af
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161080
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+100))
	ad = m.T0[J].(func(*base.Module, int32, int32) float64)(m, c, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161082
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+104))
	ae = m.T0[O].(func(*base.Module, int32, int32) float64)(m, g, n)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		d = base.F64_add(ad, ae)
		goto d
	}
a:
	return float64(0)
g:
	X = *(*int32)(unsafe.Add(a, _consts[100]))
	if l2 != X {
		i = d
		goto c
	}
	i = base.F64_add(d, base.F64_mul(p, float64(-0.5)))
	goto c
}
func Fn11220(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var r, s, b, t, d, h, j, u, v, w, x, e, y, k, l, z int32
	var A, B, C, c, D, f, E, F, G, H, n, I, J, K, L, N int32
	var o, O, P, Q, g, R, p, S, T, U, V, W, X, Y int32
	var q, i, Z float64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 776585921691652
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == r {
		goto b
	}
	j = Fn12321(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 180814
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180815
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+192))
	e = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180816
	if d == k {
		goto b
	}
	if base.F64_eq(l2, float64(0)) != 0 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180817
	l = Fn12395(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180819
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+192))
	c = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180820
	f = Fn22911(m, 83039216)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180821
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180822
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+184))
	n = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180823
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+112))
	Z = m.T0[L].(func(*base.Module, int32, int32) float64)(m, d, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180824
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = Z
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180825
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+192))
	g = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if base.F64_gt(q, i) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180826
	p = Fn13684(m, base.F64_sub(q, i), l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180828
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if g == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+120))
	m.T0[V].(func(*base.Module, int32, int32))(m, g, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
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
}
func Fn11451(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, t, d, u, g, v, h, i, w, x, y int32
	var z, A, B, C, D, E, e, F, j, k, G, H, I, J, K, L int32
	var N, O, f, P, l, n, Q, R, S, T, U, V, W, X, Y int32
	var o int64
	_, _, _, _ = p, D, N, W
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 371398706987012
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	c = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86474
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn3419(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86475
	d = Fn22911(m, 83006880)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86476
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = *(*int32)(unsafe.Add(a, _consts[102]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = g | 1
	Fn11452(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86477
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn22911(m, 83004912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(d-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86478
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn11836(m, d, h, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86479
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if c != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86480
	D = Fn3413(m, c, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86481
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83007392)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86482
	j = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn22911(m, 83000520)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = base.I32_div_s(e-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn11836(m, e, j, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86484
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	N = Fn3413(m, c, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86485
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83007648)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86486
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn22911(m, 83003632)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = base.I32_div_s(f-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86487
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn11836(m, f, l, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86488
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	W = Fn3413(m, c, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return c
}
func Fn11468(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, t, d, u, g, v, h, i, w, x, y int32
	var z, A, B, C, D, E, e, F, j, k, G, H, I, J, K, L int32
	var N, O, f, P, l, n, Q, R, S, T, U, V, W, X, Y int32
	var o int64
	_, _, _, _ = p, D, N, W
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 371308512673796
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	c = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86453
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn3419(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86454
	d = Fn22911(m, 83008176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	g = *(*int32)(unsafe.Add(a, _consts[102]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = g | 1
	Fn11452(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86456
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn22911(m, 83004912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(d-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86457
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn11836(m, d, h, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86458
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if c != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86459
	D = Fn3413(m, c, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86460
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83008432)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86461
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn22911(m, 83000520)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = base.I32_div_s(e-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86462
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn11836(m, e, j, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86463
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	N = Fn3413(m, c, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86464
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83008688)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86465
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn22911(m, 83003632)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = base.I32_div_s(f-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn11836(m, f, l, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 86467
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	W = Fn3413(m, c, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return c
}
func Fn11748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, b, y, g, c, z, A, h, B, n, C, D, E, F, d int32
	var o, i, p, G, e, H, q, I, J, K, L, N, j, r, O, P int32
	var Q, k, s, R, f, S, t, T, U, V, W, X, l, u, Y, Z int32
	var aa, v, ab, ac int32
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 186537
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if l1 == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186539
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn2919(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[105]))
	if l2 == A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186541
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	B = 0
	n = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if h == B {
		goto b
	}
	C = Fn2979(m, h, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186543
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if c == 0 {
		goto b
	}
	E = Fn2961(m, c, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
f:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186544
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if d == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186545
	p = Fn2952(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186547
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if i == 0 {
		goto b
	}
	e = Fn3826(m, i, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186548
	if e == q {
		j = 0
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if 4294967293 < uint32(K+-6857) {
		j = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186549
	r = Fn2961(m, d, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186550
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	P = Fn11697(m, r, d, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = P
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186551
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186552
	s = Fn2952(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if k == 0 {
		goto b
	}
	f = Fn3826(m, k, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186555
	if f == t {
		l = 0
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+16))
	if 4294967293 < uint32(V+-6857) {
		l = f
		goto d
	}
	W = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = W
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186556
	u = Fn2961(m, c, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186557
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Z = Fn11696(m, c, u, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = Z
	goto g
}
func Fn11843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, v, b, w, c, x, q, y, z, A, B, f, g, h, C, d int32
	var D, E, F, r, G, H, I, J, K, i, j, L, k, N, s, O int32
	var P, Q, R, S, e, T, U, V, l, W, n, X, t, o, Y, Z int32
	var aa, u, ab, ac int32
	p = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 100272
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100273
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn22911(m, 82504864)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100274
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = int32(*(*int8)(unsafe.Add(a, uint32(l1)+20)))
	Fn242(m, c, q, y, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100275
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100277
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn395(m, g, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100279
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	d = Fn405(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100280
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100281
	E = Fn1709(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		u = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100282
	r = Fn1709(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 100283
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I - r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100284
	Fn11842(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100286
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn395(m, i, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100288
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	k = Fn405(m, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	s = Fn1709(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 100291
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if P == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q - s
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100292
	Fn11842(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100294
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+104))
	l = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	n = Fn395(m, l, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100298
	if n == t {
		goto b
	}
	o = Fn405(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 100300
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	Z = Fn1709(m, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = base.B2i32(Z != 0)
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return u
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
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J + r
	goto e
g:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R + s
	goto h
}
func Fn12456(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, x, b, y, f, z, A, j, c, B, k, l, C, D, E, g int32
	var F, d, G, H, I, n, J, o, p, K, q, r, L, h, N, O int32
	var P, e, Q, s, R, S, T, t, U, V, W, X, Y, Z, u, aa int32
	var ab int32
	var v, w float64
	_ = V
	i = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 802055077756932
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == i {
		goto b
	}
	z = Fn1709(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186745
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	B = 0
	k = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if c == B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+140))
	g = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, j, l, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186747
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+172))
	n = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186748
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = Fn12457(m, n, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186750
	if g == q {
		goto b
	}
	r = Fn12890(m, g, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186751
	h = Fn22911(m, 83058936)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186752
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	O = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if O&1 != 0 {
		goto d
	}
	Fn12095(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186754
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Q = 0
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if e == Q {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+112))
	t = m.T0[T].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186755
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 486435111043072
	v = float64(0)
	Fn12458(m, h, r, s, t, v, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = h
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 48
	return u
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
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 186756
	w = float64(0)
	Y = Fn13749(m, w, w)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		u = Y
		goto e
	}
a:
	return 0
}
func Fn12690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, g, c, t, u, v, f, w, k, x, y, e, z int32
	var A, d, B, C, D, l, E, F, G, H, h, I, n, J, K, L int32
	var N, o, O, P, Q, R, S, i, T, U, V, W int32
	var p int64
	var j, X float64
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 829826336292869
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == q {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193210
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193211
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(u < v) == 0 {
		goto e
	}
	j = float64(0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193212
	f = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193213
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	k = 0
	if f == k {
		d = k
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	e = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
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
		d = f
		goto d
	}
c:
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193214
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193215
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+184))
	l = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193217
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+152))
	h = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193218
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	n = Fn12062(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193219
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+192))
	o = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l1, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193220
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+148))
	m.T0[R].(func(*base.Module, int32, int32))(m, d, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193221
	if h == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193211
	X = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T < U {
		j = base.F64_add(j, X)
		goto f
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return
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
	return
}
func Fn13698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, i, j, u, v, w, x, e, y, k, z, A, B int32
	var c, C, l, D, E, F, n, G, f, H, d, I, J, K, L, g int32
	var N, o, O, P, Q, R, S, p, h, T, U, V, W, X, Y int32
	var q, Z, aa float64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 750609959485443
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == r {
		goto b
	}
	j = Fn12321(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 174766
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174767
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+192))
	e = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174769
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+192))
	c = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174770
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174771
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+184))
	n = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174772
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	f = Fn13697(m, l0, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174773
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn22911(m, 83045880)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174774
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = float64(2)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = float64(1)
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174775
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	g = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if f == 0 {
		goto b
	}
	Z = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174777
	aa = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = Fn13684(m, Z, aa)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174779
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+120))
	m.T0[R].(func(*base.Module, int32, int32))(m, g, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 174781
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == p {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+148))
	m.T0[V].(func(*base.Module, int32, int32))(m, h, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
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
}
func Fn14034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, o, b, p, c, q, r, s, t, u, v, w, x, y, e, z int32
	var d, A, B, j, C, D, k, l, E, F, G, f, H, n, I, J int32
	var K, g, L, N, h, O, P, Q, R, S, T int32
	i = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101747
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l2 == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101748
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if q&1 != 0 {
		goto d
	}
	Fn5656(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[112]))
	if c == s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[113]))
	if c == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[114]))
	if c == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[115]))
	if c == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[116]))
	if c == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[117]))
	if c == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	if c != y {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101752
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83130664)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = Fn9381(m, e, l2, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101754
	j = *(*int32)(unsafe.Add(a, _consts[119]))
	if j&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = j | 1
	Fn14035(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101755
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if d == D {
		goto c
	}
	l = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = base.I32_div_s(d-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101756
	f = Fn22911(m, 82758640)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101757
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_promote_f32(l3)
	n = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = base.I32_div_s(d-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101758
	g = Fn9385(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101760
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g != 0 {
		goto g
	}
c:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = Fn9371(m, g, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return R
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 101749
	h = Fn22911(m, 82591976)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101750
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1610(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101751
	Fn22925(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64) {
	a := m.M
	var u, v, b, n, e, w, x, y, c, z, o, A, B, C, D, E int32
	var g, F, G, H, f, I, J, K, L, p, N, h, i, d, O, P int32
	var q, Q, R, S, T, U, V, W, X, r, Y int32
	var s int64
	var Z, aa, j, ab, ac, k, l, ad, t float64
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 435037237411844
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if l4 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101291
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	if l3 == 0 {
		goto b
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	aa = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	j = base.F64_sub(Z, aa)
	ab = *(*float64)(unsafe.Add(a, uint32(l4)+16))
	ac = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	k = base.F64_sub(ab, ac)
	l = base.F64_sqrt(base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k)))
	if base.F64_lt(l, float64(1e-09)) != 0 {
		r = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101293
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+224))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101294
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101295
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+108))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	g = l3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101296
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+104))
	f = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101298
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if 4294967293 < uint32(L+-5023) {
		h = f
		goto f
	}
	p = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	h = p
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101299
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101300
	ad = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 83102656)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101301
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	t = base.F64_mul(base.F64_mul(l5, float64(10)), ad)
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_mul(base.F64_div(k, l), t)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_mul(base.F64_div(j, l), t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101302
	Fn14280(m, b, l1, l2, h, g, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101303
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	q = Fn14281(m, g, d, float64(1))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 101295
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+108))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		g = q
		goto e
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	r = X
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 32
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
}
func Fn14310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, y, b, z, f, A, j, d, B, k, l, C, n, D, g, E int32
	var F, G, o, H, p, I, q, J, e, r, K, L, c, s, N, t int32
	var O, P, Q, u, R, v, S, h, T, U, i, V, W int32
	var w int64
	var X, Y float64
	x = 0
	y = m.G0
	b = y - 64
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 243713624244228
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 243679264505857
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 12
	if f == x {
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56745
	j = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if l1 == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56746
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	d = Fn17976(m, l1, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56747
	if l2 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56748
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	l = Fn14256(m, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56749
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	n = Fn14250(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto e
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56750
	if l3 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56751
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	E = *(*int32)(unsafe.Add(a, _consts[121]))
	F = Fn1714(m, l3, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = d
		goto c
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56752
	H = *(*int32)(unsafe.Add(a, _consts[121]))
	p = Fn14256(m, l2, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56753
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	q = Fn14250(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto c
	}
	e = q
e:
	X = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_gt(X, float64(0)) == 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56754
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Y = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56756
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if d == r {
		goto b
	}
	K = Fn12935(m, d, base.F32_demote_f64(Y))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56757
	s = Fn14308(m, l0, l2, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if s != 0 {
		h = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56758
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if l4 == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56759
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	O = *(*int32)(unsafe.Add(a, _consts[122]))
	P = Fn1714(m, l4, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		i = c
		goto d
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56760
	R = *(*int32)(unsafe.Add(a, _consts[122]))
	v = Fn14308(m, l0, l2, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if v == 0 {
		i = c
		goto d
	}
	h = v
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	T = Fn12916(m, c, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = T
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 64
	return i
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
}
func Fn14564(m *base.Module) {
	a := m.M
	var t, v, b, w, e, x, y, z, f, A, B, c, C, D, g, h int32
	var E, d, F, i, j, G, u, H, k, l, I, J, n, o, K, L int32
	var p, q, N, O, r, s, P, Q, R, S int32
	t = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 213468464545794
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	e = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == t {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+72))
	f = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49703
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49704
	c = Fn22907(m, 82492552, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49705
	D = 0
	g = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == D {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49706
	if h < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= h {
		goto a
	}
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d+h<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49707
	F = 0
	i = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == F {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49708
	if j < 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= j {
		goto a
	}
	u = 2
	*(*int32)(unsafe.Add(a, uint32(d+j<<(uint(u)%32)))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49709
	H = 0
	k = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == H {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49710
	if l < 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I <= l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+l<<2))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49711
	J = 0
	n = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == J {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49712
	if o < 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K <= o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+o<<2))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49713
	L = 0
	p = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == L {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49714
	if q < 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+q<<2))) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 49715
	O = 0
	r = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == O {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49716
	if s < 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(P <= s) {
		*(*int32)(unsafe.Add(a, uint32(d+s<<2))) = 6
		Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return
	}
a:
	Fn22930(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn14776(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, t, h, u, v, i, w, x, j, e, y, z, A, B int32
	var c, C, D, E, F, G, H, I, J, K, f, L, o, N, O, P int32
	var Q, R, d, k, p, g, S, T, U, V, W, X, l, Y, q, n int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 421868867682307
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == r {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if u != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 98225
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	i = Fn14656(m, l0, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98227
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(x)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98229
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	e = Fn4076(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98231
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 98232
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98233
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
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98234
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+104))
	f = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98235
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	o = 0
	if f == o {
		d = o
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if 4294967293 < uint32(P+-5687) {
		d = f
		goto c
	}
	Q = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98237
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	p = 0
	g = Fn3618(m, k, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98238
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		l = p
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+16))
	if 4294967293 < uint32(V+-5685) {
		l = g
		goto d
	}
	W = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = W
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98239
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98240
	Fn14690(m, d, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98242
	q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto b
	}
	Fn14654(m, n, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 98233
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
f:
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
}
func Fn15958(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, g, d, y, e, z, A, B, C, D, c int32
	var l, E, h, F, i, G, H, I, J, K, f, L, n, N, O, P int32
	var o, Q, R, S, p, T, q, r, U, s, V, W, j, X, Y, Z int32
	var aa int32
	var k int64
	_ = t
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 578652353855494
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = Fn15959(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134730
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn15761(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134731
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134732
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e != 0 {
		goto e
	}
	c = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134733
	l = Fn13439(m, 12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	h = Fn22911(m, 83207752)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134735
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = Fn22911(m, 83219312)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134736
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134737
	H = Fn1732(m, c, 93)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134738
	J = Fn25510(m, 82575928)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = Fn22907(m, J, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134739
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	n = Fn1703(m, c, H+1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134740
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	O = Fn5754(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = base.I32_div_s(f-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134741
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = Fn3469(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134742
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	r = 0
	Fn15878(m, i, p, l, r, r, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134743
	Fn15758(m, h, i, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134744
	j = Fn22911(m, 82587408)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134745
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134746
	Fn22925(m, j)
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
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-1) < 2 {
		c = e
		goto c
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
	goto c
}
func Fn15962(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, v, w, g, d, x, e, y, z, A, B, C, c int32
	var l, D, h, E, i, F, G, H, I, J, f, K, n, L, N, O int32
	var o, P, Q, R, p, S, q, T, r, U, V, j, W, X, Y, Z int32
	var k int64
	_ = s
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 578544979673094
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = Fn15963(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134705
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn15761(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134706
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134707
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e != 0 {
		goto e
	}
	c = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134708
	l = Fn13439(m, 12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134709
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	h = Fn22911(m, 83207752)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134710
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = Fn22911(m, 83219312)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134711
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134712
	G = Fn1732(m, c, 93)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134713
	I = Fn25510(m, 82575928)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = Fn22907(m, I, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134714
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	n = Fn1703(m, c, G+1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134715
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	N = Fn5754(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = base.I32_div_s(f-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134716
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = Fn3469(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134717
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	Fn15878(m, i, p, l, 0, 1, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134718
	Fn15758(m, h, i, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134719
	j = Fn22911(m, 82587408)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134720
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134721
	Fn22925(m, j)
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
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-1) < 2 {
		c = e
		goto c
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto c
}
func Fn15990(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, v, w, g, d, x, e, y, z, A, B, C, c int32
	var l, D, h, E, i, F, G, H, I, J, f, K, n, L, N, O int32
	var o, P, Q, R, p, S, q, T, r, U, V, j, W, X, Y, Z int32
	var k int64
	_ = s
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 579141980127238
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = Fn15991(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134844
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn15761(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134845
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134846
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e != 0 {
		goto e
	}
	c = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134847
	l = Fn13439(m, 12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	h = Fn22911(m, 83207752)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134849
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = Fn22911(m, 83219312)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134850
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134851
	G = Fn1732(m, c, 41)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134852
	I = Fn25510(m, 82575928)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = Fn22907(m, I, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134853
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	n = Fn1703(m, c, G+1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134854
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	N = Fn5754(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = base.I32_div_s(f-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134855
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = Fn3469(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134856
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	Fn15878(m, i, p, l, 1, 0, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134857
	Fn15758(m, h, i, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134858
	j = Fn22911(m, 82587408)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134859
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134860
	Fn22925(m, j)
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
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-1) < 2 {
		c = e
		goto c
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto c
}
func Fn15994(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, g, d, y, e, z, A, B, C, D, c int32
	var l, E, h, F, i, G, H, I, J, K, f, L, n, N, O, P int32
	var o, Q, R, S, p, T, q, r, U, s, V, W, j, X, Y, Z int32
	var aa int32
	var k int64
	_ = t
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 579034605944838
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = Fn15995(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134819
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn15761(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134820
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134821
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e != 0 {
		goto e
	}
	c = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134822
	l = Fn13439(m, 12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	h = Fn22911(m, 83207752)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134824
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = Fn22911(m, 83219312)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134825
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134826
	H = Fn1732(m, c, 41)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134827
	J = Fn25510(m, 82575928)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = Fn22907(m, J, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134828
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	n = Fn1703(m, c, H+1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134829
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	O = Fn5754(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = base.I32_div_s(f-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134830
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = Fn3469(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134831
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	r = 1
	Fn15878(m, i, p, l, r, r, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134832
	Fn15758(m, h, i, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 48
	return h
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134833
	j = Fn22911(m, 82587408)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134834
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134835
	Fn22925(m, j)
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
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-1) < 2 {
		c = e
		goto c
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
	goto c
}
func Fn16037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, u, b, v, w, x, o, y, z, A, B, j, e, C, D, E int32
	var F, c, G, p, H, I, J, K, L, k, N, O, P, f, Q, R int32
	var S, T, q, U, d, V, W, X, Y, r, g, Z, aa, ab, ac, ad int32
	var h, l, ae, s, af, ag, i, ah, ai int32
	var t int64
	n = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 523526448611332
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121894
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	w = Fn5523(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		i = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121895
	o = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	y = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if y&1 != 0 {
		goto g
	}
	Fn5900(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[133]))
	if o != B {
		i = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121897
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121899
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+224))
	c = m.T0[F].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121900
	if c == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121901
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+108))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		h = C
		goto d
	}
	k = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121902
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+104))
	f = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121904
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if T&-2 == 4984 {
		d = f
		goto i
	}
	q = Fn25607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	d = q
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121905
	V = Fn5910(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121906
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if X != l1 {
		goto j
	}
	r = 1
k:
	if r == 0 {
		goto e
	}
	if k == 0 {
		g = d
		goto f
	}
l:
	i = 0
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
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
a:
	return 0
d:
	if h == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121907
	l = Fn5922(m, h, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121908
	if l == s {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+40))
	ag = *(*int32)(unsafe.Add(a, _consts[133]))
	i = base.B2i32(af != ag)
	goto c
m:
	h = g
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121901
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+108))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		k = g
		goto h
	}
	goto m
e:
	g = k
	goto f
j:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = base.B2i32(Y == l1)
	goto k
}
func Fn16147(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var R, S, b, T, v, U, d, V, W, X, q, Y, w, Z, aa, ab int32
	var ac, ad, c, ae, af, ag, ah int32
	var l, ai, aj, ak, al, am, an, e, j, n, x, y, z, f, r, A float64
	var B, C, s, D, E, F, g, ao, ap, aq, ar, as, at, h, k, o float64
	var G, H, I, i, t, J, K, L, u, N, O, P, p, Q float64
	_ = R
	R = 0
	S = m.G0
	b = S - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181573
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	v = *(*int32)(unsafe.Add(a, _consts[134]))
	if v&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = v | 1
	Fn16080(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181575
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l1 == 0 {
		goto b
	}
	d = Fn3477(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181576
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181577
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W < X {
		goto s
	}
	Q = float64(0)
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	m.G0 = b + 32
	return Q
a:
	return float64(0)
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
s:
	l = float64(0)
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181578
	q = Fn3478(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181579
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	w = 0
	if q == w {
		c = w
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+16))
	if uint32(ab+-7109) < 2 {
		c = q
		goto k
	}
	ac = Fn25607(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181580
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181581
	ai = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	aj = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(base.F64_sub(ai, aj), float64(0)) != 0 {
		g = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181582
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181583
	ak = *(*float64)(unsafe.Add(a, uint32(c)+32))
	al = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_ne(base.F64_sub(ak, al), float64(0)) != 0 {
		g = l
		goto c
	}
	am = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	an = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(am, an)), float64(6)) == 0 {
		g = l
		goto c
	}
	e = float64(0)
	j = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	n = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_ne(j, j) != 0 {
		y = j
		goto l
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(n, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), n), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	z = n
v:
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(f, f) != 0 {
		B = f
		goto m
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(r, float64(0)) != 0 {
		goto e
	}
	C = r
w:
	s = base.F64_sub(z, C)
	if base.F64_ne(e, e) != 0 {
		E = e
		goto n
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto f
	}
	if base.F64_ne(s, float64(0)) != 0 {
		goto f
	}
	F = s
x:
	g = base.F64_add(l, F)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(base.F64_sub(ao, ap), float64(0)) != 0 {
		p = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181585
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181586
	aq = *(*float64)(unsafe.Add(a, uint32(c)+24))
	ar = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(base.F64_sub(aq, ar), float64(0)) != 0 {
		p = g
		goto g
	}
	as = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	at = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(base.F64_abs(base.F64_sub(as, at)), float64(6)) == 0 {
		p = g
		goto g
	}
	h = float64(0)
	k = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	o = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if base.F64_ne(k, k) != 0 {
		H = k
		goto o
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto h
	}
	if base.F64_ne(o, float64(0)) != 0 {
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), o), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto h
	}
	I = o
y:
	i = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	t = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_ne(i, i) != 0 {
		K = i
		goto p
	}
	if base.F64_ne(base.F64_div(float64(1), i), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto i
	}
	if base.F64_ne(t, float64(0)) != 0 {
		goto i
	}
	L = t
z:
	u = base.F64_sub(I, L)
	if base.F64_ne(h, h) != 0 {
		O = h
		goto q
	}
	if base.F64_ne(base.F64_div(float64(1), h), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto j
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto j
	}
	if base.F64_ne(u, float64(0)) != 0 {
		goto j
	}
	P = u
A:
	p = base.F64_add(g, P)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181577
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ae < af {
		l = p
		goto u
	}
	Q = p
	goto t
l:
	z = y
	goto v
d:
	if base.F64_le(j, n) != 0 {
		goto B
	}
	x = n
C:
	y = x
	goto l
B:
	x = j
	goto C
m:
	C = B
	goto w
e:
	if base.F64_ge(f, r) != 0 {
		goto D
	}
	A = r
E:
	B = A
	goto m
D:
	A = f
	goto E
n:
	F = E
	goto x
f:
	if base.F64_ge(e, s) != 0 {
		goto F
	}
	D = s
G:
	E = D
	goto n
F:
	D = e
	goto G
o:
	I = H
	goto y
h:
	if base.F64_le(k, o) != 0 {
		goto H
	}
	G = o
I:
	H = G
	goto o
H:
	G = k
	goto I
p:
	L = K
	goto z
i:
	if base.F64_ge(i, t) != 0 {
		goto J
	}
	J = t
K:
	K = J
	goto p
J:
	J = i
	goto K
q:
	P = O
	goto A
j:
	if base.F64_ge(h, u) != 0 {
		goto L
	}
	N = u
M:
	O = N
	goto q
L:
	N = h
	goto M
}
func Fn16289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, z, b, A, c, B, C, D, E, F, G, H, o, I, J, K int32
	var L, N, k, O, P, l, p, Q, q, h, R, S, T, U, V, d int32
	var W, X, r, Y, Z, aa, e, ab, ac, s, ad, ae, af, ag, f, ah int32
	var ai, t, aj, ak, al, am, g, an, ao, u, ap, aq, ar, as, i, at int32
	var au int32
	var j, v, av float64
	var w, x, y int64
	_, _, _ = D, G, K
	n = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 178993
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178994
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn5543(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178995
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = Fn16290(m, l0, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178996
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178997
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[135]))
	F = *(*int32)(unsafe.Add(a, _consts[136]))
	if base.B2i32(c == E)|base.B2i32(c == F) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178998
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 1
	I = *(*int32)(unsafe.Add(a, _consts[135]))
	if c == I {
		k = o
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[136]))
	if c == J {
		k = o
		goto e
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[137]))
	N = *(*int32)(unsafe.Add(a, _consts[138]))
	k = base.B2i32(c == L) | base.B2i32(c == N)
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178999
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = Fn5523(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179001
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	p = Fn18421(m, l, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179003
	h = *(*int32)(unsafe.Add(a, uint32(p)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == q {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+116))
	v = m.T0[T].(func(*base.Module, int32) float64)(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if base.F64_ge(v, float64(0)) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179004
	av = Fn16291(m, l0, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179005
	d = Fn22911(m, 83227936)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179006
	X = 0
	r = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = base.I32_div_s(d-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = av
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	i = d
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = at
	m.G0 = b + 32
	return i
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
	return 0
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179011
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn22911(m, 83227936)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179012
	ao = 0
	u = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	as = base.I32_div_s(g-ar, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aq+as))) = uint8(ao)
	y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = y
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, _consts[0])) = ap
	i = g
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179009
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn22911(m, 83227936)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179010
	ai = 0
	t = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	am = base.I32_div_s(f-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(ai)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	i = f
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 179007
	e = Fn22911(m, 83227936)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 179008
	ac = 0
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = base.I32_div_s(e-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	i = e
	goto d
}
func Fn16451(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, c, t, e, p, u, v, w, x, f, y, g, z int32
	var h, A, i, B, C, j, D, E, k, F, G, d, H, l, I, J int32
	var K, n, L, N, O, P, Q int32
	var R, S, T, o, U, V, W, X float64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146852
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	c = Fn16437(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146853
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146855
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+120))
	R = m.T0[w].(func(*base.Module, int32, int32) float64)(m, c, p)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146856
	f = Fn16444(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146857
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146859
	g = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	S = Fn15477(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146860
	h = Fn16446(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146862
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn17030(m, h, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146864
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	T = Fn15477(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = base.F64_mul(base.F64_add(base.F64_add(R, float64(10)), base.F64_sub(S, T)), float64(0.5))
	if base.F64_gt(o, float64(0)) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146865
	j = Fn16444(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146867
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	Fn17117(m, j, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146868
	k = Fn16446(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146870
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	Fn17118(m, k, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146871
	d = Fn16440(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146872
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = Fn16444(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146874
	if l == 0 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146875
	V = Fn16441(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn17117(m, l, base.F64_sub(U, V))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146876
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn16446(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146878
	W = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146879
	X = Fn16442(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn17118(m, n, base.F64_sub(W, X))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return
a:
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
}
func Fn16585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, w, b, x, e, c, y, d, z, A, B, C, l, f, D, E int32
	var F, n, o, g, G, H, I, J, p, K, q, r, s, t, L, h int32
	var N, O, P, Q, R, i, S, T, U, V, u, j, W, v, X, Y int32
	var Z int32
	k = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 448626513936386
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == k {
		goto b
	}
	c = Fn1709(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104455
	if l1 == 0 {
		goto b
	}
	d = c + 2
	if d < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104457
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	z = Fn7821(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn7814(m, l1, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if uint32(d) < 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104458
	Fn7815(m, l1, 1, c, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104459
	n = 0
	o = c + 1
	g = Fn7812(m, l1, o, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104461
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104462
	H = Fn7823(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn7814(m, g, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104463
	p = 1
	Fn7884(m, l1, p, p, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = n
	r = o
	s = 104464
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = 1
	Fn7884(m, l1, t, t, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104465
	h = Fn7812(m, l1, 0, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104467
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104468
	O = Fn7824(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn7814(m, h, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if uint32(d) < 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104469
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn7815(m, l1, 1, c, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	if q != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104470
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn7812(m, l1, c+1, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104472
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104473
	T = Fn7825(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn7814(m, i, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104474
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = 1
	j = Fn7812(m, l1, u, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104476
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if j == 0 {
		goto b
	}
	Fn7816(m, j, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104477
	f = Fn22911(m, 82573472)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104478
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1610(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104479
	Fn22925(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = 1
	if d != l {
		goto e
	}
	q = l
	r = 0
	s = 104463
	goto f
}
func Fn16607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, b, z, f, o, g, A, p, B, q, C, i, D, E, F int32
	var c, j, r, G, d, H, I, J, K, L, N, s, e, O, P, t int32
	var Q, R, S, T, U, k, u, V, W, h, X, Y, Z, aa, ab, v int32
	var ac, w, l, ad, ae, n, af, ag, ah, ai int32
	_, _, _, _, _ = T, V, Y, ad, af
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if l2 == x {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57724
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if o < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57725
	g = Fn3618(m, f, o+-1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57726
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	q = B << 3
	C = *(*int32)(unsafe.Add(a, uint32(p+q)+16))
	if 4294967265 < uint32(C+-4973) {
		c = g
		j = p
		r = q
		goto e
	}
	i = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	c = i
	j = F
	r = E << 3
e:
	G = *(*int32)(unsafe.Add(a, uint32(j+r)+16))
	switch G&-2 + -4954 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57742
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto b
	}
	af = Fn3413(m, n, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 32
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57738
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(j+aa<<3)+16))
	if ab&-2 == 4956 {
		w = c
		goto h
	}
	v = Fn25607(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	w = v
h:
	l = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57740
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l == 0 {
		goto b
	}
	ad = Fn3413(m, l, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57727
	d = Fn22911(m, 83246840)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57728
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if K&-2 == 4954 {
		s = c
		goto i
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = L
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57729
	e = Fn22911(m, 82646704)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57730
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = base.I32_div_s(d-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57732
	if e == t {
		goto b
	}
	T = Fn3413(m, e, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57734
	if k == u {
		goto b
	}
	V = Fn3413(m, k, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57735
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57736
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Y = Fn3621(m, h, X+-1, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16643(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, i, F, G, H, I, J, K int32
	var L, N, O, f, P, Q, R, j, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, k, ah, ai, aj int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62471
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[143]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = g | 1
	Fn16659(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62472
	q = Fn25522(m, 83251672)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = Fn1569(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62473
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 6)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62474
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62475
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62476
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[144]))
	Fn15622(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62477
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	I = Fn15629(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62478
	f = Fn22911(m, 83202184)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62479
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Q = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn15622(m, f, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62480
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	V = Fn15626(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = base.I32_div_s(c-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62481
	ab = Fn15631(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = base.I32_div_s(c-af, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62482
	k = Fn15228(m, h, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62483
	Fn9042(m, l0, k)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aj
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, w, b, x, y, z, A, B, C, c, D, f, E, F, G, H int32
	var n, o, I, p, J, d, q, K, r, L, g, N, h, i, s, O int32
	var P, Q, j, R, S, k, T, U, V, W, X, Y, l, Z, aa int32
	var t, u, v int64
	e = 0
	w = m.G0
	b = w - 64
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 264935057653765
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if l1 == e {
		c = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if A&-2 == 1436 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61686
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61687
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	D = *(*int32)(unsafe.Add(a, _consts[145]))
	f = Fn15667(m, l3, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[146]))
	G = Fn1714(m, f, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61690
	if G != 0 {
		goto f
	}
	n = 89442952
g:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	I = *(*int32)(unsafe.Add(a, _consts[147]))
	p = Fn15667(m, l3, I, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61691
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if c == 0 {
		goto b
	}
	d = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61692
	q = Fn16599(m, c, l2, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61693
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	r = 0
	L = *(*int32)(unsafe.Add(a, _consts[88]))
	g = Fn15667(m, l3, L, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g == 0 {
		j = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61694
	h = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61696
	i = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == 0 {
		goto b
	}
	s = Fn12281(m, i, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s != 0 {
		j = s
		goto d
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61697
	P = Fn8461(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = P
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 64
	return l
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
f:
	n = 89442948
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61698
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 248103080820736
	k = Fn16613(m, c, q, o, j, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	if k != 0 {
		goto h
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61699
	V = Fn8460(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = V
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 61700
	X = Fn8458(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = X
	goto e
}
func Fn16783(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, i, F, G, H, I, J, K int32
	var L, N, O, f, P, Q, R, S, j, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, k, ai, aj, ak int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62708
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[148]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = g | 1
	Fn16784(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62709
	q = Fn25522(m, 83254816)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = Fn1569(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62710
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 6)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62711
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62712
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62713
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[149]))
	Fn15622(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62714
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	I = Fn15626(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62715
	f = Fn22911(m, 83202184)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62716
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Q = *(*int32)(unsafe.Add(a, _consts[145]))
	R = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn15624(m, f, 1, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62717
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	W = Fn15626(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = base.I32_div_s(c-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62718
	ac = Fn15631(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = base.I32_div_s(c-ag, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(af+ah))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62719
	k = Fn15228(m, h, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62720
	Fn9042(m, l0, k)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ak
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16798(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, h, r, s, t, i, u, v, w, c, x, y, z int32
	var A, B, C, D, d, e, E, F, G, j, H, I, J, f, K, L int32
	var N, O, k, P, Q, R, g, S, T, U, l, V, W, X, Y, Z int32
	var aa, ab, ac, ad, n, ae, af, ag int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62086
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	h = *(*int32)(unsafe.Add(a, _consts[151]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = h | 1
	Fn16799(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62087
	s = Fn25522(m, 83255592)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	v = Fn25510(m, 83183456)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn22907(m, v, 5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62089
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	y = Fn15630(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62090
	e = Fn22911(m, 83202184)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62091
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	F = *(*int32)(unsafe.Add(a, _consts[152]))
	Fn15622(m, e, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62092
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	f = Fn22911(m, 83202184)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62093
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	L = *(*int32)(unsafe.Add(a, _consts[91]))
	N = *(*int32)(unsafe.Add(a, _consts[153]))
	Fn15624(m, f, 1, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	g = Fn22911(m, 83202184)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62095
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	T = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn15622(m, g, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = base.I32_div_s(c-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62096
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Y = Fn15631(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = base.I32_div_s(c-ac, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62097
	n = Fn15228(m, i, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62098
	Fn9042(m, l0, n)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ag
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17239(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var q, H, b, I, J, K, e, L, N, O, g, P, r, Q, R, s int32
	var S, T, t, h, U, V, W, X, Y, Z, f, aa, ab, ac, i, ad int32
	var u, ae, v, af, l, ag, ah, ai, w, x, y, aj, ak, al, am, an int32
	var ao, ap int32
	var z, c, d, j, A, B, n, k, C, D, o, E, aq, F, p, G float64
	q = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 648651730845698
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	if l0 == q {
		goto b
	}
	J = Fn3474(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		G = float64(0)
		goto i
	}
	if l1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151028
	e = Fn3477(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151029
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151030
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(N < O) == 0 {
		goto e
	}
	z = float64(0)
	c = z
	d = z
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151031
	g = Fn3478(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151033
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(r+Q<<3)+16))
	if 4294967247 < uint32(R+-6457) {
		t = r
		h = g
		goto l
	}
	s = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	t = T
	h = s
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151034
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(t+U<<3)+192))
	j = m.T0[V].(func(*base.Module, int32) float64)(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		B = d
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto c
	}
	n = j
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151036
	k = Fn16938(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		D = c
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto d
	}
	o = k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151030
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Y < Z {
		c = o
		d = n
		goto k
	}
	p = base.F64_add(n, o)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151046
	Fn3626(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = p
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ap
	m.G0 = b + 32
	return G
e:
	p = float64(0)
	goto h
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
	return float64(0)
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151038
	f = Fn3477(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151039
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151040
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(ab < ac) == 0 {
		goto e
	}
	E = float64(0)
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151041
	i = Fn3478(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151044
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	v = ae << 3
	af = *(*int32)(unsafe.Add(a, uint32(u+v)+16))
	if 4294967247 < uint32(af+-6457) {
		w = u
		x = i
		y = v
		goto p
	}
	l = Fn25607(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	w = ai
	x = l
	y = ah << 3
p:
	aj = *(*int32)(unsafe.Add(a, uint32(w+y)+200))
	aq = m.T0[aj].(func(*base.Module, int32) float64)(m, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151040
	F = base.F64_add(E, aq)
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if al < am {
		E = F
		goto o
	}
	p = F
	goto h
f:
	n = B
	goto m
c:
	if base.F64_ge(d, j) != 0 {
		goto q
	}
	A = j
r:
	B = A
	goto f
q:
	A = d
	goto r
g:
	o = D
	goto n
d:
	if base.F64_ge(c, k) != 0 {
		goto s
	}
	C = k
t:
	D = C
	goto g
s:
	C = c
	goto t
}
func Fn17277(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, j, t, u, v, d, w, x, k, y, z, A, B int32
	var C, D, e, E, F, l, G, H, I, c, J, f, K, L, N, O int32
	var P, g, Q, R, S, T, U, V, W, X, Y, Z, aa, n, ab, ac int32
	var o, h, ad, ae, af, ag, i, ah, p, ai, aj int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150898
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	j = 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<(uint(j)%32))+216))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150899
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150900
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x <= 1 {
		goto b
	}
	k = (d + 15) & -4
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150901
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z <= 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150902
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+216))
	e = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150903
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150904
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F <= 1 {
		goto b
	}
	l = (e + 15) & -4
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150905
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H <= 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150906
	c = Fn22911(m, 82841136)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150907
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	f = Fn22911(m, 82840616)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150908
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn7802(m, f, G-I+1, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150909
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+220))
	g = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+156))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = base.I32_div_s(c-Y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if g != 0 {
		n = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[131]))
	n = aa
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150912
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	ab = Fn7808(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150913
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	h = Fn17278(m, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150914
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h != 0 {
		goto e
	}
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
e:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150915
	i = Fn22911(m, 82840616)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150916
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	p = 1
	Fn7802(m, i, y-A+p, ab+ag+p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	m.G0 = b + 32
	return i
b:
	Fn22930(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17392(m *base.Module, l0 int32) {
	a := m.M
	var s, B, b, C, e, f, D, E, g, F, h, i, G, j, H, I int32
	var J, t, K, L, N, O, k, l, n, P, o, u, Q, R, S, p int32
	var c, v, w, x, y, d, q, z, A, T, U, r, V, W, X int32
	s = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 643695338586114
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149873
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	D = Fn17389(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149874
	g = Fn17390(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149875
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149876
	h = *(*int32)(unsafe.Add(a, uint32(g)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn17391(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149878
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = Fn16990(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149879
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	I = Fn17387(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149881
	if h == 0 {
		goto b
	}
	t = Fn15501(m, h, base.F64_convert_i32_s(I))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149883
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if j == 0 {
		goto b
	}
	Fn15496(m, j, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149895
	r = Fn22911(m, 82573472)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149896
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Fn1610(m, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149897
	Fn22925(m, r)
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
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = *(*int32)(unsafe.Add(a, _consts[155]))
	if f == N {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[156]))
	if f == O {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149884
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149886
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	n = Fn16584(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149887
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149888
	u = Fn17387(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = base.I32_div_s(u, int32(-2))
	S = base.I32_div_s(o, int32(2))
	p = R + S
	if -1 < p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149889
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149890
	v = *(*int32)(unsafe.Add(a, uint32(c)+92))
	w = 0 - p
	if w < v {
		goto g
	}
	x = w
h:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = x
f:
	y = p + u
	if y <= o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149894
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	q = y - o
	if q <= -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149898
	z = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if q < z {
		goto i
	}
	A = q
j:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = A
	goto c
a:
	return
g:
	x = v
	goto h
i:
	A = z
	goto j
}
func Fn18137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, v, k, w, x, g, c, y, d, z, A int32
	var B, C, h, D, i, E, F, j, f, G, l, H, I, J, K, L int32
	var N, O, e, n, P, Q, R, S, T, U, V, W, X, o, Y, Z int32
	var p int64
	_, _ = Q, U
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 351289670107140
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if l1 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81792
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[157]))
	u = Fn2171(m, l1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		o = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81793
	k = *(*int32)(unsafe.Add(a, _consts[158]))
	if k&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = k | 1
	Fn18130(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81795
	x = 0
	g = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == x {
		goto b
	}
	c = Fn5061(m, g, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81796
	d = Fn22911(m, 82590736)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81797
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 81798
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81799
	B = Fn5018(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81800
	h = Fn5012(m, c, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81802
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	E = Fn3917(m, i, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81804
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	f = Fn4067(m, j, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81805
	if f == l {
		e = 0
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-1) < 2 {
		e = f
		goto c
	}
	K = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81807
	n = Fn5024(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81808
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	Q = Fn5008(m, c, d, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 81799
	S = Fn5018(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81809
	U = Fn5016(m, c, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 81810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = Fn1573(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return o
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 81806
	N = Fn5021(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
	goto c
}
func Fn18765(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var r, s, b, t, c, u, v, w, x, y, z, A, B, f, C, l int32
	var D, g, E, h, F, n, G, i, H, j, I, o, J, K, L, k int32
	var N, O, P, Q, R, S, T int32
	var p int64
	var e, q, d, U, V, W, X float64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 811005789601796
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	c = Fn22911(m, 83330256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188829
	if c == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	e = base.F64_div(base.F64_mul(l2, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(e)), float64(0.05)) == w {
		goto d
	}
	d = float64(0)
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188830
	f = Fn22911(m, 83102656)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188831
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_s(0 - v<<2)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = float64(-9)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188832
	l = Fn12193(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188833
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	g = Fn13563(m, f, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188834
	h = Fn22911(m, 83102656)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188835
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = float64(0)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = float64(-8)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188836
	n = Fn12193(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188837
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	i = Fn13563(m, h, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188838
	j = Fn22911(m, 83119296)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188839
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if g == 0 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188840
	V = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = V
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = U
	o = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188841
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	k = Fn22911(m, 83119296)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188842
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if i == 0 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188843
	X = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = X
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = W
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return c
a:
	return 0
c:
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
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), e)), float64(0.05)) != 0 {
		d = float64(1.5707963267948966)
		goto b
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), e)), float64(0.05)) != 0 {
		d = float64(3.141592653589793)
		goto b
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), e)), float64(0.05)) != 0 {
		d = float64(4.71238898038469)
		goto b
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), e)), float64(0.05)) != 0 {
		goto e
	}
	q = l2
f:
	d = q
	goto b
e:
	q = float64(0)
	goto f
}
func Fn18858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, b, y, k, z, f, g, A, B, C, h, l, D, n, E int32
	var o, i, F, G, p, c, H, j, q, I, J, K, r, L, N, O int32
	var P, d, Q, s, R, S, T, U, e, V, t, W, X, Y, Z, aa int32
	var ab int32
	var u int64
	var v float64
	_ = w
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 741822456397828
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	v = float64(4)
	k = Fn13622(m, v, v)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172721
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	g = Fn17649(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172722
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	B = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if B&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172723
	h = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	l = Fn18409(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172725
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if h == 0 {
		goto b
	}
	n = Fn18001(m, h, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172727
	if g == o {
		goto b
	}
	i = Fn17680(m, g, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172729
	G = 0
	p = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	if i == G {
		goto b
	}
	c = Fn17681(m, i, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172730
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172732
	q = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+100))
	r = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 172733
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172734
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+192))
	d = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l1, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172735
	s = Fn22911(m, 83041896)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172737
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if d == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+192))
	e = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172739
	if e == t {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+X<<3)+120))
	m.T0[Y].(func(*base.Module, int32, int32))(m, e, k)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(b)))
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
}
func Fn19079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, A, h, B, C, c, d, D, e, i, j, E, F int32
	var k, G, H, I, l, J, f, K, n, o, L, p, q, r, N, s int32
	var O, t, g, u, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab int32
	var v float64
	var w int64
	x = 0
	y = m.G0
	b = y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	base.MemoryFill(m, b+28, x, int32(36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171389
	Fn18404(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171390
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171391
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	B = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if B&1 != 0 {
		goto c
	}
	Fn10057(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171392
	c = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	d = Fn19080(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171393
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171395
	i = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if d == 0 {
		goto b
	}
	j = Fn17975(m, d, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = base.I32_div_s(l0-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171396
	v = float64(0)
	l = Fn13749(m, v, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171398
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	K = 0
	n = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if f == K {
		goto b
	}
	o = Fn17700(m, f, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171399
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = Fn19080(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171400
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	s = Fn9500(m, o, p, q, h, l1, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = b + 48
	w = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = w
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171402
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == 0 {
		goto b
	}
	u = Fn17701(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 171404
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	if c == 0 {
		goto b
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+128))
	U = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, Q, s, l, j, u)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		W = 0
		X = *(*int32)(unsafe.Add(a, _consts[9]))
		Y = *(*int32)(unsafe.Add(a, _consts[10]))
		Z = base.I32_div_s(l0-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(W)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = U
		aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = aa
		m.G0 = b + 64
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
}
func Fn20256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, D, b, o, p, q, c, E, F, r, k, s, e, f, G, H int32
	var I, J, K, d, L, N, O, P, g, Q, t, R, u, h, v, S int32
	var w, T, U, V, i, W, X, x, Y, Z, aa, y, ab, ac, ad, z int32
	var A, l, B, C, ae, n, af, ag int32
	var ah int64
	_ = U
	j = 0
	D = m.G0
	b = D - 224
	m.G0 = b
	o = -1
	p = j
	q = j
	c = j
f:
	if o == 1 {
		e = p
		f = q
		goto g
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 180
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	s = b + 8
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	e = E
	f = b + 184
g:
	if e != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 14757
	if l4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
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
	ad = int32(m.ExcTag)
	ah = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ad == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	Fn95(m, x, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 224
	return y
i:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(X)+164))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if e != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 14764
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	Y = *(*int32)(unsafe.Add(a, _consts[131]))
	Z = Fn19912(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = Z
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 14758
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 14761
	if d == 0 {
		t = c
		goto n
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if 4294967293 < uint32(P+-1777) {
		u = d
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	g = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g != 0 {
		u = g
		h = g
		goto d
	}
	t = g
n:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = t
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	v = Fn19924(m, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 14762
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	w = Fn11856(m, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 14763
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = 65979287601152
	i = Fn22911(m, 83387520)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	y = i
	goto c
k:
	z = int32(ah)
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	B = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if C == 0 {
		goto e
	}
	if B == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if ae == B {
		goto o
	}
	n = 0
p:
	if n != 0 {
		af = *(*int32)(unsafe.Add(a, uint32(b)+220))
		o = n
		p = A
		q = f
		c = af
		goto f
	}
	Fn95(m, l, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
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
	n = C
	goto p
}
func Fn21168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, c, u, v, d, w, x, y, f, z, A, g, B int32
	var C, D, E, k, F, G, H, I, l, J, e, K, L, N, h, O int32
	var i, P, n, Q, R, S, o, T, U, j, V, p, W, X, Y int32
	var q int64
	_, _, _ = r, D, R
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 179688546762756
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	c = Fn22911(m, 82911336)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41838
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9406(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41839
	d = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41840
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41841
	y = *(*int32)(unsafe.Add(a, _consts[166]))
	f = Fn1572(m, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41843
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[167]))
	g = Fn1572(m, f, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41845
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[168]))
	D = Fn1572(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41846
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn1573(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41847
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn9396(m, c, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41848
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	H = *(*int32)(unsafe.Add(a, _consts[169]))
	Fn9396(m, c, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41849
	l = Fn21169(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41850
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	e = Fn22911(m, 82569200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41851
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41852
	N = *(*int32)(unsafe.Add(a, _consts[170]))
	h = Fn1572(m, e, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41854
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41856
	if i == n {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[168]))
	R = Fn1572(m, i, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41857
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	o = Fn1573(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41858
	Fn9396(m, c, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41859
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	j = Fn22911(m, 83440848)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 41860
	Fn21167(m, j, l0, b, p, l1)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = X
		m.G0 = b + 32
		return j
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
}
func Fn21242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, E, b, F, G, H, I, J, i, d, K, L, N, f, O, o int32
	var P, p, q, j, Q, R, S, r, s, t, T, U, V, W, k, e int32
	var X, Y, Z, g, aa, u, ab, v, w, l, ac, ad, ae, x, y, z int32
	var af, ag, ah, ai, aj, ak int32
	var c, h, A, B, n, C float64
	_ = D
	D = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if G != 0 {
		goto d
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161848
	I = Fn21243(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161850
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	d = Fn3477(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161851
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161852
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if L < N {
		goto f
	}
	C = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161858
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	e = Fn3477(m, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161859
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161860
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(Y < Z) == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161861
	g = Fn3478(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161864
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	v = ab << 3
	w = *(*int32)(unsafe.Add(a, uint32(u+v)+16))
	if uint32(w+-6837) < 4294962406 {
		goto j
	}
	if 4885 < uint32(w+-1949) {
		x = g
		y = u
		z = v
		goto k
	}
j:
	l = Fn25607(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	x = l
	y = ae
	z = ad << 3
k:
	af = *(*int32)(unsafe.Add(a, uint32(y+z)+136))
	m.T0[af].(func(*base.Module, int32, float64))(m, x, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161860
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ah < ai {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161866
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
f:
	c = float64(0)
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161853
	f = Fn3478(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161856
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	p = P << 3
	q = *(*int32)(unsafe.Add(a, uint32(o+p)+16))
	if uint32(q+-6837) < 4294962406 {
		goto m
	}
	if 4885 < uint32(q+-1949) {
		r = f
		s = o
		t = p
		goto n
	}
m:
	j = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	r = j
	s = S
	t = R << 3
n:
	T = *(*int32)(unsafe.Add(a, uint32(s+t)+132))
	h = m.T0[T].(func(*base.Module, int32, int32) float64)(m, r, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		B = c
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto c
	}
	n = h
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161852
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V < W {
		c = n
		goto l
	}
	C = n
	goto g
e:
	n = B
	goto o
c:
	if base.F64_ge(c, h) != 0 {
		goto p
	}
	A = h
q:
	B = A
	goto e
p:
	A = c
	goto q
}
func Fn21248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, K, b, L, N, l, e, O, P, Q, f, R, s, S, t, u int32
	var n, T, U, V, v, w, x, W, g, X, Y, Z, o, y, h, aa int32
	var ab, ac, i, ad, p, ae, af, ag, ah int32
	var z, A, c, B, j, C, D, q, ai, E, F, r, aj, d, k, G float64
	var H, I float64
	J = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161912
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	Fn21242(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161914
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	e = Fn3477(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161915
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161916
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if P < Q {
		goto g
	}
	z = float64(0)
	F = z
	r = z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161922
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161924
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<3)+152))
	i = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, h, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161925
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(i)+16))
	if 1 < y {
		goto i
	}
	d = r
j:
	k = *(*float64)(unsafe.Add(a, uint32(i)+8))
	if base.F64_ne(d, d) != 0 {
		H = d
		goto e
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
	I = k
k:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161926
	p = Fn22911(m, 83101624)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161927
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn13485(m, p, I, base.F64_add(base.F64_add(F, aj), float64(40)))
	a = m.M
	af = m.ExcPending
	if af == 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = ag
		m.G0 = b + 32
		return p
	}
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
g:
	A = float64(0)
	c = A
	B = A
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161917
	f = Fn3478(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161920
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	t = S << 3
	u = *(*int32)(unsafe.Add(a, uint32(s+t)+16))
	if uint32(u+-6837) < 4294962406 {
		goto m
	}
	if 4885 < uint32(u+-1949) {
		v = f
		w = s
		x = t
		goto n
	}
m:
	n = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	v = n
	w = V
	x = U << 3
n:
	W = *(*int32)(unsafe.Add(a, uint32(w+x)+152))
	g = m.T0[W].(func(*base.Module, int32, int32) int32)(m, v, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161921
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(c, c) != 0 {
		D = c
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto d
	}
	q = j
o:
	ai = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161916
	E = base.F64_add(B, ai)
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Y < Z {
		c = q
		B = E
		goto l
	}
	F = q
	r = E
	goto h
f:
	q = D
	goto o
d:
	if base.F64_ge(c, j) != 0 {
		goto p
	}
	C = j
q:
	D = C
	goto f
p:
	C = c
	goto q
i:
	d = base.F64_add(r, base.F64_mul(base.F64_convert_i32_u(y+-1), float64(20)))
	goto j
e:
	I = H
	goto k
c:
	if base.F64_ge(d, k) != 0 {
		goto r
	}
	G = k
s:
	H = G
	goto e
r:
	G = d
	goto s
}
func Fn22099(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var C, D, b, E, F, G, i, H, j, I, k, l, g, J, n, K int32
	var o, L, p, N, d, e, O, P, Q, R, f, S, q, T, r, U int32
	var V, W, X, s, Y, Z, aa int32
	var t, u, v, w int64
	var x, y, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, z, h, c, A float64
	var al, am, an, B, ao, ap, aq float64
	var ar float32
	C = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 910691980541957
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	if l0 == C {
		goto b
	}
	Fn21924(m, l0, l1, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212038
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212039
	Fn14059(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212040
	x = base.F64_promote_f32(l2)
	y = base.F64_promote_f32(l3)
	ab = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*float64)(unsafe.Add(a, uint32(l1)+48)) = base.F64_add(ab, base.F64_add(base.F64_mul(x, ac), base.F64_mul(y, ad)))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	af = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	*(*float64)(unsafe.Add(a, uint32(l1)+56)) = base.F64_add(ae, base.F64_add(base.F64_mul(x, af), base.F64_mul(y, ag)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212041
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	ar = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	Fn14062(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212043
	j = 1
	ah = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	z = base.F64_mul(base.F64_sqrt(base.F64_abs(base.F64_sub(base.F64_mul(ah, ai), base.F64_mul(aj, ak)))), base.F64_promote_f32(ar))
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	h = base.F64_floor(z)
	if base.F64_ge(base.F64_sub(z, h), float64(0.5)) != 0 {
		goto c
	}
	c = h
d:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	w = base.I64_trunc_sat_f64_s(c)
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	k = base.I32_wrap_i64(w)
	if k < j {
		goto g
	}
	l = k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212044
	g = Fn14084(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	n = Fn13437(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212046
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = Fn12181(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212047
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	p = Fn12901(m, n, g, g, o, 8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212048
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	e = Fn22911(m, 83039216)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212050
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	A = float64(0)
	al = *(*float64)(unsafe.Add(a, uint32(l1)+48))
	am = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	an = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212051
	B = float64(0)
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_add(ao, base.F64_add(base.F64_mul(B, ap), base.F64_mul(B, aq)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(al, base.F64_add(base.F64_mul(A, am), base.F64_mul(A, an)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212053
	if d == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+192))
	f = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212054
	q = Fn13790(m, i, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212056
	if f == r {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+120))
	m.T0[W].(func(*base.Module, int32, int32))(m, f, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 212057
	Fn14061(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 48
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
a:
	return
e:
	if base.F64_gt(c, float64(0)) != 0 {
		goto i
	}
	u = int64(-9223372036854775807 - 1)
j:
	if base.F64_ne(c, c) != 0 {
		goto k
	}
	v = u
l:
	w = v
	goto f
c:
	c = base.F64_add(h, float64(1))
	goto d
i:
	u = 9223372036854775807
	goto j
k:
	v = 0
	goto l
g:
	l = j
	goto h
}
func Fn22528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, b, u, l, v, w, n, c, d, x, e, y, o, z, A int32
	var f, p, g, B, C, D, E, F, h, G, i, H, I, j, J, K int32
	var k, L, N, O, P int32
	var q, r int64
	_ = s
	s = 0
	t = m.G0
	b = t - 64
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 846619658420228
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	l = *(*int32)(unsafe.Add(a, _consts[171]))
	if l&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = l | 1
	Fn22516(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197120
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197121
	w = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 835611657240577
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if c == w {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197122
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn22911(m, 83494752)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	o = Fn22527(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197124
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	Fn22521(m, e, l2, o, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if f != 0 {
		goto e
	}
d:
	p = b + 28
	r = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(p))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197133
	g = Fn22911(m, 83492960)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	C = *(*int32)(unsafe.Add(a, _consts[172]))
	Fn1605(m, g, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197135
	Fn22925(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197125
	h = Fn22911(m, 83482024)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = Fn22911(m, 83483888)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197127
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	Fn22105(m, i, d, f, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 197128
	j = Fn22911(m, 83496288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn22533(m, j, l0, 4, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197130
	k = Fn22911(m, 83496288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197131
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	Fn22533(m, k, l1, 5, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197132
	Fn22072(m, h, i, j, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 64
	return h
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
}
func Fn22971(m *base.Module, l0 int64, l1 int32, l2 int32) float64 {
	a := m.M
	var ae, af, b, ag, c, ah, d, ai, aj, ak, D, e, al, g, am, an int32
	var ao, q, ap, r, aq, s, ar, t, as, E, u, v, h, F, w, G int32
	var H, at, au, I, x, J, K, y, L, N, O, P, av, aw, ax int32
	var Q, R, ay, az, f, i, z, j, A, k, B, l, C, n, S, o int64
	var T, aA, U, aB, V, W, X, Y, Z, aa int64
	var ab, ac, ad, p float64
	_, _, _, _, _, _ = ae, ao, ap, aq, ar, as
	ae = 0
	af = m.G0
	b = af - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	if l0 == 0 {
		goto c
	}
	c = l1 + 330
	if c < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 36186
	ah = 0
	d = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == ah {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai <= c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 36187
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj <= c {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32((d+19)&-8+c<<3)))
	R = 0
	ak = m.G0
	D = 16
	e = ak - D
	m.G0 = e
	Fn25637(m, e, Q, l0)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(e)+8))
	az = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay + (R*Q + R*l0)
	m.G0 = e + D
	al = 0
	g = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 36189
	if g == al {
		goto d
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 36190
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if am <= c {
		goto e
	}
	an = int32(*(*int16)(unsafe.Add(a, uint32((g+13)&-2+c<<1))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 36191
	if base.B2i32(f == 0) == 0 {
		goto h
	}
	u = 64
i:
	v = 6 - u
	if -1 < v {
		goto j
	}
	o = f << (uint(base.I64_extend_i32_u(u+58)) % 64)
k:
	h = v + an
	if 2046 < h {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 36192
	F = 31
	w = base.I32_wrap_i64(o) & F
	G = w + -16
	H = G >> (uint(F) % 32)
	if 1 < G^H-H {
		x = 16
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 36194
	T = o & -32
	aA = Fn22972(m, T, 32, c, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 36195
	U = l0 - aA
	aB = Fn22972(m, T+32, 32, c, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	V = aB - l0
	if uint64(V) <= uint64(U) {
		goto m
	}
	x = 0 - w
f:
	W = o + base.I64_extend_i32_s(x)
	J = base.B2i32(288230376151711743 < uint64(W))
	X = int64(uint64(W) >> (uint(base.I64_extend_i32_u(J)) % 64))
	K = 0
	y = h + J
	if y <= K {
		goto n
	}
	Y = X
	P = y
o:
	Z = int64(uint64(Y)>>5)&4503599627370495 | base.I64_extend_i32_u(P)<<52
	if l2 != 0 {
		goto p
	}
	aa = Z
q:
	p = base.F64_reinterpret_i64(aa)
b:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = av
	m.G0 = b + 48
	return p
e:
	Fn22930(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	if l2 != 0 {
		goto r
	}
	ad = float64(0)
s:
	p = ad
	goto b
g:
	if l2 != 0 {
		goto t
	}
	ac = math.Float64frombits(uint64(0x7ff0000000000000))
u:
	p = ac
	goto b
j:
	o = int64(uint64(f) >> (uint(base.I64_extend_i32_u(v)) % 64))
	goto k
h:
	i = int64(uint64(f) >> 32)
	ao = base.B2i32(i == 0)
	if i == 0 {
		goto v
	}
	q = 32
w:
	if i == 0 {
		goto x
	}
	z = i
y:
	j = int64(uint64(z) >> 16)
	ap = base.B2i32(j == 0)
	if j == 0 {
		goto z
	}
	r = q | 16
A:
	if j == 0 {
		goto B
	}
	A = j
C:
	k = int64(uint64(A) >> 8)
	aq = base.B2i32(k == 0)
	if k == 0 {
		goto D
	}
	s = r | 8
E:
	if k == 0 {
		goto F
	}
	B = k
G:
	l = int64(uint64(B) >> 4)
	ar = base.B2i32(l == 0)
	if l == 0 {
		goto H
	}
	t = s | 4
I:
	if l == 0 {
		goto J
	}
	C = l
K:
	n = int64(uint64(C) >> 2)
	as = base.B2i32(n == 0)
	if n == 0 {
		goto L
	}
	E = t | 2
M:
	if n == 0 {
		goto N
	}
	S = n
O:
	u = 63 - (E | base.B2i32(1 < uint64(S)))
	goto i
v:
	q = 0
	goto w
x:
	z = f
	goto y
z:
	r = q
	goto A
B:
	A = z
	goto C
D:
	s = r
	goto E
F:
	B = A
	goto G
H:
	t = s
	goto I
J:
	C = B
	goto K
L:
	E = t
	goto M
N:
	S = C
	goto O
l:
	if l2 != 0 {
		goto P
	}
	ab = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	p = ab
	goto b
a:
	return float64(0)
m:
	if U == V {
		goto R
	}
	I = 32 - w
S:
	x = I
	goto f
R:
	I = 16
	goto S
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 36196
	L = 1 - y
	N = 64
	if L < N {
		goto T
	}
	O = N
U:
	Y = int64(uint64(X) >> (uint(base.I64_extend_i32_u(O)) % 64))
	P = K
	goto o
T:
	O = L
	goto U
p:
	aa = Z | int64(-9223372036854775807-1)
	goto q
P:
	ab = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
t:
	ac = math.Float64frombits(uint64(0xfff0000000000000))
	goto u
r:
	ad = math.Float64frombits(uint64(0x8000000000000000))
	goto s
}
func Fn23027(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, I, b, J, f, K, L, N, O, P, j, Q, k, l, n, R int32
	var S, T, o, p, q, d, e, U, g, r, s, t, V, W, X, c int32
	var Y, Z, u, aa, v, ab, w, x, y, z, A, B, ac, ad, ae int32
	var C, D, h, i, E, F, G int64
	_, _ = H, O
	H = 0
	C = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 93738
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	f = Fn22929(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93739
	L = Fn22929(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93740
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 65047279697920
	j = Fn22929(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	if f&2 == k {
		q = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93741
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 65047279697920
	n = Fn22929(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	o = base.I32_div_s(n, int32(2))
	if n&1 != 0 {
		goto e
	}
	p = o
f:
	q = p
d:
	D = C
	h = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93742
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93743
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93744
	if d < 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U <= d {
		goto c
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32((e+13)&-2+d<<1))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 93745
	if uint32(g) < 92 {
		goto h
	}
	r = -34
i:
	if 33 < uint32(g) {
		goto j
	}
	s = -32
k:
	t = g + s
	V = base.I32_div_s(t, int32(2))
	i = h*base.I64_extend_i32_s(V) + D
	if t&-2147483647 == 1 {
		D = i
		h = h * 46
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93746
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int32)(unsafe.Add(a, _consts[175]))
	c = Fn22908(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	u = *(*int32)(unsafe.Add(a, _consts[175]))
	if u == Z {
		goto l
	}
	base.MemoryFill(m, c, int32(0), u)
l:
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(83522576-aa) >> 3)
	E = 1
	F = int64(uint64(i) >> (uint(E) % 64))
	if i&E == 0 {
		goto m
	}
	G = F
n:
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(G)
	v = 1
	ab = f & v
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	w = base.I32_div_s(j, int32(2))
	if j&v != 0 {
		goto o
	}
	x = w
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	y = 2
	z = int32(uint32(f)>>(uint(y)%32)) & 3
	if z == y {
		goto q
	}
	A = 117
r:
	if z == 1 {
		goto s
	}
	B = A
t:
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(B)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	m.G0 = b + 48
	return c
a:
	return 0
e:
	p = S - o
	goto f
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
h:
	r = -33
	goto i
j:
	s = r
	goto k
m:
	G = F * 1800000
	goto n
o:
	x = 0 - w
	goto p
q:
	A = 115
	goto r
s:
	B = 119
	goto t
}
func Fn23684(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, b, u, v, k, l, c, g, h, w, x, d, y, z, A int32
	var e, B, C, D, E, f, F, G, H, I, i, J, K, L, n, N int32
	var O, P, o, j, Q, p, R, S, T, q, r, U, V, W, X int32
	_, _, _, _ = C, G, K, S
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if v == s {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = l1 + -43
	if 4 < uint32(l) {
		goto e
	}
	if int32(1)<<(uint(l)%32)&25 != 0 {
		c = k
		goto f
	}
e:
	c = k + -1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 24249
	if l2 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if g < 0 {
		goto g
	}
	if g == c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24250
	h = Fn22911(m, 82587408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24251
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24252
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24253
	A = *(*int32)(unsafe.Add(a, _consts[176]))
	e = Fn1572(m, d, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24255
	C = Fn1626(m, e, x)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24256
	E = *(*int32)(unsafe.Add(a, _consts[177]))
	f = Fn1572(m, e, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24257
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24258
	G = Fn1626(m, f, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24259
	I = *(*int32)(unsafe.Add(a, _consts[178]))
	i = Fn1572(m, f, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24261
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	K = Fn1626(m, i, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24262
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn1573(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24263
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn1605(m, h, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24264
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, h)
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
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if -1 < o {
		q = 24269
		r = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24265
	j = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = Fn2054(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24267
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if j == 0 {
		goto b
	}
	S = Fn3413(m, j, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	q = 24268
	r = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Fn23682(m, l0, l1, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l1 != 43 {
		goto c
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(V)
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c
	goto d
a:
	return
}
func Fn23784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, C, b, D, E, F, d, G, H, I, o, g, J, h, i, p int32
	var q, r, K, s, L, N, e, O, P, j, Q, R, S, k, T, c int32
	var U, t, V, l, u, W, X, v, Y, Z, w, aa, ab, x, ac, f int32
	var ad, ae, af, ag, ah, n, ai, aj, ak, al, am, an int32
	var ao, y, z, A int64
	_ = aj
	B = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 38516
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	E = Fn25510(m, 82575928)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = Fn22907(m, E, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	ao = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ao
	I = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = I - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	if o < 1 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = (d + 15) & -4
	i = J
	p = o
f:
	q = 4
	r = i + q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	s = p + -1
	if s != 0 {
		h = h + q
		i = r
		p = s
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38517
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	L = Fn25510(m, 82571160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = Fn22907(m, L, 3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	j = *(*int32)(unsafe.Add(a, _consts[181]))
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = base.I32_div_s(e-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	k = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38518
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	T = *(*int32)(unsafe.Add(a, _consts[182]))
	c = Fn23744(m, T, d, e, l2, 1, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38519
	if c == t {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38520
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V <= 0 {
		goto b
	}
	l = (c + 15) & -4
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38521
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	y = Fn23742(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X <= 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38523
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	z = Fn23742(m, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38524
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z <= 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38525
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	A = Fn23742(m, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 38526
	Fn23733(m, y, z, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38527
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38528
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	x = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac <= x {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 38530
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		n = x
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<3)+16))
	if uint32(af+-2549) < 2 {
		n = f
		goto d
	}
	ag = Fn25607(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = ag
d:
	Fn23734(m, n, y, z, A)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, _consts[0])) = ak
		al = *(*int32)(unsafe.Add(a, _consts[183]))
		m.G0 = b + 48
		return al
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
func Fn24268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, b, u, v, w, i, x, y, e, z, c, A, j, f, B int32
	var k, C, l, d, D, E, F, G, n, H, I, J, K, L, N, O int32
	var P, g, o, Q, R, p, S, T, U, V, W, X, q, Y, r, Z int32
	var h, aa, ab, ac, ad int32
	_, _, _, _ = s, O, Q, U
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39516
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if v&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39517
	i = 1
	x = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn24093(m, l2, i, i, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39518
	e = Fn24092(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39519
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39521
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A <= 1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39522
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	f = Fn24179(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39523
	k = Fn24216(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f <= k {
		q = c
		goto f
	}
	if 67108864 < f {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39524
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	d = Fn22911(m, 82569200)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39525
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39526
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39527
	F = Fn1708(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		g = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39528
	n = 0
	H = Fn1702(m, c, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 43 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39529
	J = Fn1702(m, c, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 45 {
		g = n
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39531
	L = Fn1702(m, c, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn1586(m, d, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 1
c:
	o = f - k
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39532
	Q = Fn1586(m, d, 48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = o + -1
	if p != 0 {
		o = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39534
	S = Fn1709(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn1847(m, d, c, g, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39535
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = Fn1573(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = W
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return q
a:
	return 0
j:
	Fn22925(m, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39536
	r = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Z = *(*int32)(unsafe.Add(a, _consts[187]))
	h = Fn24163(m, r, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39538
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn24357(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, z, A, B, C, i, j, D, c, E int32
	var F, G, d, H, e, I, k, J, K, l, L, f, N, n, O, P int32
	var Q, R, g, S, o, T, U, V, W, h, X, p, Y, q, Z, aa int32
	var r, s int64
	_ = J
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if l0 == t {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 738 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-2153) < 2 {
		goto f
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30447
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	i = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = Fn24180(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30448
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30449
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30450
	G = *(*int32)(unsafe.Add(a, _consts[189]))
	d = Fn1572(m, c, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30452
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30454
	if e == k {
		goto b
	}
	J = Fn1586(m, e, 39)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30455
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	l = Fn1573(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30456
	f = Fn24163(m, i, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30458
	if f == n {
		goto b
	}
	Fn22925(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return q
e:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30461
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if base.B2i32(W&-2 == 738) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30462
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	p = l0
h:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = Y
	goto c
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30459
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+16))
	if base.B2i32(uint32(R+-2153) < 2) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30460
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	o = l0
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	q = base.B2i32(T != 0)
	goto c
a:
	return 0
i:
	g = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30460
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	o = g
	goto j
g:
	h = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30462
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto b
	}
	p = h
	goto h
}
func Fn24559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, k, u, v, h, e, f, w, x, y, z, A, B int32
	var i, l, n, C, D, E, j, F, c, G, o, H, I, g, J, K int32
	var L, d, N, O, p, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var q int64
	_ = V
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171644073017349
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	k = 1
	u = *(*int32)(unsafe.Add(a, _consts[190]))
	Fn24093(m, l2, k, k, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39965
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h <= 0 {
		goto b
	}
	e = (l2 + 15) & -4
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39967
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-2657) {
		i = f
		l = h
		goto e
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = z
	l = B
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39968
	if l <= 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39970
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if i != 0 {
		goto f
	}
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
	Fn22930(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = Fn24449(m, i, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39971
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	j = Fn22911(m, 83684184)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	c = Fn22911(m, 83684440)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39973
	o = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	H = Fn25510(m, 82571160)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = Fn22907(m, H, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39974
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K <= 1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	p = 2048
	P = base.I32_div_s(g-O, p)
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32((g+15)&-4))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = base.I32_div_s(c-R, p)
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39976
	Fn24140(m, j, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39977
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn22925(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39968
	if h == 1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39970
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	goto c
g:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	X = *(*int32)(unsafe.Add(a, _consts[183]))
	m.G0 = b + 48
	return X
}
func Fn25017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, f, w, x, y, z, k, A, c, B, C, D, g int32
	var E, h, F, l, G, H, I, n, J, o, K, i, L, p, N, j int32
	var O, q, P, d, Q, R, e, S, T, U, V, W, r, X, Y, Z int32
	var aa int32
	var s int64
	_, _, _, _ = t, H, T, V
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 475332620582916
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	f = Fn1696(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110673
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+68))
	k = m.T0[z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110674
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110675
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110676
	D = *(*int32)(unsafe.Add(a, _consts[192]))
	g = Fn1572(m, c, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110678
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110680
	if h == l {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[193]))
	H = Fn1572(m, h, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110681
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	n = Fn1573(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110683
	if f == o {
		goto b
	}
	Fn1794(m, f, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 110684
	i = Fn22911(m, 82591976)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110685
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	p = Fn1583(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110686
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	j = Fn1944(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110688
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	q = Fn1942(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110689
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	d = Fn22911(m, 82569200)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110690
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110691
	e = Fn1572(m, d, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110692
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110693
	T = Fn1586(m, e, 32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110694
	V = Fn1572(m, e, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110695
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	r = Fn1573(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110696
	Fn1605(m, i, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 110697
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, i)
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
func Fn25434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, aa, b, j, w, ab, x, ac, y, z, k, l, ad, A, B, n int32
	var d, g, h, o, p, q, r, s, C, D, E, e, c, F, i, G int32
	var H, ae, af, I, ag, J, K, L, N, O, P, Q, R, f, S, T int32
	var U, t, V, W, X, Y, Z, ah, u int32
	v = 0
	aa = m.G0
	b = aa - 144
	m.G0 = b
	base.MemoryFill(m, b, v, int32(68))
	base.MemoryFill(m, l0, v, int32(1024))
	if l2 < 1 {
		goto d
	}
	j = l1
	w = l2
e:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = b + ab<<2
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + y
	z = w + -1
	if z != 0 {
		j = j + y
		w = z
		goto e
	}
d:
	k = b | 4
	l = 1
f:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if int32(1)<<(uint(l)%32) < ad {
		goto g
	}
	A = l + 1
	if A != 16 {
		k = k + 4
		l = A
		goto f
	}
	B = 4
	n = 0
	d = n
	g = n
	h = l0 + 1026
	o = 15
	p = 1
	q = n
h:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(h+100))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b+80|B+d))) = g
	r = *(*int32)(unsafe.Add(a, uint32(b|B+d)))
	s = r + g
	if r == 0 {
		goto a
	}
	if s+-1 < int32(1)<<(uint(p)%32) {
		goto a
	}
	Z = 68767682
i:
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = Z
	u = ah
b:
	m.G0 = b + 144
	return u
g:
	Z = 68767715
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+1120)) = 65536
	E = 1
	if l2 < E {
		u = E
		goto b
	}
	e = 0
j:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	if c == 0 {
		goto k
	}
	F = b + 80 + c<<2
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 1
	H = c << (uint(G) % 32)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0+1024+H))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0+1124+H))))
	I = i - ae + af
	*(*uint8)(unsafe.Add(a, uint32(l0+1156+I))) = uint8(c)
	*(*uint16)(unsafe.Add(a, uint32(l0+1444+I<<(uint(G)%32)))) = uint16(e)
	if 9 < uint32(c) {
		goto l
	}
	ag = c<<9 | e
	J = 8
	K = i<<(uint(J)%32) | int32(uint32(i&65280)>>(uint(J)%32))
	L = 4
	N = 3855
	O = int32(uint32(K)>>(uint(L)%32))&N | K&N<<(uint(L)%32)
	P = 2
	Q = 13107
	R = int32(uint32(O)>>(uint(P)%32))&Q | O&Q<<(uint(P)%32)
	f = 1
	S = 21845
	T = int32(uint32(int32(uint32(R)>>(uint(f)%32))&S|R&S<<(uint(f)%32)) >> (uint(16-c) % 32))
	U = f << (uint(c) % 32)
	t = l0 + T<<(uint(f)%32)
	V = T
m:
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ag)
	W = int32(int64(V) + int64(U))
	if uint32(W) < 512 {
		t = t + U<<(uint(f)%32)
		V = W
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(F))) = i + 1
k:
	X = 1
	Y = e + X
	if Y != l2 {
		e = Y
		goto j
	}
	u = X
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l0+d+1060))) = s << (uint(o) % 32)
	C = 1
	D = d + 4
	if D != 60 {
		d = D
		g = s << (uint(C) % 32)
		h = h + 2
		o = o + -1
		p = p + C
		q = r + q
		goto h
	}
	goto c
	goto c
}
