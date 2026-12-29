package p125

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p124"
	"math"
	"unsafe"
)

func Fn224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, b, p, q, r, s, t, u, v, w, x, g, y, h, z int32
	var i, A, j, B, k, C, d, D, l, E, F, G, H, I, n, J int32
	var K, L, c, N, O, e, P, Q, R, S, T int32
	f = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108098
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l1 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108099
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = Fn1708(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108100
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Fn2169(m, l1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108101
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = Fn2174(m, l1, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108102
	g = Fn1732(m, l1, 45)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108103
	h = Fn1706(m, l1, 0, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108104
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn2052(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108105
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn1703(m, l1, g+1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108106
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn2052(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k < i {
		goto b
	}
	d = i
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108107
	Fn240(m, l0, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = d + 1
	if l <= k {
		d = l
		goto g
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return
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
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108115
	e = Fn22911(m, 82591976)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn1605(m, e, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108117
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108111
	H = Fn1709(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = Fn1706(m, l1, 0, H+-1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	K = Fn2052(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108114
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N + 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108108
	E = Fn2052(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 108109
	Fn240(m, l0, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, k, v, l, h, w, d, c, n, x, o, g, y int32
	var z, i, A, B, p, C, e, D, E, F, q, G, H, I, f, J int32
	var j, K, L, N int32
	var r int64
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 729770778165252
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if k&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = k | 1
	Fn253(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	if l1 != l {
		goto f
	}
	j = l0
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return j
a:
	return 0
g:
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
f:
	if l0 == l {
		j = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169914
	h = Fn22911(m, 82502168)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169915
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169916
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169917
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto h
	}
	f = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169924
	Fn252(m, h, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = h
	goto d
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		f = c
		goto c
	}
	if n != 1 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != 0 {
		i = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169918
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169919
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y <= 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32((g+15)&-4)))
	i = z
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169920
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	A = Fn258(m, d, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169921
	p = Fn256(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 169922
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	e = Fn22911(m, 82502424)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E + F
	q = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = base.I32_div_s(e-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	f = e
	goto c
}
func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, b, u, k, v, f, w, l, g, e, c, x, y, z, d int32
	var A, n, h, B, C, D, o, E, F, p, G, q, r, H, I, i int32
	var J, j, K, L, N, O int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104165
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if k&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = k | 1
	Fn253(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104167
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	w = 0
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if f == w {
		goto b
	}
	g = f
	e = l
	c = l2
d:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+100))
	d = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104168
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if -1 < n {
		goto e
	}
	if c <= l2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104169
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn22911(m, 82503560)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104170
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn294(m, h, c-l2, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = h
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return p
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104174
	j = Fn22911(m, 82587408)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104175
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn1605(m, j, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104176
	Fn22925(m, j)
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
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto b
e:
	if n == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104173
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if e == 0 {
		goto b
	}
	r = Fn257(m, e, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104167
	if i != 0 {
		g = i
		e = r
		c = I + c
		goto d
	}
	goto i
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104171
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	if o&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = o | 1
	Fn277(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
j:
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	p = F
	goto g
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d, n, q, t, w, z, C, F, I, L, P, S, V, Y, ab, ae
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 483922555174912
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = c | 1
	Fn730(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112673
	h = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if h&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112674
	j = Fn514(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112675
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	n = Fn24794(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112676
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	q = Fn24794(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112677
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	t = Fn24794(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112678
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	w = Fn24794(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112679
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	z = Fn24794(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112680
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	C = Fn24794(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112681
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	F = Fn24794(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112682
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = Fn24794(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112683
	K = *(*int32)(unsafe.Add(a, _consts[22]))
	L = Fn24794(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112684
	O = *(*int32)(unsafe.Add(a, _consts[23]))
	P = Fn24794(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112685
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	S = Fn24794(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112686
	U = *(*int32)(unsafe.Add(a, _consts[25]))
	V = Fn24794(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112687
	X = *(*int32)(unsafe.Add(a, _consts[26]))
	Y = Fn24794(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112688
	aa = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = Fn24794(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 112689
	ad = *(*int32)(unsafe.Add(a, _consts[20]))
	ae = Fn24794(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 16
	return ag
a:
	return 0
}
func Fn1112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, b, u, v, w, i, x, j, y, k, z, A, l, e, B int32
	var c, C, D, E, F, n, G, o, f, H, I, p, g, J, d, K int32
	var L, N, O, q, P, r, h, Q, R, S int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 138295
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if v&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138296
	i = Fn24810(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138297
	j = Fn24913(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138298
	k = Fn24913(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138299
	Fn24914(m, l1, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138300
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138301
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	e = Fn24864(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138303
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = Fn24721(m, e, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if F&-2 == 5442 {
		o = c
		goto d
	}
	n = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138307
	f = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	Fn24730(m, f, k, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn24914(m, l2, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138309
	p = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	g = Fn24864(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138311
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn24721(m, g, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138313
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if O&-2 == 5442 {
		r = d
		goto e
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
	r = q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 138315
	h = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	Fn24730(m, h, j, l2)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return
	}
a:
	return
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
}
func Fn1147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, b, q, k, l, r, s, t, e, u, v, w, x, y, z int32
	var A, B, f, C, n, c, D, g, E, h, d, F, G, H, I, J int32
	var K, i, L, N, O, P, Q, j, R, S, T int32
	_, _, _ = o, A, P
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141155
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = *(*int32)(unsafe.Add(a, _consts[28]))
	if l&k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = l | 1
	Fn994(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141156
	s = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141157
	e = Fn22911(m, 83713752)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	v = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn24747(m, e, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141159
	x = Fn514(m, l0, l1, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141160
	z = *(*int32)(unsafe.Add(a, _consts[30]))
	A = Fn24794(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141161
	f = Fn24822(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	n = f
	c = 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if D <= c {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141163
	g = Fn24822(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	d = Fn24729(m, h, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141168
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto i
	}
	i = 0
c:
	Fn24861(m, l1, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141170
	N = Fn24857(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn776(m, l0, l1, base.B2i32(N == 0), 2147483647)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141161
	j = Fn24822(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j != 0 {
		n = j
		c = c + 1
		goto g
	}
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
a:
	return
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return
i:
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-5333) < 2 {
		i = d
		goto c
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
	goto c
}
func Fn1750(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var r, s, b, t, u, c, v, d, w, x, y, k, e, z, A, l int32
	var f, n, B, g, C, D, h, E, i, F, G, H, j, I, J, K int32
	var o, L, N, O, P int32
	var p, Q, R, q int64
	_ = w
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = p
	if l1 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50980
	Fn1749(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50982
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	v = Fn25564(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50983
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	w = Fn25563(m, R, 0, base.I32_wrap_i64(l1)+-1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50985
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == y {
		goto b
	}
	z = Fn22921(m, e, k, 0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 < z {
		q = l1
		goto d
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50987
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == l {
		goto b
	}
	n = Fn22924(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50989
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	Fn22923(m, g, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = base.I64_extend_i32_s(n - v)
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	m.G0 = b + 32
	return q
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50990
	h = Fn22911(m, 82571424)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50991
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn22911(m, 82569200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50992
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1584(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50993
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	j = Fn1572(m, i, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50995
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	J = Fn1751(m, j, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50996
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn1573(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50997
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1605(m, h, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50998
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, h)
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
}
func Fn2006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, s, b, t, g, u, v, w, c, x, h, y, i, z, j, A int32
	var k, B, d, C, D, E, e, F, l, G, H, n, I, J, K, o int32
	var L, N, O, P, p, q, Q int32
	var r int64
	f = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 6854767804421
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1597
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = Fn2005(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1598
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	v = Fn2005(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == v {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1599
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	c = Fn22911(m, 82573472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1600
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	h = Fn2005(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1601
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = Fn1583(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1602
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = Fn2005(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = Fn1583(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	d = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1605
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn1584(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1606
	E = *(*int32)(unsafe.Add(a, _consts[33]))
	e = Fn1572(m, d, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1608
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	l = Fn1572(m, e, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1610
	H = *(*int32)(unsafe.Add(a, _consts[34]))
	n = Fn1572(m, l, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	J = Fn1572(m, n, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1613
	o = Fn1573(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1614
	Fn1605(m, c, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1615
	Fn22925(m, c)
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
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.G0 = b + 48
	return base.B2i32(p < q) - base.B2i32(q < p)
}
func Fn2521(m *base.Module) {
	a := m.M
	var l, n, b, o, h, p, q, r, c, s, t, u, i, v, w, x int32
	var y, d, z, A, B, j, C, D, E, F, e, G, H, I, f, J int32
	var K, k, L, g, N, O, P, Q, R int32
	_, _ = q, Q
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3231
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	h = *(*int32)(unsafe.Add(a, _consts[35]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = h | 1
	Fn2560(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[37])) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3232
	c = Fn22911(m, 82605824)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3233
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	t = Fn25510(m, 82575928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = Fn22907(m, t, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3234
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn2513(m, c, w, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3235
	d = Fn22911(m, 82606080)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3236
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = Fn25510(m, 82575928)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = Fn22907(m, A, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	D = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn2513(m, d, D, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3238
	e = Fn22911(m, 82606336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3239
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	H = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn2561(m, e, H, 1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3240
	f = Fn22911(m, 82606336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3241
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	K = *(*int32)(unsafe.Add(a, _consts[44]))
	k = 0
	Fn2561(m, f, K, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3242
	g = Fn22911(m, 82606336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3243
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	O = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn2561(m, g, O, 0, 1)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = 0
		*(*int32)(unsafe.Add(a, _consts[47])) = g
		R = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn2635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, o, b, p, q, r, g, s, t, u, v, w, h, x, e, d int32
	var i, y, z, A, B, C, D, c, E, F, j, G, k, H, I, l int32
	var n, J, K, L, N, O, P, Q, R, S, T int32
	_, _, _, _, _ = v, A, C, L, Q
	f = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151622
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if l3 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151623
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	q = Fn1708(m, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151624
	g = 0
	s = Fn1702(m, l3, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != l2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151625
	if l1 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151626
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	v = Fn1586(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151627
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = Fn1730(m, l3, l2, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h < 0 {
		l = g
		goto g
	}
	e = 0
	d = h
h:
	if d <= e {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151633
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i < 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151634
	y = Fn1846(m, l1, i+-1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == l2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151635
	A = Fn1586(m, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151636
	C = Fn1847(m, l1, l3, e, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	c = d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151637
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	E = Fn1702(m, l3, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == l2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151627
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = Fn1730(m, l3, l2, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if -1 < j {
		e = c
		d = j
		goto h
	}
	l = c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151628
	if l1 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n < 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151629
	J = Fn1846(m, l1, n+-1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == l2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151630
	L = Fn1586(m, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151632
	O = Fn1709(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn1847(m, l1, l3, l, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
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
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151638
	k = c + 1
	H = Fn1709(m, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k < H {
		c = k
		goto j
	}
	goto c
	goto c
}
func Fn3199(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, j, g, q, r, k, d, s, t, u, e, v, w int32
	var x, y, z, A, B, C, D, h, f, E, F, G, i, H, c, I int32
	var l, J, K, L, N, O, P, Q, R, S, T int32
	_, _, _, _, _ = w, z, J, L, O
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 237515986436100
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	g = Fn1583(m, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if k == 32 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55302
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55303
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55304
	u = *(*int32)(unsafe.Add(a, _consts[49]))
	e = Fn1572(m, d, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55305
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55306
	w = Fn1586(m, e, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55307
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	z = Fn1572(m, e, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55308
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	B = Fn1573(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55309
	f = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55310
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55311
	G = *(*int32)(unsafe.Add(a, _consts[51]))
	i = Fn1572(m, f, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55313
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	c = Fn1572(m, i, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55314
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55315
	J = Fn1586(m, c, 44)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55316
	L = Fn1626(m, c, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55317
	O = Fn1572(m, c, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 55318
	Q = Fn1573(m, f)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 32
		return Q
	}
a:
	return 0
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
c:
	D = *(*int32)(unsafe.Add(a, _consts[48]))
	h = D
	goto d
}
func Fn3256(m *base.Module) {
	a := m.M
	var k, l, b, n, d, o, p, j, q, r, s, e, t, u, v, w int32
	var x, y, f, z, A, B, C, D, E, g, F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, S, T, i, U, V, W, X, Y, Z int32
	var h, aa, ab, ac, ad int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52506
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn22911(m, 82638800)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52507
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[53])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52508
	e = Fn22911(m, 82638800)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52509
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[54]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[55])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52510
	f = Fn22911(m, 82638800)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[56]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = base.I32_div_s(f-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[57])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52512
	g = Fn22911(m, 82638800)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52513
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[58]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[59])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52514
	c = Fn22911(m, 82638800)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52515
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[61])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52516
	S = Fn25510(m, 82638800)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = Fn22907(m, S, 5)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[53]))
		X = *(*int32)(unsafe.Add(a, _consts[6]))
		Y = *(*int32)(unsafe.Add(a, _consts[7]))
		Z = base.I32_div_s(i-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(V)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = W
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[62])) = i
		aa = *(*int32)(unsafe.Add(a, _consts[55]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
		ab = *(*int32)(unsafe.Add(a, _consts[57]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
		ac = *(*int32)(unsafe.Add(a, _consts[59]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = ad
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn3664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, d, c, e, f, g, h, i, j, o, p, q, r, s int32
	var t, u, k, v int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18957985644545
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 <= e {
		k = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4415
	f = base.I32_div_s(l1*3, int32(2))
	g = 1
	h = e<<(uint(g)%32) | g
	if h < f {
		goto d
	}
	i = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4416
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	o = Fn3639(m, j, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = u
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return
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
d:
	i = f
	goto e
a:
	return
}
func Fn3896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, y, z, o, A, B, p, i, C, q, r, j, D int32
	var k, l, d, c, n, f, E, F, g, G, e, H, s, I, J, K int32
	var L, N, O, P, Q, h, t, R, S, T, u, U, V int32
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	if l1 == v {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = y + z<<3
	A = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if A&-2 != 900 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9227
	B = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if B&-2 != 900 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9228
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	r = p
	j = l1
g:
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if r != D {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9229
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto d
	}
	l = 0
	d = k
	c = l
	n = l
	f = l
h:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E <= c {
		u = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9230
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F <= c {
		goto a
	}
	g = (d+15)&-4 + f
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9231
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9232
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H <= c {
		goto a
	}
	s = (e+15)&-4 + f
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9233
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J <= c {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if I|G == K {
		h = d
		t = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9234
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L <= c {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9235
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O <= c {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P | N
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = Q
	t = 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9229
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		d = h
		c = c + 1
		n = t
		f = f + 4
		goto h
	}
d:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22930(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return u
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9236
	S = Fn3482(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	u = S
	goto e
f:
	i = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9228
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if i == 0 {
		goto d
	}
	r = q
	j = i
	goto g
b:
	return 0
}
func Fn4702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, w, b, x, y, z, A, B, C, f, j, g, h, c, D, k int32
	var E, l, F, i, G, H, I, n, o, p, J, K, L, q, d, e int32
	var N, O, P, r, Q, s, t, R, S, T, U, V, W, X, Y, u int32
	var Z, aa int32
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 36554
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	if l3 == v {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36555
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	z = Fn4900(m, l3, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36556
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4898(m, l3, B, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36557
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if j < 1 {
		goto c
	}
	g = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36559
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	c = Fn3618(m, h, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36562
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	l = E << 3
	F = *(*int32)(unsafe.Add(a, uint32(k+l)+16))
	if 4294967141 < uint32(F+-1125) {
		n = c
		o = k
		p = l
		goto g
	}
	i = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	n = i
	o = I
	p = H << 3
g:
	J = *(*int32)(unsafe.Add(a, uint32(o+p)+116))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, l1, l2, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 <= K {
		goto d
	}
	q = g + 1
	if j == q {
		goto c
	}
	g = q
	goto f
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
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36567
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4898(m, l3, X, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = -1
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36564
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if 4294967293 < uint32(P+-983) {
		s = d
		goto h
	}
	r = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	s = r
h:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 36566
	if e == t {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+32))
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+116))
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, R, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = V
	goto e
	goto d
}
func Fn6107(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, f, n, o, p, g, q, r, s, c, t, u, v int32
	var w, x, y, z, d, e, A, B, C, h, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, i int32
	var Z, aa, ab int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 73360
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = f | 1
	Fn6155(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73361
	o = Fn25522(m, 82779032)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = Fn1569(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73362
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	r = Fn25510(m, 83183456)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn22907(m, r, 5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73363
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	u = Fn15630(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73364
	e = Fn22911(m, 83202184)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73365
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn15622(m, e, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	G = Fn15626(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73367
	N = Fn18068(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73368
	T = Fn15631(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73369
	i = Fn15228(m, g, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 73370
	Fn9042(m, l0, i)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ab
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6115(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, i, F, G, H, f, I, J int32
	var K, j, L, N, O, P, Q, R, S, T, U, k, V, W, X int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74327
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[65]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = g | 1
	Fn6166(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74328
	q = Fn25522(m, 82781080)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74329
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74330
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74331
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74332
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn15622(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74333
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn22911(m, 83202184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74334
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	J = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn15622(m, f, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74335
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	P = Fn15631(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74336
	k = Fn15228(m, h, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74337
	Fn9042(m, l0, k)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = X
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6121(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, i, F, G, H, f, I, J int32
	var K, j, L, N, O, P, Q, R, S, T, U, k, V, W, X int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74588
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[68]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = g | 1
	Fn6172(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74589
	q = Fn25522(m, 82782616)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74590
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74591
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74592
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn15622(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn22911(m, 83202184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74595
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	J = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn15622(m, f, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	P = Fn15631(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74597
	k = Fn15228(m, h, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74598
	Fn9042(m, l0, k)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = X
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6123(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, i, F, G, H, f, I, J int32
	var K, j, L, N, O, P, Q, R, S, T, U, k, V, W, X int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74661
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[70]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = g | 1
	Fn6174(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74662
	q = Fn25522(m, 82783128)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74663
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74664
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74665
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74666
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn15622(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74667
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn22911(m, 83202184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74668
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	J = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn15622(m, f, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74669
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	P = Fn15631(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	U = base.I32_div_s(c-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74670
	k = Fn15228(m, h, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74671
	Fn9042(m, l0, k)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = X
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, n, b, o, p, q, r, s, t, c, g, u, v, w, e, x int32
	var y, i, z, d, A, B, C, D, h, E, F, G, H, I, J, j int32
	var K, L, N, O, k, P, Q, R, S, T int32
	var l int64
	_, _ = C, G
	f = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 309564062826501
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if l1 == f {
		c = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 == 1454 {
		c = l1
		goto c
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72077
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn22911(m, 83442056)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	v = Fn25510(m, 82575928)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = Fn22907(m, v, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72079
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72080
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	y = *(*int32)(unsafe.Add(a, _consts[72]))
	i = Fn15667(m, l3, y, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72081
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72082
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	Fn1584(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72083
	C = Fn1586(m, d, 39)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72084
	h = Fn1572(m, d, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72086
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[73]))
	G = Fn1572(m, h, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72087
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	I = Fn1573(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	N = base.I32_div_s(e-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72088
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	Fn21184(m, g, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72090
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if c == k {
		goto b
	}
	Fn5778(m, c, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72092
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Q = Fn6074(m, c)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 48
		return Q
	}
a:
	return 0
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
func Fn7092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, h, i, w, j, k, x, c, y, d, z, A, B int32
	var e, C, f, D, E, F, l, G, n, o, p, g, H, I, J int32
	var q int64
	var r, s, K, L, N, O, P float64
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 896411214282757
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == t {
		goto a
	}
	i = Fn6611(m, h, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208714
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto a
	}
	k = Fn6611(m, j, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208715
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	c = Fn6611(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208717
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+228))
	e = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208719
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+152))
	l = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208720
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208721
	r = *(*float64)(unsafe.Add(a, uint32(l)+16))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if i == n {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208722
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208723
	if k == 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208724
	L = *(*float64)(unsafe.Add(a, uint32(k)+16))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if e == o {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)+24))
	O = *(*float64)(unsafe.Add(a, uint32(e)+16))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208727
	P = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	g = Fn22911(m, 83039216)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208728
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_add(base.F64_add(r, s), base.F64_mul(base.F64_sub(base.F64_sub(base.F64_sub(base.F64_sub(K, r), s), L), O), float64(0.5)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_sub(N, P)
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 48
	return g
a:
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
	return 0
}
func Fn7095(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, v, b, w, j, e, x, c, y, z, A, B, C, D, E, F int32
	var G, n, H, o, f, I, J, K, L, N, O, P, Q, p, R, q int32
	var g, S, T, U, V, W, h, X, Y int32
	var r, Z, k, d, i, s, t, u float64
	l = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 896325314936834
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == l {
		goto a
	}
	e = Fn7257(m, j, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	r = float64(0)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		k = r
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-5801) < 2 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if base.B2i32(uint32(D+-5799) < 2) == 0 {
		k = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208694
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-5799) < 2 {
		o = c
		goto g
	}
	n = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	o = n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208696
	f = *(*int32)(unsafe.Add(a, uint32(o)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+152))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208697
	h = L
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(h)+8))
	k = Z
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208703
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(e)+8))
	i = base.F64_add(k, base.F64_mul(d, float64(0.5)))
	if base.F64_ne(d, d) != 0 {
		t = d
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto c
	}
	u = i
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
	return u
a:
	Fn22909(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208699
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if uint32(Q+-5801) < 2 {
		q = c
		goto j
	}
	p = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	q = p
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208701
	g = *(*int32)(unsafe.Add(a, uint32(q)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+152))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208702
	h = V
	goto h
e:
	u = t
	goto i
c:
	if base.F64_ge(d, i) != 0 {
		goto k
	}
	s = i
l:
	t = s
	goto e
k:
	s = d
	goto l
}
func Fn7122(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, b, r, s, t, u, e, v, f, j, w, g, k, h, x int32
	var y, z, A, d, B, C, D, E, l, F, c, G, n, H, I, o int32
	var J, K, L, N, O, P, Q, R, S int32
	var p int64
	i = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 898945244987397
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209303
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+184))
	e = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209305
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	j = Fn6602(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209307
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if g == 0 {
		goto b
	}
	h = Fn6602(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209309
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+224))
	d = m.T0[A].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209311
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	l = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209312
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	c = Fn6906(m, j, k, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209313
	n = Fn7120(m, l0, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209314
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209315
	Fn6911(m, c, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209316
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = Fn7121(m, l0, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209317
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn6911(m, c, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209318
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+120))
	m.T0[P].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
	return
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
a:
	return
}
func Fn7133(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, c, v, w, x, y, j, z, A, B, f, d, C int32
	var D, E, e, F, k, G, l, g, h, H, I, J, n, o, p, K int32
	var q, L, N, O, P, Q, i, r, R, S, T, U, V int32
	_, _, _, _ = s, A, N, S
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 201932
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	c = Fn22911(m, 82648584)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201933
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3962(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201934
	x = Fn7134(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201935
	j = Fn7134(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201937
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto b
	}
	A = Fn3472(m, c, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201939
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	d = Fn3477(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201940
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201941
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(D < E) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201942
	e = Fn3478(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201945
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	l = G << 3
	g = *(*int32)(unsafe.Add(a, uint32(k+l)+16))
	if uint32(g+-7665) < 168 {
		goto c
	}
	if uint32(g+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(g+-5855) {
		n = e
		o = k
		p = l
		goto g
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
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	n = h
	o = J
	p = I << 3
g:
	K = *(*int32)(unsafe.Add(a, uint32(o+p)+224))
	q = m.T0[K].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201947
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if c == 0 {
		goto b
	}
	N = Fn3482(m, c, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201941
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P < Q {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201949
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	r = Fn7236(m, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 201951
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if c == 0 {
		goto b
	}
	S = Fn3482(m, c, r)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 32
		return c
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
}
func Fn7138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, w, b, x, e, f, y, g, c, z, A, B, h, C, D, i int32
	var j, E, k, d, F, q, G, r, l, n, H, I, J, s, t, u int32
	var K, v, L, N, O, P, o, Q, R, S, T int32
	p = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 868420912414722
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == p {
		goto b
	}
	f = Fn3491(m, e, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202197
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn3618(m, g, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202199
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto g
	}
	i = 0
c:
	j = Fn7139(m, l0, i, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202201
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	d = Fn3618(m, k, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202204
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	r = G << 3
	l = *(*int32)(unsafe.Add(a, uint32(q+r)+16))
	if uint32(l+-7665) < 168 {
		goto d
	}
	if uint32(l+-7835) < 4294965232 {
		goto d
	}
	if 1785 < uint32(l+-5855) {
		s = q
		t = d
		u = r
		goto h
	}
d:
	n = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	s = J
	t = n
	u = I << 3
h:
	K = *(*int32)(unsafe.Add(a, uint32(s+u)+232))
	v = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, t, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if j == 0 {
		goto b
	}
	N = Fn12026(m, j, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return N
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
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202207
	o = Fn22911(m, 82573472)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202208
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1610(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202209
	Fn22925(m, o)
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
g:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(h+-7665) < 168 {
		goto e
	}
	if uint32(h+-7835) < 4294965232 {
		goto e
	}
	if 1785 < uint32(h+-5855) {
		i = c
		goto c
	}
e:
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = C
	goto c
}
func Fn7142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, w, b, x, e, f, y, g, c, z, A, B, h, C, D, i int32
	var j, E, k, d, F, q, G, r, l, n, H, I, J, s, t, u int32
	var K, v, L, N, O, P, o, Q, R, S, T int32
	p = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 868352192937986
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == p {
		goto b
	}
	f = Fn3491(m, e, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202181
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn3618(m, g, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202183
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto g
	}
	i = 0
c:
	j = Fn7139(m, l0, i, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202185
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	d = Fn3618(m, k, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202188
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	r = G << 3
	l = *(*int32)(unsafe.Add(a, uint32(q+r)+16))
	if uint32(l+-7665) < 168 {
		goto d
	}
	if uint32(l+-7835) < 4294965232 {
		goto d
	}
	if 1785 < uint32(l+-5855) {
		s = q
		t = d
		u = r
		goto h
	}
d:
	n = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	s = J
	t = n
	u = I << 3
h:
	K = *(*int32)(unsafe.Add(a, uint32(s+u)+232))
	v = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, t, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202190
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if j == 0 {
		goto b
	}
	N = Fn12026(m, j, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return N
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
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202191
	o = Fn22911(m, 82573472)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202192
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1610(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202193
	Fn22925(m, o)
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
g:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(h+-7665) < 168 {
		goto e
	}
	if uint32(h+-7835) < 4294965232 {
		goto e
	}
	if 1785 < uint32(h+-5855) {
		i = c
		goto c
	}
e:
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = C
	goto c
}
func Fn7166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, s, t, u, e, v, j, w, k, x, f, l, y int32
	var g, n, h, z, A, B, C, d, D, E, F, G, o, H, c, I int32
	var J, K, L, N, O, P, Q, R, S int32
	var i int64
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 878793258434566
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204611
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+184))
	e = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204612
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn7167(m, l0, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204613
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	k = Fn7168(m, l0, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204615
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	l = Fn6602(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204617
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if g == 0 {
		goto b
	}
	h = Fn6602(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204619
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+224))
	d = m.T0[C].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204621
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	o = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204622
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	c = Fn6906(m, l, n, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204623
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204624
	Fn6911(m, c, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204625
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn6911(m, c, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 204626
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+120))
	m.T0[P].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
	return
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
a:
	return
}
func Fn7176(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, c, v, w, x, y, j, z, A, B, f, d, C int32
	var D, E, e, F, k, G, l, g, h, H, I, J, n, o, p, K int32
	var q, L, N, O, P, Q, i, r, R, S, T, U, V int32
	_, _, _, _ = s, A, N, S
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 202299
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	c = Fn22911(m, 82648584)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202300
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3962(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202301
	x = Fn7177(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202302
	j = Fn7177(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202304
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto b
	}
	A = Fn3472(m, c, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202306
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	d = Fn3477(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202308
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(D < E) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202309
	e = Fn3478(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	l = G << 3
	g = *(*int32)(unsafe.Add(a, uint32(k+l)+16))
	if uint32(g+-7665) < 168 {
		goto c
	}
	if uint32(g+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(g+-5855) {
		n = e
		o = k
		p = l
		goto g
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
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	n = h
	o = J
	p = I << 3
g:
	K = *(*int32)(unsafe.Add(a, uint32(o+p)+224))
	q = m.T0[K].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202314
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if c == 0 {
		goto b
	}
	N = Fn3482(m, c, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202308
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P < Q {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202316
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	r = Fn7236(m, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 202318
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if c == 0 {
		goto b
	}
	S = Fn3482(m, c, r)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 32
		return c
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
}
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var G, H, b, o, c, p, f, d, I, q, J, r, g, h, K, L int32
	var N, s, t, u, O, i, P, j, e, Q, v, R, w, k, l, S int32
	var T, U, x, y, z, V, n, W, A, X, B, Y int32
	var C, D, Z, aa, E, F float64
	_ = G
	G = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	C = float64(30)
	if l1 < 1 {
		B = o
		F = C
		goto e
	}
	D = C
	c = 0
f:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202531
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == p {
		goto a
	}
	d = Fn3618(m, f, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202534
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	r = J << 3
	g = *(*int32)(unsafe.Add(a, uint32(q+r)+16))
	if uint32(g+-7665) < 168 {
		goto c
	}
	if uint32(g+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(g+-5855) {
		s = d
		t = q
		u = r
		goto g
	}
c:
	h = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	s = h
	t = N
	u = L << 3
g:
	O = *(*int32)(unsafe.Add(a, uint32(t+u)+228))
	i = m.T0[O].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202536
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	e = Fn3618(m, j, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202539
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	w = R << 3
	k = *(*int32)(unsafe.Add(a, uint32(v+w)+16))
	if uint32(k+-7665) < 168 {
		goto d
	}
	if uint32(k+-7835) < 4294965232 {
		goto d
	}
	if 1785 < uint32(k+-5855) {
		x = e
		y = v
		z = w
		goto h
	}
d:
	l = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	x = l
	y = U
	z = T << 3
h:
	V = *(*int32)(unsafe.Add(a, uint32(y+z)+228))
	n = m.T0[V].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202540
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if i == 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202541
	if n == 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(n)+16))
	E = base.F64_add(D, base.F64_add(base.F64_add(Z, aa), float64(20)))
	A = c + 1
	if l1 != A {
		D = E
		c = A
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = X
	F = E
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return F
a:
	Fn22909(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
}
func Fn7958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, b, o, p, q, r, s, t, i, c, u, v, w, g, x int32
	var y, z, A, B, C, h, D, E, d, F, G, H, I, j, J, k int32
	var K, L, N, l, O, P, Q, e, R, S int32
	_, _ = H, L
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99054
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l0 == f {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, _consts[74]))
	if p != q {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r == 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99056
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99057
	s = Fn3474(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99059
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	c = Fn3477(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99060
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99061
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(v < w) == 0 {
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99062
	g = Fn3478(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99063
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto f
	}
	h = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99064
	D = Fn3475(m, l1, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99065
	d = Fn22911(m, 82569200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99066
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99067
	H = Fn1586(m, d, 34)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99068
	j = Fn1572(m, d, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99070
	if j == k {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[75]))
	L = Fn1572(m, j, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99071
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	l = Fn1573(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99072
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	P = Fn8458(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return e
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
a:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-1) < 2 {
		h = g
		goto d
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
	goto d
}
func Fn8038(m *base.Module) {
	a := m.M
	var k, l, b, n, d, o, p, j, q, r, s, e, t, u, v, w int32
	var x, y, f, z, A, B, C, D, E, g, F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, S, T, i, U, V, W, X, Y, Z int32
	var h, aa, ab, ac, ad int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103274
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn22911(m, 82849656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[77])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103276
	e = Fn22911(m, 82849656)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103277
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[78]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[79])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103278
	f = Fn22911(m, 82849656)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103279
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[80]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = base.I32_div_s(f-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[81])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103280
	g = Fn22911(m, 82849656)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[82]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[83])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103282
	c = Fn22911(m, 82849656)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*int32)(unsafe.Add(a, _consts[84]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[85])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103284
	S = Fn25510(m, 82849656)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = Fn22907(m, S, 5)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[77]))
		X = *(*int32)(unsafe.Add(a, _consts[6]))
		Y = *(*int32)(unsafe.Add(a, _consts[7]))
		Z = base.I32_div_s(i-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(V)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = W
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[86])) = i
		aa = *(*int32)(unsafe.Add(a, _consts[79]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
		ab = *(*int32)(unsafe.Add(a, _consts[81]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
		ac = *(*int32)(unsafe.Add(a, _consts[83]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = ad
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, t, b, u, v, w, x, y, z, c, h, A, i, f, B, g int32
	var C, d, D, E, F, j, G, H, k, l, n, I, o, p, J, K int32
	var L, N, O, q, P, Q, R, r, S, T int32
	var s int64
	_ = H
	e = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 359402863329285
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if l1 == e {
		c = e
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-1429) < 50 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83682
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	h = Fn21034(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83683
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = 1
	f = Fn20803(m, l2, i, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83685
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	g = Fn20804(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83687
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	d = Fn20805(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83688
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83689
	E = Fn12493(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83690
	j = Fn12478(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83691
	H = 0
	k = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	n = Fn5794(m, h, j, l, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83692
	if c == o {
		goto b
	}
	p = 0
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 83693
	N = Fn8460(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = N
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 48
	return r
a:
	return 0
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
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 83694
	P = *(*int32)(unsafe.Add(a, _consts[89]))
	Q = Fn8458(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = Q
	goto e
}
func Fn8781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, t, b, u, v, w, x, y, z, c, i, A, j, f, B, g int32
	var C, h, D, d, E, F, G, k, H, I, l, n, o, J, p, K int32
	var L, N, q, O, P, Q, r, R, S int32
	var s int64
	_ = I
	e = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 359553187184645
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if l1 == e {
		c = e
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-1429) < 50 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83716
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83717
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	i = Fn21034(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83718
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	j = 1
	f = Fn20803(m, l2, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83720
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	g = Fn21010(m, f, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83722
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	h = Fn20804(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83724
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	d = Fn20805(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83725
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83726
	F = Fn12493(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83727
	k = Fn12478(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83728
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	o = Fn5794(m, i, k, n, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83730
	if c == p {
		goto b
	}
	Fn5770(m, c, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 83731
	L = Fn8460(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = L
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
	return r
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
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 83732
	O = *(*int32)(unsafe.Add(a, _consts[91]))
	P = Fn8458(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = P
	goto e
}
func Fn8800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, e, q, r, s, t int32
	var u, v, w, d, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, f, R, S, T, U, V, W, X int32
	_, _, _, _, _, _, _, _, _ = g, n, r, u, z, B, H, O, S
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65762
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65763
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65764
	l = *(*int32)(unsafe.Add(a, _consts[92]))
	n = Fn1723(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65765
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65766
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	e = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65767
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = Fn1723(m, c, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65769
	w = *(*int32)(unsafe.Add(a, _consts[95]))
	d = Fn15667(m, l2, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65770
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	y = *(*int32)(unsafe.Add(a, _consts[96]))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65771
	B = Fn1723(m, c, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65772
	D = *(*int32)(unsafe.Add(a, _consts[97]))
	E = Fn15667(m, l2, D, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65773
	G = *(*int32)(unsafe.Add(a, _consts[98]))
	H = Fn1723(m, c, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65774
	J = *(*int32)(unsafe.Add(a, _consts[99]))
	K = Fn15667(m, l2, J, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65775
	N = *(*int32)(unsafe.Add(a, _consts[100]))
	O = Fn1723(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65776
	Q = *(*int32)(unsafe.Add(a, _consts[99]))
	f = Fn15667(m, l2, Q, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65777
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	S = Fn1723(m, c, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65778
	U = Fn1573(m, c)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		W = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = W
		m.G0 = b + 32
		return U
	}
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
}
func Fn9238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, b, r, e, f, s, g, t, j, h, u, c, v, k, l int32
	var w, x, y, z, A, B, i, C, D, E, F, G, n, o, H, I int32
	var J, K, L, N, O, P, p, Q, R int32
	_, _, _, _ = D, F, H, K
	d = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82800
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82801
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = Fn20799(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82803
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn19197(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82804
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82806
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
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
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82807
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82809
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	l = Fn9227(m, b, h, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82810
	Fn1721(m, c, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82811
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	y = Fn20800(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82812
	A = Fn20800(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A + -2
	if i < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82813
	C = *(*int32)(unsafe.Add(a, _consts[101]))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82814
	F = Fn1626(m, c, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82815
	if i == 1 {
		goto e
	}
	n = 40884
f:
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	H = Fn1723(m, c, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82816
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	K = Fn1723(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82817
	N = Fn1573(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = N
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return p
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
a:
	return 0
d:
	P = *(*int32)(unsafe.Add(a, _consts[104]))
	p = P
	goto g
e:
	n = 40880
	goto f
}
func Fn9256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, b, r, e, f, s, g, t, j, h, u, c, v, k, l int32
	var w, x, y, z, A, B, i, C, D, E, F, G, n, o, H, I int32
	var J, K, L, N, O, P, p, Q, R int32
	_, _, _, _ = D, F, H, K
	d = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82684
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82685
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = Fn20799(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82687
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn19197(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82688
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82690
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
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
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82691
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82693
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	l = Fn9251(m, b, h, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82694
	Fn1721(m, c, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82695
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	y = Fn20800(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82696
	A = Fn20800(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A + -2
	if i < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82697
	C = *(*int32)(unsafe.Add(a, _consts[101]))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82698
	F = Fn1626(m, c, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82699
	if i == 1 {
		goto e
	}
	n = 40884
f:
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	H = Fn1723(m, c, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82700
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	K = Fn1723(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82701
	N = Fn1573(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = N
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return p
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
a:
	return 0
d:
	P = *(*int32)(unsafe.Add(a, _consts[104]))
	p = P
	goto g
e:
	n = 40880
	goto f
}
func Fn9257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, t, b, u, v, w, x, y, z, c, f, g, A, h, B, k int32
	var l, C, n, i, D, j, E, d, F, o, G, p, q, H, r, I int32
	var J, K, L, N int32
	var s int64
	e = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 355202385313797
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if l1 == e {
		c = e
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if x&-2 == 1436 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82703
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82704
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	g = Fn20799(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82706
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	h = Fn19197(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82709
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if f == 0 {
		goto b
	}
	l = Fn15613(m, f, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82710
	n = 1
	i = Fn20803(m, l2, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82712
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	j = Fn20804(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82714
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	d = Fn21010(m, j, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82715
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82716
	o = Fn20805(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82717
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn21034(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82718
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82719
	r = Fn16620(m, c, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82721
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if p == 0 {
		goto b
	}
	J = Fn9252(m, b, q, c, l, r)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 48
		return J
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, b, r, e, f, s, g, t, j, h, u, c, v, k, l int32
	var w, x, y, z, A, B, i, C, D, E, F, G, n, o, H, I int32
	var J, K, L, N, O, P, p, Q, R int32
	_, _, _, _ = D, F, H, K
	d = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82762
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82763
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = Fn20799(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82765
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn19197(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82766
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82768
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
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
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82769
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82771
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	l = Fn9271(m, b, h, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82772
	Fn1721(m, c, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82773
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	y = Fn20800(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82774
	A = Fn20800(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A + -2
	if i < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82775
	C = *(*int32)(unsafe.Add(a, _consts[101]))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82776
	F = Fn1626(m, c, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82777
	if i == 1 {
		goto e
	}
	n = 40884
f:
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	H = Fn1723(m, c, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82778
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	K = Fn1723(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82779
	N = Fn1573(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = N
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return p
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
a:
	return 0
d:
	P = *(*int32)(unsafe.Add(a, _consts[104]))
	p = P
	goto g
e:
	n = 40880
	goto f
}
func Fn9306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, b, r, e, f, s, g, t, j, h, u, c, v, k, l int32
	var w, x, y, z, A, B, i, C, D, E, F, G, n, o, H, I int32
	var J, K, L, N, O, P, p, Q, R int32
	_, _, _, _ = D, F, H, K
	d = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82723
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82724
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = Fn20799(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82726
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn19197(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82727
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82729
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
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
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82730
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82732
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	l = Fn9295(m, b, h, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82733
	Fn1721(m, c, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82734
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	y = Fn20800(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82735
	A = Fn20800(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = A + -2
	if i < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82736
	C = *(*int32)(unsafe.Add(a, _consts[101]))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82737
	F = Fn1626(m, c, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82738
	if i == 1 {
		goto e
	}
	n = 40884
f:
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	H = Fn1723(m, c, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82739
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	K = Fn1723(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 82740
	N = Fn1573(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = N
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return p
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
a:
	return 0
d:
	P = *(*int32)(unsafe.Add(a, _consts[104]))
	p = P
	goto g
e:
	n = 40880
	goto f
}
func Fn9307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, t, b, u, v, w, x, y, z, c, f, g, A, h, B, k int32
	var l, C, n, i, D, j, E, d, F, o, G, p, q, H, r, I int32
	var J, K, L, N int32
	var s int64
	e = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 355369889038341
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if l1 == e {
		c = e
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if x&-2 == 1436 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82742
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82743
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	g = Fn20799(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	h = Fn19197(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82748
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if f == 0 {
		goto b
	}
	l = Fn15613(m, f, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82749
	n = 1
	i = Fn20803(m, l2, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82751
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	j = Fn21010(m, i, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82753
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	d = Fn20804(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82754
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82755
	o = Fn20805(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82756
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn21034(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82757
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82758
	r = Fn16620(m, c, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82760
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if p == 0 {
		goto b
	}
	J = Fn9297(m, b, q, c, l, r)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 48
		return J
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, o, p, b, q, j, r, s, t, u, v, w, x, e, y, c int32
	var z, A, k, B, C, D, E, F, G, H, d, I, J, l, K, n int32
	var L, N, O, P, Q, R, g, S, T int32
	var h, U, V, W, i, X float64
	_ = o
	f = l2
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 170473
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<(uint(j)%32))+104))
	h = m.T0[t].(func(*base.Module, int32) float64)(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if l3 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170474
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+152))
	e = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170475
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 83113448)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170476
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	U = Fn9486(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170477
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170478
	V = *(*float64)(unsafe.Add(a, uint32(e)+16))
	k = Fn13747(m, l1, h, float64(6), base.F64_mul(V, float64(0.5)), float64(4))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170479
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	W = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 170480
	i = float64(0)
	G = Fn13747(m, c, i, i, base.F64_mul(W, float64(0.5)), i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return g
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170485
	Q = Fn13745(m, l1, h, float64(0))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170481
	d = Fn22911(m, 83113448)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170482
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	X = Fn9486(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170483
	l = Fn13745(m, l1, h, float64(4))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 170484
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	P = base.I32_div_s(d-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	g = d
	goto b
}
func Fn9583(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var o, z, b, A, i, d, B, C, D, e, E, j, p, f, F, q int32
	var k, g, G, r, H, I, J, l, K, L, N, O, n, P, s, Q int32
	var R, S, T int32
	var t, U, c, h, u, v, w, x, y float64
	o = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 803128819580932
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == o {
		goto a
	}
	d = Fn11937(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186994
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186995
	C = Fn11938(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto e
	}
	y = float64(0)
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return y
a:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
e:
	t = float64(0)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186996
	e = Fn11939(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186997
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186999
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if j == 0 {
		goto a
	}
	f = Fn9571(m, j, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187001
	if k == 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	g = Fn9570(m, k, q, U)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187003
	if f == r {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+152))
	l = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187005
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+152))
	n = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187006
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 187007
	c = *(*float64)(unsafe.Add(a, uint32(l)+16))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if n == s {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(n)+16))
	if base.F64_ne(c, c) != 0 {
		v = c
		goto d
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
	w = h
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 186995
	x = base.F64_add(t, w)
	Q = Fn11938(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		t = x
		goto g
	}
	y = x
	goto f
d:
	w = v
	goto h
c:
	if base.F64_ge(c, h) != 0 {
		goto i
	}
	u = h
j:
	v = u
	goto d
i:
	u = c
	goto j
}
func Fn9586(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var L, N, d, O, k, P, Q, R, l, n, S, g, T, U, h, V int32
	var i, o, W, X, a, x, e, y, z, A, p, q, r, B, Y, Z int32
	var s, j, aa, ab, b, C, f, D, E, F, t, u, v, G, ac, ad int32
	var w, ae, af, ag, ah, ai int32
	var H int64
	var aj, ak, I, al, J, K float64
	_ = L
	L = 0
	N = m.G0
	d = N - 32
	m.G0 = d
	H = 0
	*(*int64)(unsafe.Add(c, uint32(d)+16)) = H
	*(*int64)(unsafe.Add(c, uint32(d)+24)) = H
	*(*int64)(unsafe.Add(c, uint32(d)+8)) = 763602235555844
	O = *(*int32)(unsafe.Add(c, _consts[0]))
	*(*int32)(unsafe.Add(c, _consts[0])) = d
	*(*int32)(unsafe.Add(c, uint32(d))) = O
	k = Fn22911(m, 83101624)
	c = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177791
	*(*int32)(unsafe.Add(c, uint32(d)+16)) = k
	aj = Fn9587(m, l0, l1)
	c = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177792
	ak = Fn9588(m, l0, l1)
	c = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177794
	l = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = l
	if l == 0 {
		goto b
	}
	n = Fn4071(m, l)
	c = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177796
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = n
	if n == 0 {
		goto b
	}
	g = Fn4085(m, n)
	c = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177797
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177798
	U = *(*int32)(unsafe.Add(c, uint32(g)+20))
	if U != 0 {
		goto e
	}
	K = float64(0)
f:
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177805
	*(*int32)(unsafe.Add(c, uint32(d)+20)) = 0
	Fn13485(m, k, base.F64_add(aj, ak), K)
	c = m.M
	ag = m.ExcPending
	if ag == 0 {
		ah = *(*int32)(unsafe.Add(c, uint32(d)))
		*(*int32)(unsafe.Add(c, _consts[0])) = ah
		m.G0 = d + 32
		return k
	}
a:
	return 0
b:
	Fn22909(m)
	c = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = float64(0)
g:
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177800
	h = Fn4097(m, g)
	c = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177801
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = h
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(h)+8))
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177802
	*(*int32)(unsafe.Add(c, uint32(d)+28)) = i
	o = 0
	if i == o {
		s = o
		goto c
	}
	W = *(*int32)(unsafe.Add(c, _consts[8]))
	X = *(*int32)(unsafe.Add(c, uint32(i)))
	a = *(*int32)(unsafe.Add(c, uint32(W+X<<3)+16))
	x = -28
	e = -2
	y = -4
	z = -42
	A = -12
	p = -14
	q = -22
	r = -10
	B = -20
	if base.B2i32(uint32(a+-1415) < 6894)&base.B2i32(uint32(a+-1432) < 4294967291)&(base.B2i32(uint32(a+-1462) < uint32(x))&base.B2i32(uint32(a+-1839) < 4294966921))&(base.B2i32(uint32(a+-1843) < uint32(e))&base.B2i32(uint32(a+-2051) < uint32(e)))&(base.B2i32(uint32(a+-2183) < 4294967166)&base.B2i32(uint32(a+-3705) < 4294965776))&(base.B2i32(uint32(a+-3769) < 4294967234)&base.B2i32(uint32(a+-4049) < 4294967018))&(base.B2i32(uint32(a+-4371) < 4294966976)&base.B2i32(uint32(a+-4381) < uint32(y)))&(base.B2i32(uint32(a+-4719) < 4294966960)&base.B2i32(uint32(a+-4865) < 4294967152))&(base.B2i32(uint32(a+-4875) < 4294967288)&base.B2i32(uint32(a+-5019) < 4294967154))&(base.B2i32(uint32(a+-5109) < 4294967208)&base.B2i32(uint32(a+-5607) < 4294966800))&(base.B2i32(uint32(a+-5703) < 4294967202)&base.B2i32(uint32(a+-5711) < uint32(e)))&base.B2i32(uint32(a&-9+-5717) < uint32(e))&(base.B2i32(uint32(a+-5771) < uint32(z))&base.B2i32(uint32(a+-6061) < 4294967090))&(base.B2i32(uint32(a+-6529) < 4294966832)&base.B2i32(uint32(a+-6763) < 4294967064))&(base.B2i32(uint32(a+-6819) < 4294967246)&base.B2i32(uint32(a+-6835) < uint32(A)))&(base.B2i32(uint32(a+-6857) < 4294967278)&base.B2i32(uint32(a+-6873) < uint32(p)))&(base.B2i32(uint32(a+-6901) < uint32(q))&base.B2i32(uint32(a+-6915) < uint32(r)))&(base.B2i32(uint32(a+-6925) < uint32(e))&base.B2i32(uint32(a+-6955) < uint32(x)))&(base.B2i32(uint32(a+-7069) < 4294967226)&base.B2i32(uint32(a+-7073) < uint32(e)))&(base.B2i32(uint32(a+-7191) < 4294967180)&base.B2i32(uint32(a+-7203) < uint32(r)))&(base.B2i32(uint32(a+-7221) < 4294967280)&base.B2i32(uint32(a+-7247) < 4294967272))&(base.B2i32(uint32(a+-7341) < 4294967204)&base.B2i32(uint32(a+-7363) < uint32(B)))&(base.B2i32(uint32(a+-7377) < uint32(A))&base.B2i32(uint32(a+-7391) < uint32(y)))&(base.B2i32(uint32(a+-7431) < 4294967258)&base.B2i32(uint32(a+-7447) < uint32(r)))&(base.B2i32(uint32(a+-7455) < 4294967290)&base.B2i32(uint32(a+-7483) < uint32(q)))&(base.B2i32(uint32(a+-7641) < 4294967140)&base.B2i32(uint32(a+-7707) < uint32(z)))&(base.B2i32(uint32(a+-7717) < uint32(e))&base.B2i32(uint32(a+-7741) < uint32(q)))&(base.B2i32(uint32(a+-7797) < uint32(B))&base.B2i32(uint32(a+-7813) < uint32(p)))&(base.B2i32(uint32(a+-7817) < uint32(e))&base.B2i32(uint32(a+-7833) < uint32(p)))&base.B2i32(uint32(a+-8307) < 4294966824) != 0 {
		s = i
		goto c
	}
	Y = Fn25607(m)
	c = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = Y
c:
	j = *(*int32)(unsafe.Add(c, uint32(h)+12))
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177804
	*(*int32)(unsafe.Add(c, uint32(d)+24)) = j
	if j == 0 {
		w = o
		goto d
	}
	aa = *(*int32)(unsafe.Add(c, _consts[8]))
	ab = *(*int32)(unsafe.Add(c, uint32(j)))
	b = *(*int32)(unsafe.Add(c, uint32(aa+ab<<3)+16))
	C = -28
	f = -2
	D = -4
	E = -42
	F = -12
	t = -14
	u = -22
	v = -10
	G = -20
	if base.B2i32(uint32(b+-1415) < 6894)&base.B2i32(uint32(b+-1432) < 4294967291)&(base.B2i32(uint32(b+-1462) < uint32(C))&base.B2i32(uint32(b+-1839) < 4294966921))&(base.B2i32(uint32(b+-1843) < uint32(f))&base.B2i32(uint32(b+-2051) < uint32(f)))&(base.B2i32(uint32(b+-2183) < 4294967166)&base.B2i32(uint32(b+-3705) < 4294965776))&(base.B2i32(uint32(b+-3769) < 4294967234)&base.B2i32(uint32(b+-4049) < 4294967018))&(base.B2i32(uint32(b+-4371) < 4294966976)&base.B2i32(uint32(b+-4381) < uint32(D)))&(base.B2i32(uint32(b+-4719) < 4294966960)&base.B2i32(uint32(b+-4865) < 4294967152))&(base.B2i32(uint32(b+-4875) < 4294967288)&base.B2i32(uint32(b+-5019) < 4294967154))&(base.B2i32(uint32(b+-5109) < 4294967208)&base.B2i32(uint32(b+-5607) < 4294966800))&(base.B2i32(uint32(b+-5703) < 4294967202)&base.B2i32(uint32(b+-5711) < uint32(f)))&base.B2i32(uint32(b&-9+-5717) < uint32(f))&(base.B2i32(uint32(b+-5771) < uint32(E))&base.B2i32(uint32(b+-6061) < 4294967090))&(base.B2i32(uint32(b+-6529) < 4294966832)&base.B2i32(uint32(b+-6763) < 4294967064))&(base.B2i32(uint32(b+-6819) < 4294967246)&base.B2i32(uint32(b+-6835) < uint32(F)))&(base.B2i32(uint32(b+-6857) < 4294967278)&base.B2i32(uint32(b+-6873) < uint32(t)))&(base.B2i32(uint32(b+-6901) < uint32(u))&base.B2i32(uint32(b+-6915) < uint32(v)))&(base.B2i32(uint32(b+-6925) < uint32(f))&base.B2i32(uint32(b+-6955) < uint32(C)))&(base.B2i32(uint32(b+-7069) < 4294967226)&base.B2i32(uint32(b+-7073) < uint32(f)))&(base.B2i32(uint32(b+-7191) < 4294967180)&base.B2i32(uint32(b+-7203) < uint32(v)))&(base.B2i32(uint32(b+-7221) < 4294967280)&base.B2i32(uint32(b+-7247) < 4294967272))&(base.B2i32(uint32(b+-7341) < 4294967204)&base.B2i32(uint32(b+-7363) < uint32(G)))&(base.B2i32(uint32(b+-7377) < uint32(F))&base.B2i32(uint32(b+-7391) < uint32(D)))&(base.B2i32(uint32(b+-7431) < 4294967258)&base.B2i32(uint32(b+-7447) < uint32(v)))&(base.B2i32(uint32(b+-7455) < 4294967290)&base.B2i32(uint32(b+-7483) < uint32(u)))&(base.B2i32(uint32(b+-7641) < 4294967140)&base.B2i32(uint32(b+-7707) < uint32(E)))&(base.B2i32(uint32(b+-7717) < uint32(f))&base.B2i32(uint32(b+-7741) < uint32(u)))&(base.B2i32(uint32(b+-7797) < uint32(G))&base.B2i32(uint32(b+-7813) < uint32(t)))&(base.B2i32(uint32(b+-7817) < uint32(f))&base.B2i32(uint32(b+-7833) < uint32(t)))&base.B2i32(uint32(b+-8307) < 4294966824) != 0 {
		w = j
		goto d
	}
	ac = Fn25607(m)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = ac
d:
	al = Fn9589(m, d, l1, s, w)
	c = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 177798
	J = base.F64_add(I, al)
	af = *(*int32)(unsafe.Add(c, uint32(g)+20))
	if af != 0 {
		I = J
		goto g
	}
	K = J
	goto f
}
func Fn9639(m *base.Module) {
	a := m.M
	var k, l, b, n, d, o, p, j, q, r, s, e, t, u, v, w int32
	var x, y, f, z, A, B, C, D, E, g, F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, S, T, i, U, V, W, X, Y, Z int32
	var h, aa, ab, ac, ad int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108082
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn22911(m, 82921480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108083
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[105])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108084
	e = Fn22911(m, 82921480)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108085
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[106]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[107])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108086
	f = Fn22911(m, 82921480)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108087
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[108]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = base.I32_div_s(f-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[109])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108088
	g = Fn22911(m, 82921480)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108089
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[111])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 108090
	c = Fn22911(m, 82921480)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108091
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*int32)(unsafe.Add(a, _consts[112]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[113])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108092
	S = Fn25510(m, 82921480)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = Fn22907(m, S, 5)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[105]))
		X = *(*int32)(unsafe.Add(a, _consts[6]))
		Y = *(*int32)(unsafe.Add(a, _consts[7]))
		Z = base.I32_div_s(i-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(V)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = W
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[114])) = i
		aa = *(*int32)(unsafe.Add(a, _consts[107]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
		ab = *(*int32)(unsafe.Add(a, _consts[109]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
		ac = *(*int32)(unsafe.Add(a, _consts[111]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = ad
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10787(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, c, f, e, q, r, s, t, g, u, v, w, h int32
	var x, y, z, i, A, B, C, D, E, F, j, G, H, I, k, J int32
	var K, L, l, d, N, O, P int32
	_ = B
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124335
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if l0 == n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124336
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124337
	f = 89368772
	e = Fn1741(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 3382 < e {
		goto d
	}
	if e == 3201 {
		goto e
	}
	if e == 3246 {
		goto f
	}
	if e != 3276 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124340
	r = *(*int32)(unsafe.Add(a, _consts[115]))
	s = Fn1714(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	g = 58564
h:
	d = 89310208 + g
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	m.G0 = b + 32
	return O
c:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124343
	J = *(*int32)(unsafe.Add(a, _consts[116]))
	K = Fn1714(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	l = 58564
k:
	d = 89310208 + l
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124341
	G = *(*int32)(unsafe.Add(a, _consts[117]))
	H = Fn1714(m, c, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto m
	}
	k = 58564
n:
	d = 89310208 + k
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124339
	D = *(*int32)(unsafe.Add(a, _consts[118]))
	E = Fn1714(m, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto o
	}
	j = 58564
p:
	d = 89310208 + j
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124338
	A = *(*int32)(unsafe.Add(a, _consts[119]))
	B = Fn1714(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 89368772
	goto b
d:
	if 3650 < e {
		goto q
	}
	if e == 3383 {
		goto l
	}
	if e != 3428 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124342
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	v = Fn1714(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto r
	}
	h = 58564
s:
	d = 89310208 + h
	goto b
a:
	return 0
g:
	g = 58584
	goto h
q:
	if e == 3651 {
		goto i
	}
	if e != 3886 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124344
	x = *(*int32)(unsafe.Add(a, _consts[121]))
	y = Fn1714(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto t
	}
	i = 58564
u:
	d = 89310208 + i
	goto b
r:
	h = 58572
	goto s
t:
	i = 58580
	goto u
o:
	j = 58560
	goto p
m:
	k = 58568
	goto n
j:
	l = 58576
	goto k
}
func Fn10847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, n, b, o, g, d, p, q, r, s, c, t, u, v, w, x int32
	var y, z, A, B, e, C, D, E, F, i, G, j, f, k, H, I int32
	var J, K, l, L, N, O, P, Q, R, S, T, U int32
	var V float64
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 530123518377988
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == h {
		goto b
	}
	d = Fn10740(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123431
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+224))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 123432
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123433
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+108))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123434
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	e = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123436
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967293 < uint32(F+-6737) {
		j = e
		goto e
	}
	i = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
e:
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 123437
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123438
	V = *(*float64)(unsafe.Add(a, uint32(f)+16))
	k = Fn12062(m, V)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123439
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123440
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+192))
	l = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l1, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123441
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn10851(m, f, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 123433
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+108))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto d
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return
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
	return
}
func Fn11078(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, e, u, j, v, k, w, f, x, l, y int32
	var n, z, A, B, g, C, h, D, c, E, F, G, i, H, I, J int32
	var o, K, L, N, O int32
	var p int64
	_ = I
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 456782656831492
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if l0 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106354
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	d = Fn1732(m, l0, 58)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106355
	e = Fn1706(m, l0, 0, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106357
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	j = Fn2179(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106358
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn21098(m, j, -1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106359
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn1703(m, l0, d+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106361
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	l = Fn2179(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106362
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	n = Fn21098(m, l, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 23 < uint32(k) {
		g = 0
		goto c
	}
	if 59 < uint32(n) {
		g = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 106363
	A = Fn2994(m, k, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return g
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106364
	h = Fn22911(m, 82573472)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106365
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106366
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106367
	G = *(*int32)(unsafe.Add(a, _consts[122]))
	i = Fn1572(m, c, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	I = Fn1572(m, i, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 106370
	o = Fn1573(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 106371
	Fn1605(m, h, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 106372
	Fn22925(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn11131(m *base.Module, l0 float64, l1 float64, l2 float64) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, e, p, q, r, f, s, t, u int32
	var v, w, g, x, y, z int32
	var d, h float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192865
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn12007(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if base.F64_eq(l2, float64(0)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192866
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192867
	Fn12013(m, c, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192868
	d = base.F64_mul(l2, float64(0.5))
	Fn12015(m, c, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192869
	e = Fn22911(m, 83102656)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192870
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(l1, d)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = float64(0)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192871
	Fn12153(m, c, e, d, float64(0), float64(1))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192872
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn12015(m, c, float64(0), d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192873
	f = Fn22911(m, 83102656)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192874
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = float64(0)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192875
	Fn12153(m, c, f, d, float64(0), float64(1))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = 192876
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn12015(m, c, l0, float64(0))
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = y
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192877
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192878
	Fn12013(m, c, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192879
	Fn12015(m, c, float64(0), l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192880
	h = float64(0)
	Fn12015(m, c, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 192881
	goto d
}
func Fn11271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, q, r, c, s, t, u, d, v, w, x, y int32
	var e, z, f, A, B, g, C, D, E, F, h, G, H, I, J, K int32
	var L, N int32
	var O, i, j, k float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 157346
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157347
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+184))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157348
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	t = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if t&1 != 0 {
		goto c
	}
	Fn18259(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157349
	d = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	O = Fn11222(m, l0, c, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157350
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+184))
	e = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157351
	f = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = Fn11222(m, l0, e, f, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157352
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn11268(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157353
	j = base.F64_add(i, float64(2))
	g = Fn12062(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157354
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+192))
	h = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157355
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn11267(m, l0, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157356
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn11216(m, l0, l1, float64(0))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157357
	Fn11216(m, l0, l1, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157358
	k = float64(2)
	Fn11216(m, l0, l1, base.F64_add(base.F64_add(i, base.F64_add(O, k)), k))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn11282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, q, r, c, s, t, u, d, v, w, x, y int32
	var e, z, f, A, B, g, C, D, E, F, h, G, H, I, J, K int32
	var L, N int32
	var O, i, j, k float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 157453
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157454
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+184))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	t = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if t&1 != 0 {
		goto c
	}
	Fn18259(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157456
	d = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	O = Fn11222(m, l0, c, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157457
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+184))
	e = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157458
	f = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = Fn11222(m, l0, e, f, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157459
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn11279(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157460
	j = base.F64_add(i, float64(2))
	g = Fn12062(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+192))
	h = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157462
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn11278(m, l0, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157463
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn11216(m, l0, l1, float64(0))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157464
	Fn11216(m, l0, l1, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 157465
	k = float64(2)
	Fn11216(m, l0, l1, base.F64_add(base.F64_add(i, base.F64_add(O, k)), k))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn11412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, h, s, t, u, j, v, c, w, x, e, y, z int32
	var A, B, k, C, i, f, D, E, F, G, H, g, d, I, l, J int32
	var K, L, N, O, P, Q, n, R, S, T, o, U, V int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 550709296627715
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	h = Fn22911(m, 83001288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128223
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	t = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn11357(m, h, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128224
	j = Fn11363(m, h, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128225
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn11327(m, b, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128226
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128227
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128228
	e = Fn10692(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128230
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-6635) < 2 {
		i = e
		goto d
	}
	k = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	i = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128231
	f = Fn10760(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	if E != F {
		g = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128233
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	G = Fn11791(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128234
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	d = Fn22911(m, 82974192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128236
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if g == 0 {
		goto b
	}
	l = Fn11798(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128237
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	O = base.I32_div_s(d-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 128238
	P = Fn10689(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = P
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return o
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128239
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = Fn10694(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128240
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	S = Fn10691(m, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = S
	goto f
}
func Fn11936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, e, t, u, v, g, w, h, c, x, y, z, f int32
	var A, i, B, C, D, E, k, F, G, l, n, H, I, J, K, o int32
	var L, N, d, O, P, Q, R, S, j, T, U, V, W, X int32
	var p int64
	_ = O
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if l1 == q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13047
	e = Fn11937(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13048
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13049
	u = Fn11938(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13050
	g = Fn11939(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13051
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c != 0 {
		goto g
	}
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13057
	O = Fn11934(m, l0, h, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13049
	Q = Fn11938(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto f
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return l0
c:
	Fn22909(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13058
	j = Fn22911(m, 82572704)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13059
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	U = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn1605(m, j, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13060
	Fn22925(m, j)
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
g:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if z&-2 != 1548 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13052
	f = Fn11940(m, l0, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(i+B<<3)+16))
	if C&-2 != 1548 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13055
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(i+D<<3)+16))
	if E&-2 == 1548 {
		l = f
		n = i
		goto h
	}
	k = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	l = k
	n = G
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13056
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(n+H<<3)+16))
	if I&-2 == 1548 {
		o = c
		goto i
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = J
i:
	L = Fn11936(m, l, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
}
func Fn12478(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, d, v, o, w, x, h, p, e, y, i, g, z int32
	var A, B, c, q, C, f, D, E, F, j, G, H, I, J, k, K int32
	var L, N, l, O, P, Q, r, R, S, T, n, U, V int32
	_, _ = s, S
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41074
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	d = Fn22911(m, 83060024)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41075
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+24)))
	Fn12479(m, d, w, l0, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41076
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	p = h
	e = 0
c:
	y = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if y <= e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41078
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	g = Fn3618(m, i, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41080
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if base.B2i32(uint32(c+-1) < 7076)&base.B2i32(uint32(c+-841) < 4294966458)&(base.B2i32(uint32(c+-964) < 4294967179)&base.B2i32(uint32(c+-3637) < 4294964629))&base.B2i32(uint32(c+-3983) < 4294966952)&(base.B2i32(uint32(c+-6483) < 4294964798)&base.B2i32(uint32(c+-7075) < 4294966706)) != 0 {
		f = g
		goto e
	}
	q = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	f = q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41081
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+68))
	j = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41083
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[129]))
	I = Fn2174(m, j, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41084
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+68))
	l = m.T0[N].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41086
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[129]))
	Q = *(*int32)(unsafe.Add(a, _consts[130]))
	r = Fn2175(m, l, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41088
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if k == 0 {
		goto b
	}
	S = Fn3621(m, k, e, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41076
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n != 0 {
		p = n
		e = e + 1
		goto c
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
a:
	return 0
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return d
}
func Fn12767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, o, b, p, f, c, q, r, s, d, e, t, u, v, j, w int32
	var x, y, k, z, A, B, l, C, D, E, F, G, H, g, I, n int32
	var J, K, L, h, N, O, P, Q int32
	i = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 795247554592772
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == i {
		goto b
	}
	c = Fn15345(m, f, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 185159
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185160
	r = Fn15346(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185161
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185163
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	d = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+136))
	j = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185164
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185165
	x = Fn12877(m, d, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = base.I32_div_s(l4-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185166
	l = Fn15347(m, c, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185167
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn12876(m, l4, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = base.I32_div_s(l4-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 185168
	g = Fn15347(m, c, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185170
	if g == n {
		goto b
	}
	J = Fn1709(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return J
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
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185171
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	h = Fn22911(m, 82587408)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185172
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn1610(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185173
	Fn22925(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, z, b, A, h, d, B, C, D, e, E, o, F, G, H, I int32
	var J, i, j, p, K, L, N, O, f, P, q, Q, R, k, S, T int32
	var U, V int32
	var r, s, t, c, g, u, v, l, W, w, x, y float64
	n = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 783904545964036
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == n {
		goto b
	}
	d = Fn3477(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182518
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182519
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C < D {
		goto f
	}
	r = float64(0)
	x = r
	y = r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 182527
	k = Fn22911(m, 83101624)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182528
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn13485(m, k, y, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return k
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
f:
	s = float64(0)
	t = s
	c = s
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182520
	e = Fn3478(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182521
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = 0
	if e == o {
		i = o
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-1) < 2 {
		i = e
		goto d
	}
	I = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = I
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182523
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	p = Fn12854(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182524
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182525
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+100))
	f = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l1, p, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182526
	if f == q {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(c, c) != 0 {
		v = c
		goto e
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
	l = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182519
	W = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	w = base.F64_add(t, W)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Q < R {
		t = w
		c = l
		goto h
	}
	x = w
	y = l
	goto g
e:
	l = v
	goto i
c:
	if base.F64_ge(c, g) != 0 {
		goto j
	}
	u = g
k:
	v = u
	goto e
j:
	u = c
	goto k
}
func Fn13251(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var G, H, b, I, J, K, j, L, c, N, k, O, P, Q, l, R int32
	var S, T, n, U, V, W, o, X, Y, Z, p, aa, ab, i, ac, ad int32
	var ae, q, r, s, af, t, u, v, ag, w, x, y, ah, z, A, B int32
	var ai, aj int32
	var h, C, D, d, e, E, F, f, g float64
	G = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 107122
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	Fn13227(m, l0, l5)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107124
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[131]))
	c = Fn13209(m, b, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107125
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	k = Fn13210(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107126
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107127
	P = *(*int32)(unsafe.Add(a, _consts[132]))
	Fn13211(m, c, P, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn13210(m, l0, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107129
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	S = *(*int32)(unsafe.Add(a, _consts[133]))
	Fn13211(m, c, S, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107130
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn13210(m, l0, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107131
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	V = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn13211(m, c, V, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107132
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn13210(m, l0, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107133
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Y = *(*int32)(unsafe.Add(a, _consts[135]))
	Fn13211(m, c, Y, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107134
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	Fn13228(m, l0, c, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107135
	Fn13230(m, l0, c, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107136
	i = Fn13216(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 107138
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	Fn13214(m, i, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	h = base.F64_add(l5, l5)
	C = base.F64_add(l1, h)
	D = base.F64_add(l2, h)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if base.F64_gt(C, base.F64_convert_i32_s(ae)) == 0 {
		goto d
	}
	d = base.F64_add(C, float64(1))
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_s(d)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
d:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if base.F64_gt(D, base.F64_convert_i32_s(af)) == 0 {
		goto g
	}
	e = base.F64_add(D, float64(1))
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto h
	}
	v = base.I32_trunc_sat_f64_s(e)
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
g:
	E = base.F64_add(l3, h)
	F = base.F64_add(l4, h)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if base.F64_gt(E, base.F64_convert_i32_s(ag)) == 0 {
		goto j
	}
	f = base.F64_add(E, float64(1))
	if base.F64_lt(base.F64_abs(f), float64(2.147483648e+09)) == 0 {
		goto k
	}
	y = base.I32_trunc_sat_f64_s(f)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if base.F64_gt(F, base.F64_convert_i32_s(ah)) == 0 {
		goto m
	}
	g = base.F64_add(F, float64(1))
	if base.F64_lt(base.F64_abs(g), float64(2.147483648e+09)) == 0 {
		goto n
	}
	B = base.I32_trunc_sat_f64_s(g)
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 32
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
e:
	if base.F64_gt(d, float64(0)) != 0 {
		goto p
	}
	q = -2147483648
q:
	if base.F64_ne(d, d) != 0 {
		goto r
	}
	r = q
s:
	s = r
	goto f
p:
	q = 2147483647
	goto q
r:
	r = 0
	goto s
h:
	if base.F64_gt(e, float64(0)) != 0 {
		goto t
	}
	t = -2147483648
u:
	if base.F64_ne(e, e) != 0 {
		goto v
	}
	u = t
w:
	v = u
	goto i
t:
	t = 2147483647
	goto u
v:
	u = 0
	goto w
k:
	if base.F64_gt(f, float64(0)) != 0 {
		goto x
	}
	w = -2147483648
y:
	if base.F64_ne(f, f) != 0 {
		goto z
	}
	x = w
A:
	y = x
	goto l
x:
	w = 2147483647
	goto y
z:
	x = 0
	goto A
n:
	if base.F64_gt(g, float64(0)) != 0 {
		goto B
	}
	z = -2147483648
C:
	if base.F64_ne(g, g) != 0 {
		goto D
	}
	A = z
E:
	B = A
	goto o
B:
	z = 2147483647
	goto C
D:
	A = 0
	goto E
}
func Fn13503(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.M
	var a, f, b, g, h, i, c, d, e, j int32
	a = *(*int32)(unsafe.Add(k, uint32(l1)+16))
	f = -28
	b = -2
	g = -4
	h = -42
	i = -12
	c = -14
	d = -22
	e = -10
	j = -20
	return base.B2i32(uint32(a+-1415) < 6894) & base.B2i32(uint32(a+-1432) < 4294967291) & (base.B2i32(uint32(a+-1462) < uint32(f)) & base.B2i32(uint32(a+-1839) < 4294966921)) & (base.B2i32(uint32(a+-1843) < uint32(b)) & base.B2i32(uint32(a+-2051) < uint32(b))) & (base.B2i32(uint32(a+-2183) < 4294967166) & base.B2i32(uint32(a+-3705) < 4294965776)) & (base.B2i32(uint32(a+-3769) < 4294967234) & base.B2i32(uint32(a+-4049) < 4294967018)) & (base.B2i32(uint32(a+-4371) < 4294966976) & base.B2i32(uint32(a+-4381) < uint32(g))) & (base.B2i32(uint32(a+-4719) < 4294966960) & base.B2i32(uint32(a+-4865) < 4294967152)) & (base.B2i32(uint32(a+-4875) < 4294967288) & base.B2i32(uint32(a+-5019) < 4294967154)) & (base.B2i32(uint32(a+-5109) < 4294967208) & base.B2i32(uint32(a+-5607) < 4294966800)) & (base.B2i32(uint32(a+-5703) < 4294967202) & base.B2i32(uint32(a+-5711) < uint32(b))) & base.B2i32(uint32(a&-9+-5717) < uint32(b)) & (base.B2i32(uint32(a+-5771) < uint32(h)) & base.B2i32(uint32(a+-6061) < 4294967090)) & (base.B2i32(uint32(a+-6529) < 4294966832) & base.B2i32(uint32(a+-6763) < 4294967064)) & (base.B2i32(uint32(a+-6819) < 4294967246) & base.B2i32(uint32(a+-6835) < uint32(i))) & (base.B2i32(uint32(a+-6857) < 4294967278) & base.B2i32(uint32(a+-6873) < uint32(c))) & (base.B2i32(uint32(a+-6901) < uint32(d)) & base.B2i32(uint32(a+-6915) < uint32(e))) & (base.B2i32(uint32(a+-6925) < uint32(b)) & base.B2i32(uint32(a+-6955) < uint32(f))) & (base.B2i32(uint32(a+-7069) < 4294967226) & base.B2i32(uint32(a+-7073) < uint32(b))) & (base.B2i32(uint32(a+-7191) < 4294967180) & base.B2i32(uint32(a+-7203) < uint32(e))) & (base.B2i32(uint32(a+-7221) < 4294967280) & base.B2i32(uint32(a+-7247) < 4294967272)) & (base.B2i32(uint32(a+-7341) < 4294967204) & base.B2i32(uint32(a+-7363) < uint32(j))) & (base.B2i32(uint32(a+-7377) < uint32(i)) & base.B2i32(uint32(a+-7391) < uint32(g))) & (base.B2i32(uint32(a+-7431) < 4294967258) & base.B2i32(uint32(a+-7447) < uint32(e))) & (base.B2i32(uint32(a+-7455) < 4294967290) & base.B2i32(uint32(a+-7483) < uint32(d))) & (base.B2i32(uint32(a+-7641) < 4294967140) & base.B2i32(uint32(a+-7707) < uint32(h))) & (base.B2i32(uint32(a+-7717) < uint32(b)) & base.B2i32(uint32(a+-7741) < uint32(d))) & (base.B2i32(uint32(a+-7797) < uint32(j)) & base.B2i32(uint32(a+-7813) < uint32(c))) & (base.B2i32(uint32(a+-7817) < uint32(b)) & base.B2i32(uint32(a+-7833) < uint32(c))) & base.B2i32(uint32(a+-8307) < 4294966824)
}
func Fn13558(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, g, h, q, d, c, r, s, t, u, v, w, i int32
	var j, x, y, z, A, B, l, C, D, E, F, G, H, I, k, e int32
	var J, K, f, L, N, O, P, Q, R, S, T, U int32
	var V float64
	_, _, _, _, _, _ = u, y, A, E, N, P
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 590472103854083
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == n {
		goto b
	}
	h = Fn2002(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137481
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137482
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137483
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w < 1 {
		goto d
	}
	i = (d + 19) & -8
	j = 0
e:
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137484
	x = *(*int32)(unsafe.Add(a, _consts[137]))
	y = Fn1723(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137486
	V = *(*float64)(unsafe.Add(a, uint32(i)))
	A = Fn1982(m, c, V)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = j + 1
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l < C {
		i = i + 8
		j = l
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137487
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	E = Fn1723(m, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137488
	G = Fn1573(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = G
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137489
	e = Fn22911(m, 82569200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137490
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137491
	f = Fn1572(m, e, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137492
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137493
	N = Fn1586(m, f, 32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137494
	P = Fn1572(m, f, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137495
	R = Fn1573(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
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
c:
	I = *(*int32)(unsafe.Add(a, _consts[139]))
	k = I
	goto g
}
func Fn13637(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, d, v, w, x, g, e, y, z, A, h, f, B int32
	var C, D, E, n, F, c, i, G, j, H, k, I, o, l, J, K int32
	var L, p, N, O int32
	var q, r int64
	var P, Q, R, S, T, U, V, W float64
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 398895087616003
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 101587
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	d = Fn22911(m, 83104104)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	q = -4503599627370497
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	r = 9218868437227405311
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92877
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == w {
		goto b
	}
	e = Fn3477(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92878
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92879
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(z < A) == 0 {
		p = d
		goto c
	}
	h = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92880
	f = Fn3478(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92882
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-6267) {
		c = f
		goto e
	}
	n = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	c = n
e:
	P = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92884
	if h == 0 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	i = Fn13481(m, h, P, Q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92886
	if i == 0 {
		goto b
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)+56))
	S = *(*float64)(unsafe.Add(a, uint32(c)+64))
	j = Fn13481(m, i, R, S)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92888
	if j == 0 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(c)+24))
	U = *(*float64)(unsafe.Add(a, uint32(c)+32))
	k = Fn13481(m, j, T, U)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92890
	if k == o {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+40))
	W = *(*float64)(unsafe.Add(a, uint32(c)+48))
	l = Fn13481(m, k, V, W)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 92879
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K < L {
		h = l
		goto d
	}
	p = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
	return p
a:
	return 0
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
}
func Fn13919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, q, r, d, s, g, t, u, v, h, w, x int32
	var y, c, z, A, B, C, D, E, F, e, f, G, H, I, i, J int32
	var K, L, N, O, P, Q, R, S, j, T, U, V, W, X, Y int32
	var k int64
	_, _ = l, W
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 32469952757764
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn8986(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7561
	Fn8988(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7562
	Fn8989(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7563
	d = Fn22911(m, 83120856)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7564
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	g = *(*int32)(unsafe.Add(a, _consts[140]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = g | 1
	Fn13906(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7565
	u = Fn25522(m, 83120856)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = Fn1569(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7566
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	x = Fn25510(m, 83183456)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn22907(m, x, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7567
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	A = Fn15630(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7568
	f = Fn22911(m, 83202184)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7569
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	H = *(*int32)(unsafe.Add(a, _consts[141]))
	Fn15622(m, f, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7570
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	N = Fn15631(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7571
	j = Fn15228(m, h, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7572
	Fn9042(m, d, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7574
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	if l1 != 0 {
		goto c
	}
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
c:
	W = Fn3413(m, l1, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return
}
func Fn13954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, b, c, o, p, q, e, r, f, s, t, d, i, u, v int32
	var g, w, x, y, h, z, A, B, C, j, D, E, F, G, H, k int32
	var I, J, K int32
	_, _ = A, G
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if l1 < l {
		d = c
		goto b
	}
	if l2 < 0 {
		d = c
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o <= l1 {
		d = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p <= l2 {
		d = c
		goto b
	}
	if l3 < 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q <= l3 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143320
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143321
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r <= l2 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+l2<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143322
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143323
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s <= l1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4+l1<<2))) = l3
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = t
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	m.G0 = b + 32
	return
f:
	G = Fn1626(m, j, v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143333
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn1573(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143334
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1605(m, i, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143335
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 143324
	i = Fn22911(m, 82573472)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143325
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143326
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1584(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143327
	y = *(*int32)(unsafe.Add(a, _consts[142]))
	h = Fn1572(m, g, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143328
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143329
	A = Fn1626(m, h, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143330
	C = *(*int32)(unsafe.Add(a, _consts[143]))
	j = Fn1572(m, h, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 143332
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j != 0 {
		goto f
	}
	goto c
a:
	return
}
func Fn14006(m *base.Module) {
	a := m.M
	var k, l, b, n, d, o, p, j, q, r, s, e, t, u, v, w int32
	var x, y, f, z, A, B, C, D, E, g, F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, S, T, i, U, V, W, X, Y, Z int32
	var h, aa, ab, ac, ad int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169715
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn22911(m, 83125640)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169716
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[144]))
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[145])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169717
	e = Fn22911(m, 83125640)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169718
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[146]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[147])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169719
	f = Fn22911(m, 83125640)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169720
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[148]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = base.I32_div_s(f-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[149])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169721
	g = Fn22911(m, 83125640)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169722
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[112]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[150])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169723
	c = Fn22911(m, 83125640)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169724
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*int32)(unsafe.Add(a, _consts[151]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[152])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169725
	S = Fn25510(m, 83125640)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = Fn22907(m, S, 5)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[145]))
		X = *(*int32)(unsafe.Add(a, _consts[6]))
		Y = *(*int32)(unsafe.Add(a, _consts[7]))
		Z = base.I32_div_s(i-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(V)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = W
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[153])) = i
		aa = *(*int32)(unsafe.Add(a, _consts[147]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
		ab = *(*int32)(unsafe.Add(a, _consts[149]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
		ac = *(*int32)(unsafe.Add(a, _consts[150]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = ad
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, b, k, l, n, o, p, q, d, r, g, s, t, u, v int32
	var i, e, w, x, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J, K, L, N, c, O, P, Q, R, S, T, U, V int32
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 76172
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l1 == h {
		d = h
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if o&-2 == 1460 {
		d = l1
		goto d
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76173
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76174
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	g = Fn15667(m, l3, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76175
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	t = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if t&1 != 0 {
		goto e
	}
	Fn4157(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76177
	v = 0
	i = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if g == v {
		goto c
	}
	e = Fn2188(m, g, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76178
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	y = Fn1714(m, x, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76179
	A = *(*int32)(unsafe.Add(a, _consts[84]))
	B = Fn1714(m, A, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76180
	D = Fn25522(m, 83435232)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn2007(m, D, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76181
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
		goto h
	}
	c = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76182
	if d == 0 {
		goto c
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[157]))
	Q = *(*int32)(unsafe.Add(a, _consts[158]))
	R = base.B2i32(c == P) | base.B2i32(c == Q)
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 76183
	S = Fn8460(m)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 32
		return S
	}
a:
	return 0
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
f:
	N = *(*int32)(unsafe.Add(a, _consts[159]))
	c = N
	goto b
g:
	L = *(*int32)(unsafe.Add(a, _consts[158]))
	c = L
	goto b
h:
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if I&-2 == 538 {
		c = f
		goto b
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
	goto b
}
func Fn14174(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64) {
	a := m.M
	var n, o, b, j, e, p, c, q, r, s, f, t, u, v, k, w int32
	var x, g, y, d, z, A, B, h, C, D, E, l, F, G, i, H int32
	var I, J, K int32
	_, _ = u, D
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if base.F64_le(l2, l1) == n {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184373
	e = Fn1696(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184374
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184375
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184376
	s = *(*int32)(unsafe.Add(a, _consts[160]))
	f = Fn1572(m, c, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184378
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	u = Fn1982(m, f, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184381
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if e == 0 {
		goto b
	}
	Fn1794(m, e, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184382
	g = Fn1696(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184383
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184384
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184385
	B = *(*int32)(unsafe.Add(a, _consts[161]))
	h = Fn1572(m, d, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184387
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	D = Fn1982(m, h, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184388
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn1573(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184390
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if g == 0 {
		goto b
	}
	Fn1794(m, g, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 184391
	i = Fn22911(m, 82573472)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184392
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn1610(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 184393
	Fn22925(m, i)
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
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
a:
	return
}
func Fn14435(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64, l6 int32) {
	a := m.M
	var u, v, b, w, f, x, k, y, z, A, B, g, C, l, D, E int32
	var F, G, h, H, i, I, J, K, L, e, N, n, O, P, j, o int32
	var Q, R, S, T, U, V int32
	var c, p, q, d, r, s, t float64
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 108717
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	f = Fn13684(m, l4, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108718
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	k = Fn12395(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108719
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108720
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+192))
	g = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 108721
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108722
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = Fn12321(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108724
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+192))
	h = m.T0[G].(func(*base.Module, int32, int32) int32)(m, g, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108725
	i = Fn22911(m, 83039216)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108728
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+192))
	e = m.T0[L].(func(*base.Module, int32, int32) int32)(m, h, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l6 == 0 {
		j = f
		goto g
	}
	c = float64(12)
	if base.F64_ne(l4, l4) != 0 {
		q = l4
		goto e
	}
	if base.F64_ne(l4, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(l5, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), l5), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	d = l5
h:
	if base.F64_ne(c, c) != 0 {
		s = c
		goto f
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	t = d
i:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108730
	if f == n {
		goto b
	}
	O = Fn13685(m, f, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
g:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 108732
	if e == o {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+120))
	m.T0[S].(func(*base.Module, int32, int32))(m, e, j)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = U
		m.G0 = b + 32
		return
	}
a:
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
e:
	d = q
	goto h
c:
	if base.F64_le(l4, l5) != 0 {
		goto j
	}
	p = l5
k:
	q = p
	goto e
j:
	p = l4
	goto k
f:
	t = s
	goto i
d:
	if base.F64_le(c, d) != 0 {
		goto l
	}
	r = d
m:
	s = r
	goto f
l:
	r = c
	goto m
}
func Fn14691(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, d, s, e, t, u, v, w, f, x, y, z, A int32
	var g, B, C, D, E, l, F, n, G, H, k, h, I, J, K, L int32
	var N, i, O, P, Q, R, j, S, T, U, V, W, X, o, Y, c int32
	var Z, aa int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 522813484040193
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == p {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121729
	e = Fn4076(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121731
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+224))
	f = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	g = m.T0[A].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121736
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-1) < 2 {
		n = g
		goto e
	}
	l = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = l
e:
	G = Fn1709(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121738
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	h = Fn4076(m, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121740
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+224))
	i = m.T0[N].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121742
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+104))
	j = m.T0[R].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121743
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		c = J
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+16))
	if uint32(V+-1) < 2 {
		c = j
		goto c
	}
	W = Fn25607(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = W
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return c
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o != 0 {
		c = o
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[162]))
	c = Y
	goto c
a:
	return 0
}
func Fn14827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, e, s, t, k, u, g, h, v, c, w, x, y int32
	var f, z, A, B, C, l, D, d, E, F, n, G, i, H, I, j int32
	var J, K, L, N, O, P, Q, R, S, T, U, V int32
	var o int64
	_, _ = p, Q
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 530913792360452
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	e = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123614
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn3419(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123615
	k = Fn14740(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123617
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	h = Fn14721(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123619
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	c = Fn3477(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123620
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123621
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(x < y) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123622
	f = Fn3478(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123624
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if C&-2 == 6044 {
		d = f
		goto f
	}
	l = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	d = l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123625
	E = Fn14794(m, d, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123626
	n = Fn14749(m, l0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123628
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	H = Fn14814(m, i, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n <= H {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123630
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	J = Fn14815(m, j, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123631
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	L = Fn14756(m, l0, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k < L {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123632
	O = Fn14757(m, l0, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123634
	if e == 0 {
		goto b
	}
	Q = Fn3413(m, e, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123621
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S < T {
		goto e
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return e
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
}
func Fn15049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, e, r, s, f, t, g, c, u, h, v int32
	var i, w, x, y, j, z, A, B, C, D, E, F int32
	var k, l, G, H float64
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 233105055023106
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 233066400317441
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if d == n {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54275
	q = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 233070695284737
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if e == q {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	l = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54276
	if l1 == r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54277
	s = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 233066400317441
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if f == s {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54278
	t = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 233070695284737
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if g == t {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	H = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 54279
	c = Fn22911(m, 83172304)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54280
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = Fn22911(m, 83172048)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_sub(base.F64_add(k, k), G)
	i = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54282
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn22911(m, 83172048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_sub(base.F64_add(l, l), H)
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 48
	return c
a:
	Fn22909(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn15101(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, n, b, o, p, q, r, s, t, d, u, v, w, x, y, c int32
	var e, z, A, B, C, D, E, F, g, G, h, H, i, I, J, j int32
	var k, K, L, N, O int32
	var l int64
	var P float64
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 399986009309188
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if l1 == f {
		d = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-4601) < 2 {
		d = l1
		goto c
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93130
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if l6 == 0 {
		c = f
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(l6)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-4505) < 2 {
		c = l6
		goto d
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93131
	if l5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93132
	e = Fn12971(m, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93134
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+188))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93135
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn15119(m, c, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93136
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93137
	g = Fn12970(m, l5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93138
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93139
	P = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn12970(m, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93141
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	i = Fn12183(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93142
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn15120(m, c, P, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93144
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if d == j {
		goto b
	}
	k = Fn13644(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 93145
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn15149(m, c, l2, l3, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return
a:
	return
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
}
func Fn15346(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, z, b, l, n, o, h, p, q, r, A, B, C, D, s, c int32
	var d, g, e, i, E, t, F, G, H, u, I, v, J, K, L, w int32
	var x, j, y, N, k, O, P, Q, R int32
	var S, T int64
	_, _ = A, S
	f = 0
	z = m.G0
	b = z - 208
	m.G0 = b
	l = b + 184
	n = b + 188
	o = -1
	h = f
	p = f
	q = f
	r = f
d:
	if o == 1 {
		c = h
		d = p
		g = q
		e = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 44094
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	S = Fn15445(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 4
	s = b + 4
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	c = b + 176
	d = l
	g = 0
	e = n
e:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = 44096
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = int32(m.ExcTag)
	T = int64(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(H)+164))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if g != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	I = 0
	v = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = 44097
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	t = Fn5018(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
	m.G0 = b + 208
	return t
k:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, u, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	w = int32(T)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if y == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N == b {
		goto l
	}
	k = 0
m:
	if k != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+204))
		P = *(*int32)(unsafe.Add(a, uint32(b)+200))
		Q = *(*int32)(unsafe.Add(a, uint32(b)+196))
		o = k
		h = Q
		p = P
		q = x
		r = O
		goto d
	}
	Fn95(m, j, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	k = y
	goto m
}
func Fn15438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, y, b, z, p, A, q, c, f, g, k, B, l, C, D, E int32
	var F, h, G, r, H, I, J, n, s, K, L, t, o, N, O, u int32
	var P, i, v, Q, d, e, w, R, x, S, T int32
	j = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 95133525606404
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if l0 == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22151
	p = Fn15439(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if p == 0 {
		x = j
		goto d
	}
	q = 0
	c = q
	f = p
	g = q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22152
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	k = Fn19197(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22154
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto c
	}
	l = Fn19315(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	D = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if D&1 != 0 {
		goto f
	}
	Fn19339(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, _consts[165]))
	if l != F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22156
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn22911(m, 83362592)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22157
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	r = Fn19197(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22158
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Fn19363(m, h, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22159
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn19454(m, h, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22161
	n = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == s {
		goto c
	}
	K = Fn1714(m, n, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		d = c
		e = g
		goto b
	}
	t = 0
	if c != 0 {
		d = c
		e = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22162
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	o = Fn22911(m, 83193712)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22163
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	Fn15434(m, o, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = o
	e = t
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22151
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	w = Fn15439(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if w != 0 {
		c = d
		f = w
		g = e
		goto e
	}
	x = d
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return x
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
a:
	return 0
g:
	if c != 0 {
		goto h
	}
	u = g
i:
	P = *(*int32)(unsafe.Add(a, _consts[166]))
	if l == P {
		goto j
	}
	i = g
k:
	if c == 0 {
		d = c
		e = i
		goto b
	}
	if i != 0 {
		d = c
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22164
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	Fn15436(m, c, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = c
	e = v
	goto b
h:
	u = 1
	goto i
j:
	i = u
	goto k
}
func Fn15595(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, z, b, l, n, o, h, p, q, r, A, B, C, D, s, c int32
	var d, g, e, i, E, t, F, G, H, u, I, v, J, K, L, w int32
	var x, j, y, N, k, O, P, Q, R int32
	var S, T int64
	_, _ = A, S
	f = 0
	z = m.G0
	b = z - 208
	m.G0 = b
	l = b + 184
	n = b + 188
	o = -1
	h = f
	p = f
	q = f
	r = f
d:
	if o == 1 {
		c = h
		d = p
		g = q
		e = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 44085
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	S = Fn15445(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 4
	s = b + 4
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	c = b + 176
	d = l
	g = 0
	e = n
e:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = 44087
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = int32(m.ExcTag)
	T = int64(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(H)+164))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if g != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	I = 0
	v = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = 44088
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	t = Fn5022(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
	m.G0 = b + 208
	return t
k:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, u, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	w = int32(T)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if y == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N == b {
		goto l
	}
	k = 0
m:
	if k != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+204))
		P = *(*int32)(unsafe.Add(a, uint32(b)+200))
		Q = *(*int32)(unsafe.Add(a, uint32(b)+196))
		o = k
		h = Q
		p = P
		q = x
		r = O
		goto d
	}
	Fn95(m, j, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	k = y
	goto m
}
func Fn15596(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, z, b, l, n, o, h, p, q, r, A, B, C, D, s, c int32
	var d, g, e, i, E, t, F, G, H, u, I, v, J, K, L, w int32
	var x, j, y, N, k, O, P, Q, R int32
	var S, T int64
	_, _ = A, S
	f = 0
	z = m.G0
	b = z - 208
	m.G0 = b
	l = b + 184
	n = b + 188
	o = -1
	h = f
	p = f
	q = f
	r = f
d:
	if o == 1 {
		c = h
		d = p
		g = q
		e = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 44098
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	S = Fn15445(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 4
	s = b + 4
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	c = b + 176
	d = l
	g = 0
	e = n
e:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = 44100
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = int32(m.ExcTag)
	T = int64(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(H)+164))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if g != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	I = 0
	v = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = 44101
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	t = Fn5011(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
	m.G0 = b + 208
	return t
k:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, u, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	w = int32(T)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if y == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N == b {
		goto l
	}
	k = 0
m:
	if k != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+204))
		P = *(*int32)(unsafe.Add(a, uint32(b)+200))
		Q = *(*int32)(unsafe.Add(a, uint32(b)+196))
		o = k
		h = Q
		p = P
		q = x
		r = O
		goto d
	}
	Fn95(m, j, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	k = y
	goto m
}
func Fn15597(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, z, b, l, n, o, h, p, q, r, A, B, C, D, s, c int32
	var d, g, e, i, E, t, F, G, H, u, I, v, J, K, L, w int32
	var x, j, y, N, k, O, P, Q, R int32
	var S, T int64
	_, _ = A, S
	f = 0
	z = m.G0
	b = z - 208
	m.G0 = b
	l = b + 184
	n = b + 188
	o = -1
	h = f
	p = f
	q = f
	r = f
d:
	if o == 1 {
		c = h
		d = p
		g = q
		e = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 44102
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	S = Fn15445(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 4
	s = b + 4
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	c = b + 176
	d = l
	g = 0
	e = n
e:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = 44104
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = int32(m.ExcTag)
	T = int64(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(H)+164))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if g != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	I = 0
	v = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = 44105
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	t = Fn5010(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
	m.G0 = b + 208
	return t
k:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, u, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	w = int32(T)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if y == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N == b {
		goto l
	}
	k = 0
m:
	if k != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+204))
		P = *(*int32)(unsafe.Add(a, uint32(b)+200))
		Q = *(*int32)(unsafe.Add(a, uint32(b)+196))
		o = k
		h = Q
		p = P
		q = x
		r = O
		goto d
	}
	Fn95(m, j, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	k = y
	goto m
}
func Fn15771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, j, u, c, v, k, l, w, h, x, y, z, A int32
	var d, B, C, D, E, F, G, e, H, f, I, n, o, J, K, i int32
	var g, L, N, O int32
	var p int64
	var q, P, Q float64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 417277547642884
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	j = Fn15766(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97156
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	c = Fn15767(m, l0, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 97157
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = Fn5530(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97158
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97159
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	h = Fn5539(m, l2, k, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97160
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97161
	q = float64(0)
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	d = m.T0[A].(func(*base.Module, int32, int32, float64, float64) int32)(m, c, h, q, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97162
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+112))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97163
	e = Fn22911(m, 83208272)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn13613(m, e, h, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97165
	if f == n {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97167
	Q = *(*float64)(unsafe.Add(a, uint32(f)+16))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if d == o {
		goto b
	}
	J = Fn13587(m, d, P, Q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 97168
	g = Fn22911(m, 83208528)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0
		N = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return g
	}
a:
	return 0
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
}
func Fn16080(m *base.Module) {
	a := m.M
	var j, k, b, l, n, o, c, p, d, q, r, s, t, u, e, f int32
	var v, w, x, y, z, g, A, B, C, D, E, h, F, i, G, H int32
	var I, J, K, L int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181704
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = Fn25510(m, 83230320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn22907(m, n, 4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181705
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 83230320)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181706
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = float64(4)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = float64(16)
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181707
	f = Fn22911(m, 83230320)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = float64(4)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = float64(6)
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181709
	g = Fn22911(m, 83230320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181710
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = float64(4)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = float64(1)
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181711
	h = Fn22911(m, 83230320)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 181712
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = float64(1)
	i = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, _consts[167])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 181713
	J = Fn16162(m)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		*(*int32)(unsafe.Add(a, _consts[168])) = J
		L = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, v, w, x, y, z, A, B, i, C, D int32
	var E, F, G, j, d, H, I, k, e, J, K, L, N, O, l, P int32
	var n, f, Q, R, S, g, o, T, U, p, h, V, W, c, X, Y int32
	_, _ = H, V
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104632
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l1 == q {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = base.I32_div_s(l1-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104633
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+188))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104634
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+184))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == F {
		goto d
	}
	c = 1
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
	return c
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104636
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	H = Fn3897(m, d, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104638
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == k {
		goto b
	}
	J = Fn3589(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	L = Fn16416(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto e
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(O)
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, _consts[169]))
	if l != P {
		g = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104641
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	Q = Fn3965(m, f, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto g
	}
	c = 0
	goto c
a:
	return 0
f:
	o = 1
	T = *(*int32)(unsafe.Add(a, _consts[170]))
	if g == T {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, _consts[171]))
	if g != U {
		c = o
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104643
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	V = Fn3472(m, h, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = o
	goto c
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = S
	goto f
}
func Fn17319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, b, s, f, t, g, i, j, k, l, u, n, d, v, w int32
	var x, c, y, z, A, B, C, D, E, F, G, e, H, I, J, K int32
	var o, L, h, N, O, P, Q, R, S, T, U, V int32
	var p int64
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 613987049799685
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	f = Fn22911(m, 83269368)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142956
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142957
	l = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	Fn17115(m, f, l3, k, j, i, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 142958
	if l2 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142961
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+224))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 142962
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142963
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+108))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142964
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	e = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if 4294967293 < uint32(K+-8209) {
		h = e
		goto e
	}
	o = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	h = o
e:
	N = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if N != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142967
	Fn17320(m, f, l1, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 142963
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 48
	return
a:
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
}
func Fn17352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, o, b, p, g, e, q, r, s, t, c, u, v, w, x, y int32
	var z, h, A, B, C, f, D, l, E, F, G, H, I, d, i, J int32
	var j, K, n, L, N, O, P, Q, R, S, T, U int32
	k = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 558955633836036
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == k {
		goto b
	}
	e = Fn4076(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130144
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+224))
	c = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 130145
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130146
	v = *(*int32)(unsafe.Add(a, _consts[8]))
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
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130147
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+104))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130148
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	l = 0
	if f == l {
		d = l
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if 4294967293 < uint32(G+-6227) {
		d = f
		goto c
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
c:
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130149
	i = Fn17337(m, h, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130150
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130151
	j = Fn17336(m, d, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130153
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if i == 0 {
		goto b
	}
	n = Fn15501(m, i, float64(10))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130155
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if j == 0 {
		goto b
	}
	Fn15496(m, j, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 130146
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+108))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		h = d
		goto e
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return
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
	return
}
func Fn17540(m *base.Module) {
	a := m.M
	var k, l, b, n, d, o, p, j, q, r, s, e, t, u, v, w int32
	var x, y, f, z, A, B, C, D, E, g, F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, S, T, i, U, V, W, X, Y, Z int32
	var h, aa, ab, ac, ad int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104573
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn22911(m, 83276760)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104574
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[172])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104575
	e = Fn22911(m, 83276760)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104576
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[108]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[173])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104577
	f = Fn22911(m, 83276760)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104578
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[106]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = base.I32_div_s(f-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[174])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104579
	g = Fn22911(m, 83276760)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104580
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[175]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[176])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104581
	c = Fn22911(m, 83276760)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104582
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*int32)(unsafe.Add(a, _consts[110]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[177])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104583
	S = Fn25510(m, 83276760)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = Fn22907(m, S, 5)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[172]))
		X = *(*int32)(unsafe.Add(a, _consts[6]))
		Y = *(*int32)(unsafe.Add(a, _consts[7]))
		Z = base.I32_div_s(i-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(V)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = W
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[178])) = i
		aa = *(*int32)(unsafe.Add(a, _consts[173]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
		ab = *(*int32)(unsafe.Add(a, _consts[174]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
		ac = *(*int32)(unsafe.Add(a, _consts[176]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = ad
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17611(m *base.Module) int32 {
	a := m.M
	var e, f, c, g, h, i, d, j, k, l, n, o, p, b, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	_ = e
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 376930624864256
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = Fn25510(m, 83280176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 31)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[179]))
		n = *(*int32)(unsafe.Add(a, _consts[6]))
		o = *(*int32)(unsafe.Add(a, _consts[7]))
		p = base.I32_div_s(d-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(k)
		b = (d + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(b))) = l
		q = *(*int32)(unsafe.Add(a, _consts[180]))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
		r = *(*int32)(unsafe.Add(a, _consts[181]))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
		s = *(*int32)(unsafe.Add(a, _consts[182]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[183]))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
		u = *(*int32)(unsafe.Add(a, _consts[184]))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
		v = *(*int32)(unsafe.Add(a, _consts[185]))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
		w = *(*int32)(unsafe.Add(a, _consts[186]))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
		x = *(*int32)(unsafe.Add(a, _consts[187]))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
		y = *(*int32)(unsafe.Add(a, _consts[188]))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
		z = *(*int32)(unsafe.Add(a, _consts[189]))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
		A = *(*int32)(unsafe.Add(a, _consts[190]))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
		B = *(*int32)(unsafe.Add(a, _consts[191]))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
		C = *(*int32)(unsafe.Add(a, _consts[192]))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
		D = *(*int32)(unsafe.Add(a, _consts[193]))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
		E = *(*int32)(unsafe.Add(a, _consts[194]))
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
		F = *(*int32)(unsafe.Add(a, _consts[195]))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
		G = *(*int32)(unsafe.Add(a, _consts[196]))
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
		H = *(*int32)(unsafe.Add(a, _consts[197]))
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
		I = *(*int32)(unsafe.Add(a, _consts[198]))
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
		J = *(*int32)(unsafe.Add(a, _consts[199]))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
		K = *(*int32)(unsafe.Add(a, _consts[200]))
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
		L = *(*int32)(unsafe.Add(a, _consts[201]))
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
		N = *(*int32)(unsafe.Add(a, _consts[202]))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
		O = *(*int32)(unsafe.Add(a, _consts[203]))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
		P = *(*int32)(unsafe.Add(a, _consts[204]))
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
		Q = *(*int32)(unsafe.Add(a, _consts[205]))
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
		R = *(*int32)(unsafe.Add(a, _consts[206]))
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
		S = *(*int32)(unsafe.Add(a, _consts[207]))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
		T = *(*int32)(unsafe.Add(a, _consts[208]))
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
		U = *(*int32)(unsafe.Add(a, _consts[209]))
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
		V = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, _consts[0])) = V
		m.G0 = c + 16
		return d
	}
a:
	return 0
}
func Fn17702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, b, n, o, p, i, j, q, c, r, s, t, e, u, v int32
	var w, k, x, f, y, z, A, B, C, g, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, d, R, S int32
	_, _ = v, K
	h = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == h {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43755
	o = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	if o&1 != 0 {
		goto d
	}
	Fn19281(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43756
	i = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = Fn17688(m, l1, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43757
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43758
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43759
	t = *(*int32)(unsafe.Add(a, _consts[210]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43761
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto e
	}
	v = Fn1572(m, e, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43762
	k = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43763
	f = Fn17676(m, l0, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43764
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	z = *(*int32)(unsafe.Add(a, _consts[214]))
	A = Fn1736(m, f, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
	return d
e:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43765
	C = *(*int32)(unsafe.Add(a, _consts[210]))
	g = Fn17676(m, l0, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43766
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	E = *(*int32)(unsafe.Add(a, _consts[211]))
	F = Fn1736(m, E, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43767
	H = *(*int32)(unsafe.Add(a, _consts[214]))
	I = Fn1736(m, H, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		d = 1
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43768
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 188523294490624
	N = *(*int32)(unsafe.Add(a, _consts[215]))
	O = *(*int32)(unsafe.Add(a, _consts[216]))
	P = Fn17684(m, l0, N, O)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		d = base.B2i32(P == 0)
		goto b
	}
a:
	return 0
}
func Fn18357(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, i, j, c, q, r, s, t, u, g, v int32
	var w, x, y, z, A, B, C, D, E, d, F, G, H, I, J, e int32
	var K, L, N, O, h, P, Q, R, S, T, U, f, V, W int32
	_, _, _, _, _, _ = k, s, w, H, L, Q
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o != 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if p != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91666
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91667
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91668
	s = Fn1626(m, c, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91669
	u = *(*int32)(unsafe.Add(a, _consts[218]))
	g = Fn1572(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91671
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	w = Fn1626(m, g, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91672
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = Fn1573(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return f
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
	U = *(*int32)(unsafe.Add(a, _consts[217]))
	f = U
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91674
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = Fn22911(m, 82569200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91675
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91676
	H = Fn1626(m, d, E)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91677
	J = *(*int32)(unsafe.Add(a, _consts[218]))
	e = Fn1572(m, d, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91678
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91679
	L = Fn1626(m, e, D)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91680
	O = *(*int32)(unsafe.Add(a, _consts[219]))
	h = Fn1572(m, e, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91682
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	Q = Fn1626(m, h, C)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91683
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	S = Fn1573(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91673
	A = Fn1868(m, i)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = A
		goto c
	}
a:
	return 0
}
func Fn18451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, g, u, v, j, c, w, x, y, z, A, B, k int32
	var C, D, E, e, F, G, H, I, J, K, d, h, L, l, n, f int32
	var o, N, O, p, P, Q, i, R, S, T int32
	var q int64
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 610383572238341
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == r {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[220]))
	if l1 != u {
		goto d
	}
	j = 92
e:
	c = *(*int32)(unsafe.Add(a, uint32(g+j)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142121
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+116))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		p = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142122
	k = 0
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+100))
	e = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142123
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		d = k
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-6137) < 2 {
		d = e
		goto c
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142124
	h = Fn22911(m, 83341568)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142125
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142127
	if f == 0 {
		goto b
	}
	o = Fn17776(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142128
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	Fn19030(m, h, n, l, f, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = h
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 48
	return p
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 142117
	i = Fn22911(m, 82573472)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1610(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 142119
	Fn22925(m, i)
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
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[221]))
	if l1 != v {
		goto g
	}
	j = 96
	goto e
a:
	return 0
}
func Fn18809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, b, q, i, r, s, t, u, c, v, h, j, w, x, y int32
	var z, d, A, e, B, f, C, D, E, g, F, k, G, H, I, J int32
	var K, L, N int32
	var O, P, l, n float64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 189962
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	i = Fn12180(m, float64(1.5))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189963
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189964
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+192))
	c = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189966
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	j = Fn12321(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189968
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+192))
	d = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189969
	e = Fn22911(m, 83039216)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189970
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189971
	P = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = float64(-5)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_add(P, l)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(O, l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189973
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+192))
	g = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189974
	n = float64(10)
	k = Fn13684(m, n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 189976
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+120))
	m.T0[J].(func(*base.Module, int32, int32))(m, g, k)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, A, d, B, e, C, D, E, f, F, G, i, H, I int32
	var p, g, J, q, K, L, N, O, r, j, s, P, Q, R, S, k int32
	var T, U, V, W int32
	var t int64
	var c, X, h, u, v, l, w, n, o, Y, x float64
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 740899038429188
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	d = Fn18979(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172506
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+152))
	f = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172507
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172508
	if d == 0 {
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = base.F64_add(X, base.F64_convert_i32_s(G<<1))
	if base.F64_ne(c, c) != 0 {
		v = c
		goto d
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
	l = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172509
	i = Fn18976(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172511
	I = 0
	p = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if i == I {
		goto b
	}
	g = Fn17681(m, i, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172513
	if g == q {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+132))
	w = m.T0[N].(func(*base.Module, int32) float64)(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_ne(n, float64(0)) != 0 {
		o = n
		goto e
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172514
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172515
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	P = int32(*(*uint8)(unsafe.Add(a, _consts[223])))
	if P&1 != 0 {
		goto g
	}
	Fn5900(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	R = *(*int32)(unsafe.Add(a, _consts[224]))
	if s == R {
		o = n
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = base.F64_convert_i32_s(S)
e:
	Y = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 172516
	k = Fn22911(m, 83101624)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172517
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if base.F64_lt(l, w) != 0 {
		goto h
	}
	x = l
i:
	Fn13485(m, k, x, base.F64_add(o, Y))
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = V
		m.G0 = b + 32
		return k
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
d:
	l = v
	goto f
c:
	if base.F64_ge(c, h) != 0 {
		goto j
	}
	u = h
k:
	v = u
	goto d
j:
	u = c
	goto k
h:
	x = w
	goto i
}
func Fn18996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, A, d, B, e, C, D, E, f, F, G, i, H, I int32
	var p, g, J, q, K, L, N, O, r, j, s, P, Q, R, S, k int32
	var T, U, V, W int32
	var t int64
	var c, X, h, u, v, l, w, n, o, Y, x float64
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 740044339937284
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	d = Fn18997(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172307
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+152))
	f = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172308
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172309
	if d == 0 {
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = base.F64_add(X, base.F64_convert_i32_s(G<<1))
	if base.F64_ne(c, c) != 0 {
		v = c
		goto d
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
	l = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172310
	i = Fn18994(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172312
	I = 0
	p = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if i == I {
		goto b
	}
	g = Fn17681(m, i, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172314
	if g == q {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+132))
	w = m.T0[N].(func(*base.Module, int32) float64)(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_ne(n, float64(0)) != 0 {
		o = n
		goto e
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172315
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172316
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	P = int32(*(*uint8)(unsafe.Add(a, _consts[223])))
	if P&1 != 0 {
		goto g
	}
	Fn5900(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	R = *(*int32)(unsafe.Add(a, _consts[224]))
	if s == R {
		o = n
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = base.F64_convert_i32_s(S)
e:
	Y = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 172317
	k = Fn22911(m, 83101624)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172318
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if base.F64_lt(l, w) != 0 {
		goto h
	}
	x = l
i:
	Fn13485(m, k, x, base.F64_add(o, Y))
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = V
		m.G0 = b + 32
		return k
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
d:
	l = v
	goto f
c:
	if base.F64_ge(c, h) != 0 {
		goto j
	}
	u = h
k:
	v = u
	goto d
j:
	u = c
	goto k
h:
	x = w
	goto i
}
func Fn19674(m *base.Module) {
	a := m.M
	var t, u, b, v, i, w, x, c, y, d, z, j, A, B, k, l int32
	var n, C, D, e, E, f, F, o, G, H, p, q, I, J, K, r int32
	var g, L, N, h, O, P, Q, R, S int32
	var s int64
	_ = R
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, _consts[225])) = uint8(t)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 51522427682820
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	i = *(*int32)(unsafe.Add(a, _consts[226]))
	if i&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[226])) = i | 1
	Fn19674(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11997
	x = *(*int32)(unsafe.Add(a, _consts[227]))
	c = Fn5116(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11998
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn5127(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11999
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = Fn5133(m, c, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12000
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	B = *(*int32)(unsafe.Add(a, _consts[227]))
	k = 0
	l = -1
	n = Fn5102(m, B, k, j, k, l, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12001
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn5103(m, c, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[228])) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 12002
	e = Fn5123(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12003
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	f = Fn5127(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12004
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	o = Fn5133(m, e, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12005
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	H = *(*int32)(unsafe.Add(a, _consts[229]))
	p = 0
	q = Fn5102(m, H, p, o, p, -1, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12006
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	J = *(*int32)(unsafe.Add(a, _consts[230]))
	K = *(*int32)(unsafe.Add(a, _consts[231]))
	r = 0
	g = Fn5117(m, J, K, 1, 2, r, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12007
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn5103(m, e, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 12008
	h = Fn5124(m, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12009
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn5103(m, g, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12010
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn5103(m, h, f)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = 0
		*(*int32)(unsafe.Add(a, _consts[232])) = q
		S = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn19705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, h, r, c, s, t, u, f, v, i, w, x, y int32
	var z, A, d, j, B, e, C, D, E, F, G, H, I, J, k, l int32
	var K, L, N, O, P, Q, n, R, S, T, g, U, V int32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 11388
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	h = *(*int32)(unsafe.Add(a, _consts[226]))
	if h&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[226])) = h | 1
	Fn19674(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11390
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l1 == 0 {
		goto b
	}
	c = Fn3477(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 11391
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11392
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(t < u) == 0 {
		g = 0
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11393
	f = Fn3478(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11394
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = 0
	if f == i {
		d = i
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-1) < 2 {
		d = f
		goto d
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11395
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11396
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	j = Fn2171(m, l0, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j < 0 {
		goto h
	}
	e = j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11397
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11398
	C = Fn1709(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11400
	E = Fn1702(m, l0, e+-1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn19293(m, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11401
	I = Fn19697(m, l0, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11402
	k = 1
	l = C + e
	K = Fn1709(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l == K {
		g = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11404
	N = Fn1702(m, l0, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn19293(m, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		g = k
		goto c
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11405
	n = Fn2170(m, l0, d, e+1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 <= n {
		e = n
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11392
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S < T {
		goto g
	}
	g = 0
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return g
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
}
func Fn19786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, q, f, g, h, d, r, i, j, e, s, k, l, c int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, n, K, L int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 797197469745155
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185613
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185615
	h = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	d = Fn19492(m, h, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185616
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185618
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	e = Fn19492(m, j, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185619
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185621
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	c = Fn19492(m, l, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185622
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185623
	u = Fn1709(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185624
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185625
	w = Fn1709(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if u < w {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185626
	y = Fn1709(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185627
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185628
	A = Fn1709(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if y < A {
		goto c
	}
	n = d
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return n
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
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	C = Fn1709(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185630
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185631
	E = Fn1709(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if C < E {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185632
	G = Fn1709(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185633
	I = Fn1709(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= G {
		n = e
		goto d
	}
e:
	n = c
	goto d
}
func Fn20896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, Z, b, E, F, s, aa, t, ab, u, ac, v, ad, w, ae, x int32
	var af, G, y, H, l, n, o, p, I, z, h, ag, i, ah, q, ai int32
	var aj, ak, al, am, an, J, K, ao int32
	var ap, L, c, N, aq, ar, O, e, P, Q, d, R, S float64
	var j, A, f, T, B, U, C, V, r, g, W, k, X, Y int64
	D = 0
	Z = m.G0
	b = Z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	if l2 == D {
		J = E
		K = D
		goto h
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176025
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == F {
		goto b
	}
	ap = Fn20590(m, s, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176027
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t == 0 {
		goto b
	}
	L = Fn2380(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176029
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == 0 {
		goto b
	}
	c = Fn2380(m, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if base.F64_le(c, float64(0)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176031
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if v == 0 {
		goto b
	}
	N = Fn2380(m, v)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if base.F64_lt(L, N) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176033
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if w == 0 {
		goto b
	}
	aq = Fn2380(m, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if base.F64_eq(aq, float64(0)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176035
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if x == 0 {
		goto b
	}
	ar = Fn2380(m, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	O = ar
j:
	e = base.F64_sub(L, N)
	j = base.I64_reinterpret_f64(c)
	A = j << 1
	if A == 0 {
		goto e
	}
	if base.F64_ne(c, c) != 0 {
		goto e
	}
	f = base.I64_reinterpret_f64(e)
	G = 2047
	y = base.I32_wrap_i64(int64(uint64(f)>>52)) & G
	if y != G {
		goto k
	}
e:
	P = base.F64_mul(e, c)
	d = base.F64_div(P, P)
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto l
	}
	R = d
m:
	if base.F64_lt(R, O) != 0 {
		S = float64(8)
		goto n
	}
d:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = base.F64_add(base.F64_add(base.F64_convert_i32_s(ag), float64(-16)), float64(8))
n:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 176037
	i = Fn22911(m, 83102656)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176038
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = S
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 176039
	q = Fn22911(m, 83429568)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	am = base.I32_div_s(q-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = an
	K = q
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return K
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
i:
	O = base.F64_mul(c, float64(0.5))
	goto j
k:
	T = f << 1
	if uint64(A) < uint64(T) {
		goto o
	}
	if T == A {
		goto p
	}
	Q = e
q:
	d = Q
	goto c
o:
	H = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	if y == 0 {
		goto r
	}
	U = f&4503599627370495 | 4503599627370496
	n = y
s:
	if H != 0 {
		goto t
	}
	C = j << 12
	o = 0
u:
	if C < 0 {
		goto v
	}
	C = C << 1
	o = o + -1
	goto u
p:
	Q = base.F64_mul(e, float64(0))
	goto q
r:
	B = f << 12
	l = 0
w:
	if !(B < 0) {
		B = B << 1
		l = l + -1
		goto w
	}
	U = f << (uint(base.I64_extend_i32_u(1-l)) % 64)
	n = l
	goto s
f:
	if n < p {
		goto x
	}
	I = p
y:
	r = U
	z = n
z:
	g = r - V
	if z <= p {
		goto A
	}
	if -1 < g {
		goto B
	}
	Y = r
C:
	r = Y << 1
	z = z + -1
	goto z
v:
	V = j << (uint(base.I64_extend_i32_u(1-o)) % 64)
	p = o
	goto f
t:
	V = j&4503599627370495 | 4503599627370496
	p = H
	goto f
x:
	I = n
	goto y
g:
	k = W
	h = I
D:
	if 4503599627370495 < uint64(k) {
		goto E
	}
	k = k << 1
	h = h + -1
	goto D
F:
	if g != 0 {
		W = g
		goto g
	}
	d = base.F64_mul(e, float64(0))
	goto c
B:
	if g != 0 {
		Y = g
		goto C
	}
	d = base.F64_mul(e, float64(0))
	goto c
A:
	if -1 < g {
		goto F
	}
	W = r
	goto g
E:
	if 0 < h {
		goto G
	}
	X = int64(uint64(k) >> (uint(base.I64_extend_i32_u(1-h)) % 64))
H:
	d = base.F64_reinterpret_i64(X | f&int64(-9223372036854775807-1))
	goto c
G:
	X = k + -4503599627370496 | base.I64_extend_i32_u(h)<<52
	goto H
l:
	R = base.F64_add(c, d)
	goto m
}
func Fn20929(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var o, p, b, q, i, j, r, d, s, k, t, l, g, u, e, v int32
	var w, x, y, z, c, A, B, C, D, E, f, F, G, H, I, J int32
	var K, L int32
	var h, n float64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 180500
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l3 == o {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180501
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	d = Fn20479(m, l3, j, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180502
	h = base.F64_convert_i32_s(r)
	k = Fn13684(m, l2, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180503
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	g = Fn12086(m, d, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180506
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	e = Fn12079(m, g, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180508
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+120))
	m.T0[y].(func(*base.Module, int32, int32))(m, e, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180509
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn12007(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180510
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180511
	Fn12013(m, c, l2, float64(0))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180512
	n = float64(0)
	Fn12015(m, c, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180513
	Fn12015(m, c, float64(0), h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180514
	Fn12015(m, c, l2, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180515
	f = Fn12079(m, d, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180517
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+120))
	m.T0[I].(func(*base.Module, int32, int32))(m, f, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn21027(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, r, e, s, t, u, c, v, h, w, x int32
	var y, z, A, B, C, D, f, E, F, G, H, i, I, j, k, J int32
	var K, L, N, O, P, Q, R, S, T, U, l, g, V, W, X, Y int32
	var Z int32
	_, _, _ = n, J, L
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44830
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	d = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44831
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44833
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+224))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44834
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44835
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+108))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44836
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+104))
	f = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44838
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-1403) < 2 {
		j = f
		goto e
	}
	i = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
e:
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44839
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	J = Fn1723(m, d, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44840
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	L = Fn1586(m, d, 57600)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44835
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44841
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	g = Fn1854(m, d, l, U+-1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44843
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	W = Fn21016(m, g)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Y
		m.G0 = b + 32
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
}
func Fn21176(m *base.Module) int32 {
	a := m.M
	var t, u, b, n, o, e, v, f, w, p, x, y, g, z, A, h int32
	var B, C, i, D, E, j, c, F, G, H, k, I, d, J, K, L int32
	var l, N, O, P, Q, q, r int32
	var s int64
	_ = t
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = *(*int32)(unsafe.Add(a, _consts[233]))
	if o != 0 {
		q = n
		r = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5997
	e = Fn5123(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5998
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = Fn5127(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5999
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	p = Fn5133(m, e, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6000
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	y = *(*int32)(unsafe.Add(a, _consts[234]))
	g = Fn5102(m, y, 2, p, 0, -1, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	A = *(*int32)(unsafe.Add(a, _consts[235]))
	h = Fn5119(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6002
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn5103(m, e, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6003
	i = Fn5115(m, 110)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6004
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn5103(m, h, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6005
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	c = Fn5107(m, j, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6006
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn5109(m, c, 9, 14)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6007
	Fn5109(m, c, 32, 33)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6008
	k = Fn5120(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6009
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	d = Fn5134(m, k, -536870870)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6010
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	Fn5103(m, i, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6011
	Fn5103(m, k, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6012
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l = Fn5124(m, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6013
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn5103(m, d, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6014
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn5103(m, l, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[233])) = g
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Q
	r = g
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 48
	return r
a:
	return 0
}
func Fn21415(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, r, d, s, t, i, u, v, w, c, e, x, j int32
	var f, y, g, z, k, A, l, B, C, D, E, F, G, H, I, J int32
	var h, K, n, L, N, O, P, Q, R, S, T int32
	var U, V int64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93410
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	d = Fn22911(m, 83458952)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93411
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn21417(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93412
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93414
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	Fn21418(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93416
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == j {
		goto b
	}
	Fn21418(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93417
	g = Fn22911(m, 83459992)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93418
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn21419(m, g, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93419
	Fn21420(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	J = base.I32_div_s(l0-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	U = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93421
	h = Fn22911(m, 82673568)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93422
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn4059(m, h, n)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[6]))
		P = *(*int32)(unsafe.Add(a, _consts[7]))
		Q = base.I32_div_s(l0-P, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
		R = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(R)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = h
		S = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 32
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
func Fn21558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, s, d, t, u, v, k, w, c, x, e, y, l int32
	var n, f, z, A, B, i, C, D, E, o, F, G, g, H, I, J int32
	var K, L, h, N, O, P, Q, R, j, S, T, U int32
	_, _, _ = p, D, Q
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if s != 0 {
		goto d
	}
	j = l1
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return j
e:
	Fn22930(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191178
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+128))
	k = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		j = k
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 191179
	c = Fn22911(m, 83464920)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191180
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191181
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y <= 0 {
		goto e
	}
	l = (e + 15) & -4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191182
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191183
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191184
	B = *(*int32)(unsafe.Add(a, _consts[236]))
	i = Fn1572(m, f, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191186
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	D = Fn1626(m, i, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191187
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn1573(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191188
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn21703(m, c, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191190
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+108))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191192
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+100))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, c)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		j = c
		goto c
	}
a:
	return 0
}
func Fn21783(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, b, y, z, c, p, d, q, r, s, g, A, B, t, h int32
	var i, C, j, D, E, e, F, G, H, I, u, J, k, l, K, n int32
	var L, N, f, O, o, P, Q, v, R, S, T, U int32
	_, _, _ = A, D, L
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = z + -1
	if c < w {
		goto d
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91214
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c < q {
		goto e
	}
	r = c - q
	if r < 1 {
		goto f
	}
	s = r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91216
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	A = Fn3413(m, g, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	t = s + -1
	if t != 0 {
		s = t
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91218
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn21740(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91220
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	D = Fn3413(m, j, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = i
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return f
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91227
	o = Fn22911(m, 82571680)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91228
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Q = *(*int32)(unsafe.Add(a, _consts[237]))
	v = Fn21408(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91229
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	Fn1605(m, o, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91230
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91221
	e = Fn3618(m, d, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91222
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if I&-2 == 3942 {
		f = e
		goto c
	}
	u = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if u != 0 {
		f = u
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91224
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	l = Fn21740(m, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91226
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	L = Fn3621(m, n, c, l)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		f = l
		goto c
	}
a:
	return 0
}
func Fn21865(m *base.Module, l0 int32, l1 int32, l2 float32, l3 int32) {
	a := m.M
	var l, n, b, o, p, q, r, g, s, t, u, v, h, w, x, e int32
	var y, z, A, B, c, d, C, D, E int32
	var F, f, i, j, k float32
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 907831532322818
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898726201655296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	Fn21872(m, l0, l, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q
	if base.F32_ne(l2, math.Float32frombits(uint32(0x7f800000))) != 0 {
		goto c
	}
	c = l1
	d = 211388
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn21864(m, l0, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = D
		m.G0 = b + 48
		return
	}
a:
	return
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211372
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	F = *(*float32)(unsafe.Add(a, uint32(l1)+20))
	f = base.F32_sub(l2, F)
	if base.F32_gt(f, float32(0)) == 0 {
		c = l1
		d = 211387
		goto b
	}
	switch l3 {
	case 0:
		goto e
	case 1:
		goto f
	case 2, 5:
	default:
		c = l1
		d = 211377
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211382
	e = Fn22911(m, 83490600)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211383
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	k = float32(0)
	Fn22245(m, e, base.F32_mul(f, float32(0.5)), k, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211384
	Fn21864(m, l0, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211385
	Fn21864(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = e
	d = 211386
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211378
	Fn21864(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 211379
	h = Fn22911(m, 83490600)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211380
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	j = float32(0)
	Fn22245(m, h, f, j, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = h
	d = 211381
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211373
	g = Fn22911(m, 83490600)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211374
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	i = float32(0)
	Fn22245(m, g, f, i, i, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211375
	Fn21864(m, l0, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = l1
	d = 211376
	goto b
}
func Fn22113(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var q, r, b, s, t, e, g, u, v, w, f, h, x, y, z, A int32
	var B, d, C, D, E, F, G, H int32
	var i, c, j, I, k, J, l, K, n, L, o, N, p, O, P, Q float32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 910460052307971
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l1 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211984
	Fn14080(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	*(*float32)(unsafe.Add(a, uint32(l1)+76)) = i
	c = base.F32_mul(i, float32(0.5))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211985
	g = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn14060(m, l1, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211986
	j = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	J = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	Fn14082(m, l1, base.F32_add(l2, c), base.F32_add(c, base.F32_sub(l3, j)), base.F32_sub(I, k), base.F32_sub(base.F32_add(j, J), k))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211987
	Fn14060(m, l1, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211988
	h = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn14060(m, l1, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211989
	l = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	L = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	Fn14087(m, l1, base.F32_add(l2, c), base.F32_add(c, base.F32_sub(l3, l)), base.F32_sub(K, n), base.F32_sub(base.F32_add(l, L), n))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211990
	Fn14060(m, l1, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211992
	Fn14081(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211994
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	P = *(*float32)(unsafe.Add(a, uint32(l0)+64))
	Q = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+100))
	m.T0[E].(func(*base.Module, int32, int32, float32, float32))(m, d, l1, base.F32_add(base.F32_add(l2, P), Q), l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211991
	o = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*float32)(unsafe.Add(a, uint32(l0)+60))
	O = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	Fn14087(m, l1, base.F32_add(l2, c), base.F32_add(c, base.F32_sub(l3, o)), base.F32_sub(N, p), base.F32_sub(base.F32_add(o, O), p))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22200(m *base.Module) {
	a := m.M
	var q, r, b, s, d, t, u, e, v, w, f, x, y, g, z, A int32
	var h, B, C, i, D, E, j, F, G, H, I int32
	var k, l, n, o, p, c float32
	_, _ = q, H
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207753
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	d = Fn22911(m, 83490080)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = float32(0)
	Fn22236(m, d, 0, float32(1), k, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[238])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207755
	e = Fn22911(m, 83490080)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207756
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = float32(0)
	Fn22236(m, e, 0, float32(0.5), l, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[239])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207757
	f = Fn22911(m, 83490080)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207758
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = float32(0)
	Fn22236(m, f, 1, n, float32(1), n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[240])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207759
	g = Fn22911(m, 83490080)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207760
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	o = float32(0)
	Fn22236(m, g, 1, o, float32(0.4), o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[241])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207761
	h = Fn22911(m, 83490080)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	p = float32(0)
	Fn22236(m, h, 1, p, float32(0.4), p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[242])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207763
	i = Fn22911(m, 83490600)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = float32(0)
	Fn22245(m, i, c, c, c, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[243])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207765
	j = Fn22911(m, 83490080)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207766
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn22563(m, j, 2)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = 0
		*(*int32)(unsafe.Add(a, _consts[244])) = j
		I = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn22238(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, o, p, q, r, e, s int32
	var t, u, v, d, w, x, y, z, A, B, C, D, E int32
	var F float32
	_, _, _ = f, l, x
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 910391332831234
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 908690525782016
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	Fn21921(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = -36028799174836225
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211968
	c = Fn22911(m, 83490600)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211969
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*float32)(unsafe.Add(a, uint32(c)+24)) = l3
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211970
	Fn22244(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 211971
	e = Fn22911(m, 83483616)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211973
	F = *(*float32)(unsafe.Add(a, uint32(l1)+20))
	Fn22110(m, e, l3, F, float32(0))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211974
	Fn22244(m, l0, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211975
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83490600)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211976
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*float32)(unsafe.Add(a, uint32(d)+24)) = l2
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211977
	Fn22244(m, l0, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211978
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22244(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 48
	return
}
func Fn22320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, d, o, e, p, q, g, r, h, s, i int32
	var t, u, v, w, x, y, z, c, A, B, C, D, E, F, G, H int32
	var I, J int32
	_, _ = j, B
	j = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197232
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = *(*int32)(unsafe.Add(a, _consts[245]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[245])) = f | 1
	Fn22516(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197233
	d = Fn22911(m, 83496800)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197234
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn22911(m, 83494752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197236
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q <= 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197237
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	r = *(*int32)(unsafe.Add(a, _consts[246]))
	h = 0
	Fn22530(m, e, l0, g, r, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197238
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 886180602183680
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = base.I32_div_s(d-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 197239
	c = Fn22911(m, 83495776)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 197240
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 888852071841792
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[6]))
		F = *(*int32)(unsafe.Add(a, _consts[7]))
		G = base.I32_div_s(c-F, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 48
		return c
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, s, t, c, u, h, i, j, d, e, v int32
	var w, k, x, y, z, A, l, B, C, D, E, F, G, H, I, f int32
	var J, K, L, N, O, P int32
	var n int64
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 853208138252292
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[245]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[245])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[247]))
	if t == s {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198654
	c = Fn22911(m, 83501920)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198655
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198656
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h <= 1 {
		goto b
	}
	i = (l1 + 15) & -4
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198657
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if h == 2 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198658
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198659
	e = Fn22911(m, 83494752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn22554(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = base.I32_div_s(c-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	A = *(*int32)(unsafe.Add(a, _consts[247]))
	if A == k {
		goto g
	}
	l = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
g:
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198662
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	E = *(*int32)(unsafe.Add(a, _consts[249]))
	F = Fn1714(m, d, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(H)
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return c
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198663
	f = Fn22911(m, 83492960)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198664
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	K = *(*int32)(unsafe.Add(a, _consts[248]))
	Fn1605(m, f, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198665
	Fn22925(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22523(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, k, s, t, f, c, u, g, v, d, w, x, y int32
	var h, z, i, A, B, C, D, l, E, F, G, H, I, J, K, n int32
	var L, o, e, N, O, P, Q, R, S, j, T, U int32
	_, _ = p, C
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203513
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	k = *(*int32)(unsafe.Add(a, _consts[250]))
	if k&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[250])) = k | 1
	Fn22571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203515
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[251]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == t {
		goto b
	}
	c = Fn3383(m, f, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 203516
	g = Fn22911(m, 83508832)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203517
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	d = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203518
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203519
	y = *(*int32)(unsafe.Add(a, _consts[252]))
	h = Fn1572(m, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203521
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203523
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[253]))
	C = Fn1572(m, i, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203524
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn1573(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203525
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn1605(m, g, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203526
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, g)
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203529
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if 4294967293 < uint32(K+-8061) {
		o = c
		goto f
	}
	n = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
f:
	e = Fn21890(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 203530
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		j = H
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if 4294967293 < uint32(Q+-8061) {
		j = e
		goto c
	}
	R = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = R
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return j
}
func Fn22719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, f, i, o, p, g, q, r, s, e, t, h, u int32
	var v, c, w, x, y, d, z, A, B, C, D, E, F, G, H, I int32
	var J, j, K, L float32
	_ = A
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208458
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208459
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208460
	J = Fn21897(m, f, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208461
	j = Fn22004(m, f, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208463
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	e = m.T0[s].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208464
	h = Fn22911(m, 83483616)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208465
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208466
	K = *(*float32)(unsafe.Add(a, uint32(e)+20))
	Fn22143(m, h, j, K, base.F32_sub(j, J), 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208467
	c = Fn22911(m, 83472760)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208468
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21896(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208469
	Fn21864(m, c, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208470
	d = Fn22911(m, 83490600)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208471
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	L = *(*float32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*float32)(unsafe.Add(a, uint32(d)+20)) = base.F32_neg(L)
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 208472
	Fn21864(m, c, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 208473
	Fn21864(m, c, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 48
	return c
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
}
func Fn23171(m *base.Module) {
	a := m.M
	var b2, aR, b3, H, aS, aT, b4, aU, b5, aV, af, b6, I, e, k, l int32
	var b, n, r, i, c, aW, b7, b8, aX, ag, b9, ca, s, cb, cc, cd int32
	var ce, j, ah, cf, aY, J, ai, aj, cg, aZ, ak, ch, ci, a0, al, t int32
	var am, cj, a1, ck, cl, a2, an, a3, K, ao, u, cm, a4, a5, a6, a7 int32
	var cn, a8, a9, co, ap, cp, ba, cq, v, bb, aq, ar, bc, L, w, cr int32
	var bd, as, be, bf, at, x, N, cs, ct, O, au, bg, cu, P, bh, cv int32
	var cw, bi, av, cx, cy, y, cz, cA, cB, cC, aw, g, Q, bj, o, cD int32
	var bk, R, ax, ay, cE, bl, az, cF, cG, bm, aA, z, aB, cH, bn, cI int32
	var cJ, bo, aC, bp, S, aD, A, cK, bq, br, bs, bt, cL, bu, bv, cM int32
	var aE, cN, bw, aF, bx, aG, aH, by, bz, bA, aI, bB, T, bC, bD, d int32
	var p, q, B, C, D, f, h, E, bE, cO, bF, U, aJ, aK, cP, bG int32
	var aL, cQ, cR, bH, aM, F, aN, cS, bI, cT, cU, bJ, aO, bK, V, aP int32
	var G, cV, bL, bM, bN, bO, cW, bP, bQ, cX, aQ, cY, bR int32
	var bS, cZ, c0, W, bT, X, Y, c1, c2, c3, c4, c5, bU, bV, c6, c7 int64
	var Z, bW, aa, ab, c8, c9, da, db, dc, bX, bY, dd, ac, bZ, ad, ae int64
	var de, df, dg, dh, di, b0, b1 int64
	_, _, _, _ = b2, cf, cD, cO
	b2 = 0
	bS = *(*int64)(unsafe.Add(a, _consts[254]))
	cZ = base.I64_div_s(bS, int64(2048))
	aR = *(*int32)(unsafe.Add(a, _consts[255]))
	b3 = *(*int32)(unsafe.Add(a, _consts[256]))
	H = aR + b3<<2
	aS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = aT + b4
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	aV = b5 + base.I32_wrap_i64(bS)
	if !(uint32(aU) < uint32(aV)) {
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = aS
		return
	}
	af = base.I32_wrap_i64(cZ) + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 0
	e = I
	k = H
	l = aS
	b = aU
	n = b6
	r = I
	i = I
	c = I
n:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if aW == 0 {
		goto o
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[8]))
	aX = b8 + aW<<3
	ag = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	if ag == b7 {
		goto p
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+12)))
	if b9&240 != 0 {
		goto q
	}
	s = 4
r:
	cb = base.I32_rem_u_s(s+11, s)
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = (s - cb + cc*s + 18) & -8
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah < 0 {
		goto s
	}
	if i == 0 {
		v = e
		bb = ah
		goto t
	}
	cf = 0
	aY = *(*int32)(unsafe.Add(a, _consts[257]))
	c0 = int64(*(*int32)(unsafe.Add(a, _consts[7])))
	W = base.I64_extend_i32_s(i) - c0
	bT = 2048
	X = base.I64_div_s(W, bT)
	J = base.I32_wrap_i64(X)
	ai = aY + J<<1
	Y = base.I64_div_s(W+base.I64_extend_i32_s(e), bT)
	aj = base.I32_wrap_i64(Y)
	if X == Y {
		goto f
	}
	c1 = base.I64_rem_s(W, int64(2048))
	c2 = int64(*(*int16)(unsafe.Add(a, uint32(ai))))
	if c1+1 != c2 {
		goto f
	}
	cg = 0
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(cg)
f:
	if aj <= J+1 {
		goto u
	}
	aZ = J ^ -1 + aj
	ak = J<<1 + 2
v:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[257]))
	*(*uint16)(unsafe.Add(a, uint32(ci+ak))) = uint16(ch)
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		ak = ak + 2
		goto v
	}
u:
	if X != Y {
		goto w
	}
	c3 = int64(*(*int16)(unsafe.Add(a, uint32(ai))))
	if W-X<<11+1 != c3 {
		goto x
	}
w:
	al = 0
	t = i + e
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	cj = *(*int32)(unsafe.Add(a, _consts[254]))
	a1 = am + cj
	if uint32(a1) <= uint32(t) {
		K = al
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if ck != 0 {
		an = t
		a3 = 1
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a2 = t + cl
	c4 = base.I64_div_s(base.I64_extend_i32_s(a2)-base.I64_extend_i32_s(am), int64(2048))
	an = a2
	a3 = base.B2i32(c4 == Y)
y:
	if a3 == 0 {
		K = al
		goto b
	}
	if uint32(a1) <= uint32(an) {
		K = al
		goto b
	}
	c5 = base.I64_rem_s(base.I64_extend_i32_s(an)-base.I64_extend_i32_s(am), int64(2048))
	K = base.I32_wrap_i64(c5) + 1
b:
	*(*uint16)(unsafe.Add(a, uint32(aY+aj<<1))) = uint16(K)
x:
	if e == 0 {
		goto z
	}
	base.MemoryCopy(m, c, i, e)
z:
	if e < 1 {
		goto A
	}
	ao = 0
	u = c
B:
	if uint32(u) < uint32(ao) {
		ap = ao
		goto g
	}
	cm = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	bU = base.I64_extend_i32_s(u) - base.I64_extend_i32_s(a4)
	bV = base.I64_div_s(bU, int64(2048))
	a5 = base.I32_wrap_i64(bU - bV<<11)
	a6 = base.I32_wrap_i64(bV)
	a7 = a4 + a6<<11 + 2048
	cn = *(*int32)(unsafe.Add(a, _consts[257]))
	a8 = cn + a6<<1
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(a8))))
	if a9 == cm {
		goto C
	}
	if a9+-1 <= a5 {
		ap = a7
		goto g
	}
C:
	co = a5 + 1
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(co)
	ap = a7
g:
	cp = Fn23156(m, u)
	a = m.M
	ba = u + cp
	if uint32(ba) < uint32(c+e) {
		ao = ap
		u = ba
		goto B
	}
A:
	Fn25578(m, i, c, e)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	v = 0
	bb = cq
t:
	aq = 0
	if bb == aq {
		d = v
		p = k
		q = l
		B = b
		C = n
		D = r
		f = aq
		h = c
		E = j
		goto a
	}
	if uint32(b) < uint32(r) {
		d = v
		p = k
		q = l
		B = b
		C = n
		D = r
		f = aq
		h = c
		E = j
		goto a
	}
	ar = 0
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	c6 = base.I64_div_s(base.I64_extend_i32_s(b)-base.I64_extend_i32_s(L), int64(2048))
	w = base.I32_wrap_i64(c6)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bc+w))))
	if cr&12 == ar {
		goto D
	}
	d = v
	p = k
	q = l
	B = b
	C = n
	D = L + w<<11 + 2048
	f = ar
	h = c
	E = j
a:
	bE = B + E
	if uint32(bE) < uint32(aV) {
		e = d
		k = p
		l = q
		b = bE
		n = C
		r = D
		i = f
		c = h
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = q
	if f == 0 {
		goto E
	}
	cO = 0
	bF = *(*int32)(unsafe.Add(a, _consts[257]))
	dd = int64(*(*int32)(unsafe.Add(a, _consts[7])))
	ac = base.I64_extend_i32_s(f) - dd
	bZ = 2048
	ad = base.I64_div_s(ac, bZ)
	U = base.I32_wrap_i64(ad)
	aJ = bF + U<<1
	ae = base.I64_div_s(ac+base.I64_extend_i32_s(d), bZ)
	aK = base.I32_wrap_i64(ae)
	if ad == ae {
		goto h
	}
	de = base.I64_rem_s(ac, int64(2048))
	df = int64(*(*int16)(unsafe.Add(a, uint32(aJ))))
	if de+1 != df {
		goto h
	}
	cP = 0
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(cP)
h:
	if aK <= U+1 {
		goto F
	}
	bG = U ^ -1 + aK
	aL = U<<1 + 2
G:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[257]))
	*(*uint16)(unsafe.Add(a, uint32(cR+aL))) = uint16(cQ)
	bH = bG + -1
	if bH != 0 {
		bG = bH
		aL = aL + 2
		goto G
	}
F:
	if ad != ae {
		goto H
	}
	dg = int64(*(*int16)(unsafe.Add(a, uint32(aJ))))
	if ac-ad<<11+1 != dg {
		goto I
	}
H:
	aM = 0
	F = f + d
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	cS = *(*int32)(unsafe.Add(a, _consts[254]))
	bI = aN + cS
	if uint32(bI) <= uint32(F) {
		V = aM
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if cT != 0 {
		aO = F
		bK = 1
		goto J
	}
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bJ = F + cU
	dh = base.I64_div_s(base.I64_extend_i32_s(bJ)-base.I64_extend_i32_s(aN), int64(2048))
	aO = bJ
	bK = base.B2i32(dh == ae)
J:
	if bK == 0 {
		V = aM
		goto c
	}
	if uint32(bI) <= uint32(aO) {
		V = aM
		goto c
	}
	di = base.I64_rem_s(base.I64_extend_i32_s(aO)-base.I64_extend_i32_s(aN), int64(2048))
	V = base.I32_wrap_i64(di) + 1
c:
	*(*uint16)(unsafe.Add(a, uint32(bF+aK<<1))) = uint16(V)
I:
	if d == 0 {
		goto K
	}
	base.MemoryCopy(m, h, f, d)
K:
	if d < 1 {
		goto L
	}
	aP = 0
	G = h
M:
	if uint32(G) < uint32(aP) {
		aQ = aP
		goto i
	}
	cV = 0
	bL = *(*int32)(unsafe.Add(a, _consts[7]))
	b0 = base.I64_extend_i32_s(G) - base.I64_extend_i32_s(bL)
	b1 = base.I64_div_s(b0, int64(2048))
	bM = base.I32_wrap_i64(b0 - b1<<11)
	bN = base.I32_wrap_i64(b1)
	bO = bL + bN<<11 + 2048
	cW = *(*int32)(unsafe.Add(a, _consts[257]))
	bP = cW + bN<<1
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(bP))))
	if bQ == cV {
		goto N
	}
	if bQ+-1 <= bM {
		aQ = bO
		goto i
	}
N:
	cX = bM + 1
	*(*uint16)(unsafe.Add(a, uint32(bP))) = uint16(cX)
	aQ = bO
i:
	cY = Fn23156(m, G)
	a = m.M
	bR = G + cY
	if uint32(bR) < uint32(h+d) {
		aP = aQ
		G = bR
		goto M
	}
L:
	Fn25578(m, f, h, d)
	a = m.M
E:
	return
o:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = ce
	goto e
p:
	cd = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	j = cd
	goto e
q:
	ca = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	s = ca
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = ah & 2147483647
	if n != 0 {
		bz = e
		bA = k
		aI = l
		bB = n
		T = i
		goto O
	}
	g = e
	Q = k
	bj = l
	o = i
P:
	if g == 0 {
		aF = o
		goto Q
	}
	cD = 0
	bk = *(*int32)(unsafe.Add(a, _consts[257]))
	c7 = int64(*(*int32)(unsafe.Add(a, _consts[7])))
	Z = base.I64_extend_i32_s(o) - c7
	bW = 2048
	aa = base.I64_div_s(Z, bW)
	R = base.I32_wrap_i64(aa)
	ax = bk + R<<1
	ab = base.I64_div_s(Z+base.I64_extend_i32_s(g), bW)
	ay = base.I32_wrap_i64(ab)
	if aa == ab {
		goto j
	}
	c8 = base.I64_rem_s(Z, int64(2048))
	c9 = int64(*(*int16)(unsafe.Add(a, uint32(ax))))
	if c8+1 != c9 {
		goto j
	}
	cE = 0
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(cE)
j:
	if ay <= R+1 {
		goto R
	}
	bl = R ^ -1 + ay
	az = R<<1 + 2
S:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[257]))
	*(*uint16)(unsafe.Add(a, uint32(cG+az))) = uint16(cF)
	bm = bl + -1
	if bm != 0 {
		bl = bm
		az = az + 2
		goto S
	}
R:
	if aa != ab {
		goto T
	}
	da = int64(*(*int16)(unsafe.Add(a, uint32(ax))))
	if Z-aa<<11+1 != da {
		goto U
	}
T:
	aA = 0
	z = o + g
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	cH = *(*int32)(unsafe.Add(a, _consts[254]))
	bn = aB + cH
	if uint32(bn) <= uint32(z) {
		S = aA
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if cI != 0 {
		aC = z
		bp = 1
		goto V
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bo = z + cJ
	db = base.I64_div_s(base.I64_extend_i32_s(bo)-base.I64_extend_i32_s(aB), int64(2048))
	aC = bo
	bp = base.B2i32(db == ab)
V:
	if bp == 0 {
		S = aA
		goto d
	}
	if uint32(bn) <= uint32(aC) {
		S = aA
		goto d
	}
	dc = base.I64_rem_s(base.I64_extend_i32_s(aC)-base.I64_extend_i32_s(aB), int64(2048))
	S = base.I32_wrap_i64(dc) + 1
d:
	*(*uint16)(unsafe.Add(a, uint32(bk+ay<<1))) = uint16(S)
U:
	if g == 0 {
		goto W
	}
	base.MemoryCopy(m, c, o, g)
W:
	if g < 1 {
		goto X
	}
	aD = 0
	A = c
Y:
	if uint32(A) < uint32(aD) {
		aE = aD
		goto k
	}
	cK = 0
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	bX = base.I64_extend_i32_s(A) - base.I64_extend_i32_s(bq)
	bY = base.I64_div_s(bX, int64(2048))
	br = base.I32_wrap_i64(bX - bY<<11)
	bs = base.I32_wrap_i64(bY)
	bt = bq + bs<<11 + 2048
	cL = *(*int32)(unsafe.Add(a, _consts[257]))
	bu = cL + bs<<1
	bv = int32(*(*int16)(unsafe.Add(a, uint32(bu))))
	if bv == cK {
		goto Z
	}
	if bv+-1 <= br {
		aE = bt
		goto k
	}
Z:
	cM = br + 1
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(cM)
	aE = bt
k:
	cN = Fn23156(m, A)
	a = m.M
	bw = A + cN
	if uint32(bw) < uint32(c+g) {
		aD = aE
		A = bw
		goto Y
	}
X:
	Fn25578(m, o, c, g)
	a = m.M
	aF = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = bj
	bx = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	aG = 0
	aH = Q + 12
	by = *(*int32)(unsafe.Add(a, uint32(aH)))
	if by == aG {
		g = aG
		Q = aH
		bj = bx
		o = aF
		goto P
	}
	bz = aG
	bA = aH
	aI = bx
	bB = by
	T = aF
O:
	if T != 0 {
		goto aa
	}
	bC = aI
ab:
	if T != 0 {
		goto ac
	}
	bD = b
ad:
	d = bz + j
	p = bA
	q = aI + j
	B = b
	C = bB + -1
	D = r
	f = bD
	h = bC
	E = j
	goto a
D:
	bd = w + 1
	if af < bd {
		goto ae
	}
	as = af
af:
	be = 1
	bf = *(*int32)(unsafe.Add(a, _consts[257]))
	at = bf + w<<(uint(be)%32) + 2
	x = w
ag:
	N = x + 1
	if N < af {
		goto ah
	}
	O = as + -1
	au = as
l:
	bg = 11
	cu = int32(*(*int16)(unsafe.Add(a, uint32(bf+O<<1))))
	P = L + O<<(uint(bg)%32) + cu + -1
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if bh == 0 {
		goto ai
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	bi = cw + bh<<3
	av = *(*int32)(unsafe.Add(a, uint32(bi)+32))
	if av == cv {
		goto aj
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(av)+12)))
	if cx&240 != 0 {
		goto ak
	}
	y = 4
al:
	cz = base.I32_rem_u_s(y+11, y)
	cA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aw = (y - cz + cA*y + 18) & -8
m:
	d = v
	p = k
	q = l
	B = P
	C = n
	D = L + au<<(uint(bg)%32)
	f = ar
	h = c
	E = aw
	goto a
ae:
	as = bd
	goto af
am:
	O = x
	au = N
	goto l
ah:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bc+be+x))))
	if cs&12 != 0 {
		O = x
		au = N
		goto l
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if ct != 0 {
		at = at + 2
		x = N
		goto ag
	}
	goto am
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aw = cC
	goto m
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	aw = cB
	goto m
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(av)+8))
	y = cy
	goto al
aa:
	bC = c
	goto ab
ac:
	bD = T
	goto ad
}
func Fn24174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, h, u, v, w, i, c, x, y, z, j int32
	var A, k, f, B, d, C, g, D, E, e, F, G, H, l, I, J int32
	var K, n, o, L, N, O, P, Q, R int32
	var S int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39771
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = int32(*(*uint8)(unsafe.Add(a, _consts[258])))
	if s&1 != 0 {
		goto e
	}
	Fn24110(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39772
	h = 0
	u = *(*int32)(unsafe.Add(a, _consts[259]))
	Fn24093(m, l2, h, h, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39773
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39774
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w <= 0 {
		goto c
	}
	i = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39776
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if 4294967293 < uint32(z+-2533) {
		k = c
		goto f
	}
	j = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
f:
	f = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39777
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	S = int64(*(*int32)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39778
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39779
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn23673(m, l1, S)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 39780
	d = Fn22911(m, 83686488)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39781
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	g = Fn22911(m, 82646704)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39782
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E <= 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39784
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if 4294967293 < uint32(H+-2533) {
		n = e
		goto d
	}
	l = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto d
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
d:
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 39785
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn3617(m, g, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = base.I32_div_s(d-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return d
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
func Fn24201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, s, t, u, v, w, x, y, d, z int32
	var f, g, A, B, C, e, D, h, i, E, F, G, H, j, I, k int32
	var J, K, L, N, O, P, Q, c, R, S int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l0 == l {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if l1 == 0 {
		goto b
	}
	if base.B2i32(r&-2 == 738) == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if base.B2i32(u&-2 == 738) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 31064
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(x+v<<3)+16))
	if base.B2i32(y&-2 == 738) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31065
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	f = l0
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 31066
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if base.B2i32(C&-2 == 738) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31067
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = l1
i:
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = base.B2i32(i < g) - base.B2i32(g < i)
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return c
d:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 31068
	E = Fn24207(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31069
	G = Fn24207(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31070
	j = Fn24209(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31071
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn24209(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31072
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	K = Fn24459(m, j, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto c
f:
	d = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31065
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto d
	}
	f = d
	goto g
a:
	return 0
h:
	e = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31067
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto d
	}
	h = e
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31073
	N = Fn24462(m, 2, l0, l1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		c = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31074
	P = Fn24462(m, 2, l1, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = base.B2i32(P != 0)
	goto c
}
func Fn24226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, l, y, z, h, f, c, n, g, o, A, B, C int32
	var D, p, E, i, d, j, F, G, H, q, I, r, s, J, K, L int32
	var N, O, e, t, P, k, Q, u, R, S int32
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30102
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	l = *(*int32)(unsafe.Add(a, _consts[260]))
	if l&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[260])) = l | 1
	Fn24220(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30103
	if l0 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z <= l1 {
		k = 0
		goto f
	}
	h = l1
	f = l1 << 2
	c = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30104
	if base.B2i32(-1 < l1) == 0 {
		goto c
	}
	n = (l0+15)&-4 + f
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		e = c
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(o+A<<3)+16))
	if uint32(B+-2475) < 4294967294 {
		e = c
		goto d
	}
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30107
	d = c
	j = g
i:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if 4294967293 < uint32(H+-2475) {
		r = j
		goto j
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
j:
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30109
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J <= h {
		goto c
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	O = base.I32_div_s(d-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4+f))) = s
	e = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30103
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	t = h + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t < P {
		h = t
		f = f + 4
		c = e
		goto g
	}
	k = e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	if k != 0 {
		goto k
	}
	u = l0
l:
	return u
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
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30105
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(o+C<<3)+72))
	p = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30107
	if i == 0 {
		goto b
	}
	d = p
	j = i
	goto i
k:
	u = k
	goto l
}
func Fn24417(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, q, r, s, t, e, u, v, w, x, c int32
	var y, z, A, B, C, D, E, F, G, f, H, g, i, I, J, K int32
	var L, N, h, j, O, P, Q, R, S, T, U, V, W int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 121461675130884
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	d = Fn22911(m, 83682392)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 28281
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn24126(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 28282
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 28283
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+104))
	e = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 28285
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+224))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 28286
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 28287
	z = *(*int32)(unsafe.Add(a, _consts[8]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 28288
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	f = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 28289
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 28291
	if g != 0 {
		goto f
	}
	h = 0
c:
	j = Fn24229(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 28292
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn24127(m, d, i, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 28287
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+108))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto e
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return d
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
f:
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-1) < 2 {
		h = g
		goto c
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = L
	goto c
}
func Fn24484(m *base.Module) {
	a := m.M
	var y, z, b, A, B, C, d, D, E, F, G, H, I, J, K, L int32
	var N, l, e, O, f, g, n, o, p, P, q, Q, R, h, S, r int32
	var T, U, V, W, X, Y, Z, s, i, aa, j, k, t, u, v, ab int32
	var w, ac, ad, x, ae, c, af, ag, ah, ai, aj, ak int32
	var al, am int64
	_, _ = y, ai
	y = 0
	z = m.G0
	b = z - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 137387413864448
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = Fn25510(m, 82575928)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = Fn22907(m, B, 12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[261]))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	F = *(*int32)(unsafe.Add(a, _consts[262]))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = F
	G = *(*int32)(unsafe.Add(a, _consts[263]))
	*(*int32)(unsafe.Add(a, uint32(b+56))) = G
	al = *(*int64)(unsafe.Add(a, _consts[264]))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = al
	H = *(*int32)(unsafe.Add(a, _consts[265]))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = H
	am = *(*int64)(unsafe.Add(a, _consts[266]))
	*(*int64)(unsafe.Add(a, uint32(b+72))) = am
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	K = *(*int32)(unsafe.Add(a, _consts[267]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int32)(unsafe.Add(a, _consts[268]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = N - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + 32
	if l < 1 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = O
	n = l
c:
	o = 4
	p = g + o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	q = n + -1
	if q != 0 {
		f = f + o
		g = p
		n = q
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[269])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 31989
	Q = Fn25510(m, 82575928)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Fn22907(m, Q, 6)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 16
	T = *(*int32)(unsafe.Add(a, _consts[270]))
	*(*int32)(unsafe.Add(a, uint32(b+r))) = T
	U = *(*int32)(unsafe.Add(a, _consts[271]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = U
	V = *(*int32)(unsafe.Add(a, _consts[272]))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, _consts[273]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	X = *(*int32)(unsafe.Add(a, _consts[274]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[275]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	Z = m.G0
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = Z - r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	if s < 1 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = (h + 15) & -4
	k = aa
	t = s
e:
	u = 4
	v = k + u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	w = t + -1
	if w != 0 {
		j = j + u
		k = v
		t = w
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, _consts[276])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 31990
	ac = Fn25510(m, 82575928)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = Fn22907(m, ac, 6)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		c = (x + 15) & -4
		*(*int64)(unsafe.Add(a, uint32(c))) = 0
		af = *(*int32)(unsafe.Add(a, _consts[277]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
		ag = *(*int32)(unsafe.Add(a, _consts[278]))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
		ah = *(*int32)(unsafe.Add(a, _consts[279]))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
		ai = 0
		*(*int32)(unsafe.Add(a, _consts[280])) = x
		aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
		*(*int32)(unsafe.Add(a, _consts[0])) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[281]))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
		m.G0 = b + 96
		return
	}
a:
	return
}
