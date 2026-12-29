package p121

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p120"
	"math"
	"unsafe"
)

func Fn277(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, e, n, o, p, q int32
	_, _ = f, p
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163624
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 82503560)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163625
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn325(m, c, -2147483648)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163626
	d = Fn22911(m, 82503560)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn325(m, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163628
	e = Fn22911(m, 82503560)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn325(m, e, 1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 0
		*(*int32)(unsafe.Add(a, _consts[3])) = e
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 702755433873408
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = c | 1
	Fn277(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, b, v, n, w, x, d, g, e, y, z, A, c, B, o int32
	var p, h, C, D, q, f, i, E, F, G, j, H, I, k, J, K int32
	var L, r, N, O, s, P, Q, l, R, S, T, U int32
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104125
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	if n&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = n | 1
	Fn253(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	d = x
	g = l2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104127
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	c = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, e, l1, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104128
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o < 0 {
		goto e
	}
	if o == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104133
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if d == 0 {
		goto b
	}
	h = Fn257(m, d, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104135
	if f == q {
		goto b
	}
	i = D + g
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+100))
	j = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104136
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if I < 0 {
		d = h
		g = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104137
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn22911(m, 82503560)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104138
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn294(m, k, i-l2, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = k
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return s
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104129
	l = Fn22911(m, 82587408)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104130
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn1605(m, l, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104131
	Fn22925(m, l)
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
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104139
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if r&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = r | 1
	Fn277(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	s = O
	goto g
}
func Fn325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, c, d, j, e, k, f, l, n int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163620
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = d | 1
	Fn277(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163621
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = e | 1
	Fn253(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163622
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn294(m, l0, l1, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, j, v, w, x, d, y, z, A, e, f int32
	var B, C, D, E, l, F, n, G, g, H, I, J, K, o, L, p int32
	var k, h, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z int32
	var aa, ab, i, ac int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 118965
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if t&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118966
	j = Fn24864(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118967
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	w = Fn24810(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118969
	if j == 0 {
		goto b
	}
	d = Fn24719(m, j, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118970
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	z = Fn24913(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z + l4
g:
	if e < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 118971
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118972
	f = Fn24721(m, d, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118974
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if E&-2 == 5442 {
		n = f
		goto h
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
h:
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if G <= e {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 118975
	g = Fn24721(m, d, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118977
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if K&-2 == 5442 {
		p = g
		goto i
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
	p = o
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118979
	k = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	h = Fn24729(m, k, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		goto j
	}
	c = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118981
	T = Fn24908(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118982
	V = Fn24893(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		i = c
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118983
	X = Fn24908(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 118984
	Z = Fn1073(m, c, l1, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		e = e + l4
		goto g
	}
	i = c
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	m.G0 = b + 32
	return i
a:
	return 0
d:
	i = 0
	goto c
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
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if uint32(Q+-5333) < 2 {
		c = h
		goto e
	}
	R = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto e
}
func Fn1212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, A, B, c, h, k, l, n, C, i, o, p, q int32
	var D, j, r, s, t, E, u, v, w, F, G, H, I int32
	var d, e, J, f, K, g float64
	_ = x
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 115218
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if A&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115219
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115220
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115221
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(h)+16))
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto e
	}
	n = base.I32_trunc_sat_f64_s(d)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115222
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115223
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= 0 {
		goto b
	}
	i = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	e = *(*float64)(unsafe.Add(a, uint32(h)+24))
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto g
	}
	q = base.I32_trunc_sat_f64_s(e)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115224
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115225
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(j)+16))
	f = base.F64_add(d, J)
	if base.F64_lt(base.F64_abs(f), float64(2.147483648e+09)) == 0 {
		goto i
	}
	t = base.I32_trunc_sat_f64_s(f)
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 115226
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	K = *(*float64)(unsafe.Add(a, uint32(j)+24))
	g = base.F64_add(e, K)
	if base.F64_lt(base.F64_abs(g), float64(2.147483648e+09)) == 0 {
		goto k
	}
	w = base.I32_trunc_sat_f64_s(g)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 115227
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F <= 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return
c:
	return
b:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.F64_gt(d, float64(0)) != 0 {
		goto m
	}
	k = -2147483648
n:
	if base.F64_ne(d, d) != 0 {
		goto o
	}
	l = k
p:
	n = l
	goto f
m:
	k = 2147483647
	goto n
o:
	l = 0
	goto p
g:
	if base.F64_gt(e, float64(0)) != 0 {
		goto q
	}
	o = -2147483648
r:
	if base.F64_ne(e, e) != 0 {
		goto s
	}
	p = o
t:
	q = p
	goto h
q:
	o = 2147483647
	goto r
s:
	p = 0
	goto t
i:
	if base.F64_gt(f, float64(0)) != 0 {
		goto u
	}
	r = -2147483648
v:
	if base.F64_ne(f, f) != 0 {
		goto w
	}
	s = r
x:
	t = s
	goto j
u:
	r = 2147483647
	goto v
w:
	s = 0
	goto x
k:
	if base.F64_gt(g, float64(0)) != 0 {
		goto y
	}
	u = -2147483648
z:
	if base.F64_ne(g, g) != 0 {
		goto A
	}
	v = u
B:
	w = v
	goto l
y:
	u = 2147483647
	goto z
A:
	v = 0
	goto B
}
func Fn1299(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119076
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 82548928)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119077
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[13])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119078
	f = Fn22911(m, 82548928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119079
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119080
	g = Fn22911(m, 82548928)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119081
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[17])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119082
	h = Fn22911(m, 82548928)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119083
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[19])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119084
	i = Fn22911(m, 82548928)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119085
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[20]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[21])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 119086
	c = Fn22911(m, 82548928)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119087
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[23])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 119088
	Z = Fn25510(m, 82548928)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[13]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[24])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[15]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[19]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[21]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1308(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134518
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 82549808)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134519
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[26])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134520
	f = Fn22911(m, 82549808)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134521
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[27]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134522
	g = Fn22911(m, 82549808)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134523
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[29]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[30])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134524
	h = Fn22911(m, 82549808)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134525
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[31]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[32])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134526
	i = Fn22911(m, 82549808)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134527
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[33]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[34])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 134528
	c = Fn22911(m, 82549808)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134529
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[35]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[36])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134530
	Z = Fn25510(m, 82549808)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[26]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[37])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[28]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[30]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[32]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[34]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1311(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120811
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 82550128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[39])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120813
	f = Fn22911(m, 82550128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[40]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[41])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120815
	g = Fn22911(m, 82550128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[42]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[43])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120817
	h = Fn22911(m, 82550128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120818
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[45])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120819
	i = Fn22911(m, 82550128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120820
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[46]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[47])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120821
	c = Fn22911(m, 82550128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120822
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[48]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[49])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120823
	Z = Fn25510(m, 82550128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[39]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[50])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[41]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[43]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[45]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[47]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, o, e, v, c, w, x, k, y, p, q, d, f, l, g int32
	var z, A, B, C, D, E, r, h, F, G, H, I, J, s, K, n int32
	var t, L, i, j, N, O int32
	u = m.G0
	b = u - 48
	m.G0 = b
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if l0 == l1 {
		i = o
		j = e
		goto c
	}
	if l1 != 0 {
		goto e
	}
	i = 0
	j = e
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 48
	return i
d:
	Fn22930(m)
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
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 306
	v = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 307
	x = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if k == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if w != y {
		i = 0
		j = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 308
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	p = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = -1
	d = c
	f = 0
	l = p
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	g = q + 1
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g < z {
		goto g
	}
	t = 1
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = t
	j = L
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 310
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A <= g {
		goto d
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32((d+13)&-2+f))))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 311
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 56715043143680
	C = Fn1738(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 312
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == E {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 313
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F <= g {
		goto d
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32((h+13)&-2+f))))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 314
	H = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 56715043143680
	I = Fn1738(m, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if (I^C)&65535 != 0 {
		t = H
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 308
	K = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 266287972353
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if n == K {
		goto b
	}
	q = g
	d = n
	f = f + 2
	l = s
	goto f
a:
	return 0
}
func Fn1763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, p, b, q, r, s, t, e, u, v, k, f, w, x, l, n int32
	var y, z, g, A, B, C, D, E, F, G, o, H, I, J, h, K int32
	var L, N, O, P, c, Q, i, R, S, T, U, V, W, d, X, Y int32
	var Z, aa, ab int32
	_, _ = V, Y
	j = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 29002
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29003
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+104))
	e = m.T0[t].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29005
	v = 0
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if e == v {
		goto b
	}
	f = Fn2525(m, e, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29007
	x = 0
	l = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if f == x {
		goto b
	}
	n = Fn2526(m, f, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29008
	Fn1635(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29009
	g = Fn22907(m, 82491528, 8192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = base.I32_div_s(l0-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29010
	F = Fn2476(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = base.I32_div_s(l0-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29011
	h = Fn22907(m, 82491784, 1024)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = base.I32_div_s(l0-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29012
	c = Fn2491(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = base.I32_div_s(l0-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29013
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29014
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = Fn2463(m, c, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29015
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29016
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = Fn2463(m, d, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 32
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
a:
	return
}
func Fn2920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, j, k, l, n, o, p, c, q, r int32
	var s int32
	_, _, _ = f, k, o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52936
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = e | 1
	Fn2921(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52937
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	k = Fn4162(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52938
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	o = Fn4162(m, l1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52939
	c = Fn22911(m, 82623760)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52940
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn2922(m, c, l0, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn2921(m *base.Module) {
	a := m.M
	var h, i, b, j, c, k, l, d, e, n, o, p, f, g, q, r int32
	var s int32
	_, _ = l, p
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53175
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, _consts[55]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = c | 1
	Fn2870(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53176
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	n = Fn2920(m, e, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53177
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	q = Fn2920(m, g, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[61])) = q
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 227439993159680
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = c | 1
	Fn2921(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn3261(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, x, b, y, k, l, c, z, A, B, n, C, D, f, E, F int32
	var G, o, p, d, H, q, I, J, r, K, L, g, N, O, P, s int32
	var Q, R, S, t, T, U, V, u, v, e, W, X, Y, w, Z, aa int32
	var h, ab, ac, i, ad, ae, af, ag int32
	_, _, _, _, _ = E, G, N, V, ab
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 239238268321795
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l0 == j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55703
	c = Fn3383(m, l0, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55705
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		f = j
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if base.B2i32(uint32(n+-809) < 3091)&base.B2i32(uint32(n+-3896) < 4294964241) != 0 {
		f = c
		goto b
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
b:
	E = Fn3462(m, l0, l, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55706
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	d = Fn3383(m, l0, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55708
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = 0
	if d == q {
		g = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if base.B2i32(uint32(r+-809) < 3091)&base.B2i32(uint32(r+-3896) < 4294964241) != 0 {
		g = d
		goto c
	}
	K = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
c:
	N = Fn3462(m, l0, p, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55709
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	Q = Fn3917(m, l0, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55710
	S = 0
	t = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	T = Fn3917(m, l0, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55711
	V = 0
	u = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	v = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	e = Fn3383(m, l0, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55713
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		h = S
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(X+Y<<3)+16))
	if base.B2i32(uint32(w+-809) < 3091)&base.B2i32(uint32(w+-3896) < 4294964241) != 0 {
		h = e
		goto e
	}
	Z = Fn25607(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
e:
	ab = Fn3462(m, l0, v, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 55714
	i = Fn22911(m, 82632800)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55715
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn3130(m, i, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	m.G0 = b + 32
	return i
f:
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
	return 0
}
func Fn3270(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53517
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 82634592)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53518
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[68]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[62])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53519
	f = Fn22911(m, 82634592)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[69]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[63])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53521
	g = Fn22911(m, 82634592)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[70]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[64])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53523
	h = Fn22911(m, 82634592)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53524
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[71]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[65])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53525
	i = Fn22911(m, 82634592)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53526
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[72]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[66])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53527
	c = Fn22911(m, 82634592)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53528
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[73]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[67])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53529
	Z = Fn25510(m, 82634592)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[62]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[74])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[63]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[64]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[65]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[66]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn3588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, h, q, r, s, t, u, v, w, x, y, z, A int32
	var c, B, C, D, E, F, G, i, H, I, J, j, K, L, N, O int32
	var P, Q, R, S, f, T, U, V, W, X, d, Y, Z, aa, k, l int32
	var ab, ac, ad, ae, af, ag, g, ah, ai, e, aj, ak int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7939
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	h = 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<(uint(h)%32))+116))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7940
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7941
	v = Fn3589(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= t {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7942
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+224))
	c = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7944
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+108))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		e = x
		goto c
	}
	i = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7945
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+104))
	j = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7946
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	L = Fn3590(m, l1, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7947
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+112))
	m.T0[R].(func(*base.Module, int32))(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7944
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<3)+108))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		i = f
		goto e
	}
	e = f
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	m.G0 = b + 32
	return e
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7948
	d = Fn3591(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7949
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7950
	Z = Fn3592(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		e = 0
		goto c
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7951
	l = Fn3593(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7952
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<3)+220))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7950
	if af != 0 {
		goto h
	}
	g = k
i:
	ah = Fn3592(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		k = g
		goto g
	}
	e = g
	goto c
h:
	g = 1
	goto i
}
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, u, b, v, c, w, l, n, e, x, y, z, A, o, B, C int32
	var D, f, E, F, G, H, i, I, J, p, K, L, N, O, d, P int32
	var q, r, g, Q, R, S, T, s, U, V, W, h, X, Y, Z, aa int32
	var j, ab, ac, t, ad, ae, af, ag, ah, ai int32
	k = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if l2 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3696
	if l1 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if c == 0 {
		goto a
	}
	w = 0
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == w {
		goto d
	}
	x = base.I32_div_s(e-n, int32(2048))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l+x))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
e:
	o = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = base.I32_div_s(c-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == o {
		goto f
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = base.I32_div_s(f-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
f:
	i = 0
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	p = 2048
	K = base.I32_div_s(l1-J, p)
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = f
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = base.I32_div_s(l0-N, p)
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	m.G0 = b + 16
	return
b:
	Fn22909(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3697
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d == 0 {
		goto a
	}
	P = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if g == P {
		goto h
	}
	Q = base.I32_div_s(g-r, int32(2048))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(q+Q))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
i:
	s = 0
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	W = base.I32_div_s(d-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h == s {
		goto j
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = base.I32_div_s(h-Z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Y+aa))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l1
j:
	j = 0
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	t = 2048
	ad = base.I32_div_s(l1-ac, t)
	*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = h
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = base.I32_div_s(l0-af, t)
	*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	goto a
d:
	z = base.I32_div_s(l0-n, int32(2048))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l+z))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	goto e
h:
	S = base.I32_div_s(l0-r, int32(2048))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(q+S))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	goto i
g:
	return
}
func Fn4323(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, g, c, z, A, B, C, D, n, h, E int32
	var F, e, i, G, o, p, H, I, J, K, j, d, L, N, O, P int32
	var Q, q, k, R, S, f, l, T, r, s, U, V, W, t, X, Y int32
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if x != 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if y == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156608
	if c == 0 {
		goto b
	}
	A = Fn4294(m, c, g, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156613
	i = Fn22911(m, 82683192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156614
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	H = int32(*(*int8)(unsafe.Add(a, uint32(l0)+29)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(l0)+28)))
	Fn4315(m, i, p, e, o, H, I, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = i
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
	return t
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if K == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if L == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156616
	if d == 0 {
		goto b
	}
	N = Fn4294(m, d, j, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156621
	l = Fn22911(m, 82683192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156622
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	U = int32(*(*int8)(unsafe.Add(a, uint32(l0)+21)))
	V = int32(*(*int8)(unsafe.Add(a, uint32(l0)+20)))
	Fn4315(m, l, s, f, r, U, V, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = l
	goto h
f:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156612
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == n {
		goto b
	}
	E = Fn4299(m, h, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156610
	if c == 0 {
		goto b
	}
	C = Fn4298(m, c, g, 0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		e = C
		goto c
	}
a:
	return 0
i:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156620
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == q {
		goto b
	}
	R = Fn4299(m, k, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 156618
	if d == 0 {
		goto b
	}
	P = Fn4298(m, d, j, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto d
}
func Fn4897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, f, c, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, g, H, I, J int32
	var K, L, e, N, O, P, Q, R, S, d, T int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9173
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l3 == h {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+45)))
	if k != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9174
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9175
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
g:
	if f <= l1 {
		goto h
	}
	c = -1
	switch l1 ^ c + f {
	case 0:
		goto i
	case 1:
		goto j
	default:
		d = c
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return d
k:
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+116))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, l1, l2, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = R
	goto c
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
f:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	f = r
	goto g
a:
	return 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e != 0 {
		goto k
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9187
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn4898(m, l3, K, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9189
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9182
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9183
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	g = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	switch g + -10 {
	case 0, 3:
		goto e
	case 1, 2:
		goto l
	default:
	}
	if g == 133 {
		goto e
	}
l:
	if g&-2 != 8232 {
		d = c
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9184
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn4898(m, l3, I, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9186
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9176
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9177
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+104))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 13 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9178
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l2, l1+1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 10 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9179
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn4898(m, l3, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9181
	goto d
}
func Fn5171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, A, b, B, d, q, l, e, r, f, C, D, E, F, G, H int32
	var I, g, J, K, L, s, N, t, u, n, o, c, v, h, O, P int32
	var Q, R, S, T, U, i, V, W, X, w, Y, x, y, j, k, Z int32
	var aa, ab, ac, ad, z, ae, af int32
	p = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 166279658864642
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == p {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= l {
		goto e
	}
	n = l1
	o = 0
f:
	if q <= o {
		j = n
		goto c
	}
	c = n
	v = q - o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38717
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+192))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38718
	if l3 == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if R+c <= T {
		goto h
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+46)) = uint8(U)
	j = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38722
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<3)+116))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, j, l2, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	z = ac
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ae
	m.G0 = b + 32
	return z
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
e:
	e = l1
	r = l
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38724
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+192))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38725
	if l3 == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if F+e <= H {
		goto k
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+46)) = uint8(I)
l:
	z = -1
	goto i
m:
	n = t
	o = l
	goto f
b:
	return 0
n:
	t = s + e
	u = r + -1
	if u != 0 {
		e = t
		r = u
		goto j
	}
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38727
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+120))
	s = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, e, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if 1 <= s {
		goto n
	}
	goto l
d:
	j = x
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38720
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+120))
	w = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, c, l2, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if w < 1 {
		j = c
		goto c
	}
	x = w + c
	y = v + -1
	if y != 0 {
		c = x
		v = y
		goto g
	}
	goto d
	goto d
}
func Fn5355(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, i, n, x, c, y, z, A, B, j, C, D, E int32
	var o, F, d, G, p, k, l, f, H, I, J, K, q, L, r, s int32
	var e, N, g, O, P, Q, t, R, S, T, h, U, V int32
	var W float64
	_ = A
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 820085350465539
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if l0 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190943
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	n = Fn5417(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if -1 < n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190944
	c = Fn22911(m, 82646704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190945
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn3419(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190946
	A = Fn4163(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190947
	j = Fn22911(m, 82737920)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190948
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	D = Fn5380(m, l0, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 190949
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190950
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn22907(m, 82492040, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p < 1 {
		h = d
		goto c
	}
	k = (d + 19) & -8
	l = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190951
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	f = Fn3618(m, c, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190953
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if K&-2 == 750 {
		r = f
		goto g
	}
	q = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	r = q
g:
	W = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190954
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*float64)(unsafe.Add(a, uint32(k))) = W
	s = l + 1
	if p != s {
		k = k + 8
		l = s
		goto f
	}
	h = d
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return h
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190955
	e = Fn22907(m, 82492040, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190956
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = Fn22911(m, 82737664)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 190957
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	P = Fn5380(m, l0, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R <= t {
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 190958
	S = Fn3640(m, e, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
	goto c
}
func Fn5804(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, y, b, z, f, l, n, o, A, p, q, B, r, s, C, t int32
	var c, D, E, d, F, G, H, e, I, u, J, K, g, L, v, N int32
	var h, O, i, P, w, Q, j, R, S, T, U, V, W, X int32
	var x int64
	_, _, _ = G, J, S
	k = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 450134047457286
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104806
	l = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = Fn1583(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104807
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = Fn1583(m, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104808
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	s = Fn1583(m, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104809
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	c = Fn22911(m, 82569200)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104810
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	Fn1584(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104811
	d = Fn1572(m, c, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104812
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104813
	G = Fn1586(m, d, 32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104814
	e = Fn1572(m, d, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104815
	if e == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104816
	J = Fn1586(m, e, 40)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104817
	g = Fn1572(m, e, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104819
	if g == v {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[75]))
	h = Fn1572(m, g, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104821
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104823
	if i == w {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[76]))
	j = Fn1572(m, i, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 104825
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	S = Fn1572(m, j, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104826
	U = Fn1573(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 48
	return U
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
a:
	return 0
}
func Fn6958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, d, s, t, e, u, v, f, w, x, c, y, o int32
	var z, g, A, B, C, h, D, E, i, F, G, j, H, I, k, J int32
	var K, l, L, N, n, O, P, Q int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 101900
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	d = Fn22911(m, 82829152)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101901
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn22911(m, 82804928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101902
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn6736(m, e, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 101903
	f = Fn22911(m, 82805184)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101904
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn6736(m, f, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101905
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn22911(m, 82805440)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101906
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn6736(m, c, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101907
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn22911(m, 82805696)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101908
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn6736(m, h, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101909
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn22911(m, 82805952)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101910
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn6736(m, i, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 101911
	j = Fn22911(m, 82806208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101912
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn6736(m, j, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101913
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	k = Fn22911(m, 82806464)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101914
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn6736(m, k, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 101915
	l = Fn22911(m, 82806720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101916
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	Fn6736(m, l, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101917
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = Fn22911(m, 82806976)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 101918
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn6736(m, n, l)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return n
	}
a:
	return 0
}
func Fn7432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, c, u, v, j, k, w, d, x, y, f, z, g int32
	var A, B, C, D, E, l, h, F, G, i, o, H, n, I, J, K int32
	var p, L, N, O, P, e, Q, R, S, T, U, V, W, X int32
	var q, Y int64
	_ = N
	r = 0
	q = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 810013652156421
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	c = Fn22911(m, 82673568)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188597
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4057(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188599
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	k = Fn4071(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188601
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto b
	}
	d = Fn4085(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188602
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188603
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if base.B2i32(y != 0) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188605
	f = Fn4097(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188607
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g != 0 {
		goto f
	}
	l = 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if base.B2i32(uint32(i+-4029) < 3552)&base.B2i32(uint32(i+-4261) < 4294967076)&(base.B2i32(uint32(i+-4849) < 4294966740)&base.B2i32(uint32(i+-7579) < 4294964578)) != 0 {
		n = h
		goto g
	}
	o = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	n = o
g:
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+192))
	p = m.T0[K].(func(*base.Module, int32, int32) int32)(m, n, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if c == 0 {
		goto b
	}
	N = Fn4068(m, c, l, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188603
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if P != 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188613
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = Fn22911(m, 82826520)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		Y = *(*int64)(unsafe.Add(a, uint32(l0)+12))
		R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[5]))
		U = *(*int32)(unsafe.Add(a, _consts[6]))
		V = base.I32_div_s(e-U, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = R
		*(*int64)(unsafe.Add(a, uint32(e)+12)) = Y
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
		W = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = W
		m.G0 = b + 48
		return e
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
f:
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-7201) < 2 {
		l = g
		goto c
	}
	D = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = D
	goto c
}
func Fn8110(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121511
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 82856304)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121512
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[77]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[78])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121513
	f = Fn22911(m, 82856304)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121514
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[79]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[80])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121515
	g = Fn22911(m, 82856304)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121516
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[81]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[82])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121517
	h = Fn22911(m, 82856304)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121518
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[83]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[84])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121519
	i = Fn22911(m, 82856304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[86])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121521
	c = Fn22911(m, 82856304)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[87]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[88])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121523
	Z = Fn25510(m, 82856304)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[78]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[89])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[80]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[82]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[84]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[86]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, c, v, w, k, x, f, y, i, z, A, B, d int32
	var C, D, e, g, E, F, G, H, l, I, n, o, J, p, K, L int32
	var N, O, P, j, q, Q, R, S, r, T, U, V, W, X, Y, h int32
	var Z, aa int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126588
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	c = Fn22911(m, 82858312)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126589
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn8162(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126590
	k = Fn8153(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126591
	f = Fn8154(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126592
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	i = Fn2179(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto c
	}
	A = Fn1708(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126595
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn8164(m, f, 44)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D < 1 {
		goto b
	}
	e = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126597
	g = Fn3618(m, d, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-1) < 2 {
		n = g
		goto h
	}
	l = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	n = l
h:
	o = Fn2179(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn8165(m, c, o, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	h = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return c
a:
	return 0
c:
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
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	h = k
	goto d
f:
	U = *(*int32)(unsafe.Add(a, _consts[90]))
	h = U
	goto d
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto c
	}
	q = Fn3618(m, j, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+20)))
	if base.B2i32(q != 0) != R {
		S = *(*int32)(unsafe.Add(a, _consts[91]))
		h = S
		goto d
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126596
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	r = e + 1
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r < T {
		e = r
		goto g
	}
	goto b
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(q != 0))
	goto k
}
func Fn8342(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, F, i, G, H, I, J, K int32
	var L, N, O, P, f, Q, R, S, T, j, U, V, W, X, Y, Z int32
	var aa, ab, ac, k, ad, ae, af int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62986
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[92]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = g | 1
	Fn8353(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62987
	q = Fn25522(m, 82864792)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62988
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62989
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62990
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62991
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[93]))
	E = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn15624(m, e, 1, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62992
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	J = Fn15629(m)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62993
	f = Fn22911(m, 83202184)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62994
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	R = *(*int32)(unsafe.Add(a, _consts[95]))
	S = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn15624(m, f, 1, R, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62995
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	X = Fn15631(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62996
	k = Fn15228(m, h, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62997
	Fn9042(m, l0, k)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		af = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = af
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8348(m *base.Module) int32 {
	a := m.M
	var n, o, b, p, h, q, r, s, i, t, u, v, c, w, x, y int32
	var z, A, B, C, d, e, D, E, F, j, G, H, I, f, J, K int32
	var L, k, N, O, P, g, Q, R, S, l, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64480
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	h = *(*int32)(unsafe.Add(a, _consts[97]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = h | 1
	Fn8347(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64481
	r = Fn25522(m, 82865560)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = Fn1569(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64482
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	u = Fn25510(m, 83183456)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = Fn22907(m, u, 5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64483
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	x = Fn15630(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64484
	e = Fn22911(m, 83202184)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	E = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn15622(m, e, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64486
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	f = Fn22911(m, 83202184)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64487
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	K = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn15622(m, f, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64488
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	g = Fn22911(m, 83202184)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	R = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn15622(m, g, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64490
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	W = Fn15631(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = base.I32_div_s(c-aa, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 64491
	ac = Fn15228(m, i, c)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ae
		m.G0 = b + 32
		return ac
	}
a:
	return 0
}
func Fn8362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, s, b, t, u, v, w, x, y, c, z, i, A, j, B, d int32
	var C, k, l, n, D, E, F, G, o, H, I, f, p, J, e, K int32
	var L, N, O, P, Q, g, q, R, S, T, U, V, W, X, Y, Z int32
	var r int64
	_ = U
	h = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 270441205727237
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if l1 == h {
		c = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-1443) {
		c = l1
		goto c
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62968
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62969
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	z = *(*int32)(unsafe.Add(a, _consts[101]))
	i = Fn15667(m, l3, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if c == 0 {
		goto b
	}
	j = Fn5511(m, c, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62973
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	d = Fn5521(m, c, 1, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62974
	if d == k {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l != 0 {
		f = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62975
	n = Fn12485(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62976
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	E = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if E&1 != 0 {
		goto f
	}
	Fn5900(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62977
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	H = Fn5516(m, c, l2, d, n, o, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
e:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62978
	J = *(*int32)(unsafe.Add(a, _consts[104]))
	e = Fn15667(m, l3, J, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62979
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62980
	L = Fn1709(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62981
	O = Fn17810(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(Q)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62982
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62984
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == q {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+104))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62985
	W = Fn8460(m)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = Y
		m.G0 = b + 48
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
func Fn8483(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, g, p, q, r, h, s, t, u, c, v, w, x int32
	var y, z, A, B, d, e, C, D, E, F, i, G, H, I, J, K int32
	var L, N, O, P, f, Q, R, S, T, j, U, V, W, X, Y, Z int32
	var aa, ab, ac, k, ad, ae, af int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63034
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, _consts[105]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = g | 1
	Fn8484(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63035
	q = Fn25522(m, 82869048)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63036
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn25510(m, 83183456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn22907(m, t, 5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63037
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63038
	e = Fn22911(m, 83202184)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63039
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[93]))
	E = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn15624(m, e, 1, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63040
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	J = Fn15629(m)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63041
	f = Fn22911(m, 83202184)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63042
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	R = *(*int32)(unsafe.Add(a, _consts[95]))
	S = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn15624(m, f, 1, R, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63043
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	X = Fn15631(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = base.I32_div_s(c-ab, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(aa+ac))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63044
	k = Fn15228(m, h, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63045
	Fn9042(m, l0, k)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		af = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = af
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8508(m *base.Module, l0 int32) {
	a := m.M
	var n, o, b, p, i, q, r, s, c, t, e, u, f, v, w, x int32
	var y, z, j, A, B, C, d, D, E, F, G, H, I, g, J, h int32
	var K, L, N, O, P, k, Q, R, S, T, U, V, W, X, Y, l int32
	var Z, aa, ab int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69326
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	if i&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = i | 1
	Fn8509(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69327
	r = Fn25510(m, 82509136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn22907(m, r, 4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69328
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = Fn22911(m, 82509904)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69329
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn22911(m, 82509392)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69330
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	w = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn413(m, f, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69331
	y = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn419(m, e, y, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(j)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69332
	D = Fn415(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = base.I32_div_s(c-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69333
	g = Fn22911(m, 82509904)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69334
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn22911(m, 82509392)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69335
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	L = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn413(m, h, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69336
	O = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn419(m, g, O, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69337
	T = Fn414(m)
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69338
	l = Fn409(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69339
	Fn9097(m, l0, l)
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
func Fn8989(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, r, c, s, t, d, u, v, w, e, x, f, y, z int32
	var A, g, B, h, C, D, E, i, F, j, G, H, I, k, J, l int32
	var K, L, N, n, O, o, P, Q, R, S int32
	_, _, _, _, _, _ = u, y, C, G, K, P
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44565
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	c = *(*int32)(unsafe.Add(a, _consts[111]))
	if c&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = c | 1
	Fn8859(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44566
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == t {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44567
	u = Fn3413(m, l0, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44568
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	e = *(*int32)(unsafe.Add(a, _consts[113]))
	if e&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = e | 1
	Fn8883(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44569
	f = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	y = Fn3413(m, l0, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44570
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	g = *(*int32)(unsafe.Add(a, _consts[115]))
	if g&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = g | 1
	Fn8889(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44571
	h = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	C = Fn3413(m, l0, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44572
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	i = *(*int32)(unsafe.Add(a, _consts[117]))
	if i&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = i | 1
	Fn8871(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44573
	j = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = Fn3413(m, l0, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44574
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	k = *(*int32)(unsafe.Add(a, _consts[119]))
	if k&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = k | 1
	Fn8865(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44575
	l = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	K = Fn3413(m, l0, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44576
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	n = *(*int32)(unsafe.Add(a, _consts[121]))
	if n&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = n | 1
	Fn8877(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44577
	o = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	P = Fn3413(m, l0, o)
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
c:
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
func Fn9111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, f, r, s, t, u int32
	var v, w, x, y, z, e, A, B, C, D, E, F, G, d, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, g, X, Y int32
	var Z, aa, ab, ac, ad int32
	_, _, _, _, _, _, _, _, _, _, _ = h, o, s, v, x, C, E, L, O, U, Y
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65451
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65452
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65453
	n = *(*int32)(unsafe.Add(a, _consts[123]))
	o = Fn1723(m, c, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65454
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65455
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[124]))
	f = Fn15667(m, l1, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65456
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = Fn1723(m, c, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[125]))
	v = Fn1723(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65458
	x = Fn1723(m, c, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65459
	z = *(*int32)(unsafe.Add(a, _consts[126]))
	e = Fn15667(m, l1, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65460
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	B = *(*int32)(unsafe.Add(a, _consts[127]))
	C = Fn1723(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65461
	E = Fn1723(m, c, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65462
	G = *(*int32)(unsafe.Add(a, _consts[128]))
	d = Fn15667(m, l1, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65463
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	I = Fn1708(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65464
	K = *(*int32)(unsafe.Add(a, _consts[129]))
	L = Fn1723(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65465
	O = Fn1723(m, c, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65466
	Q = *(*int32)(unsafe.Add(a, _consts[130]))
	R = Fn15667(m, l1, Q, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65467
	T = *(*int32)(unsafe.Add(a, _consts[131]))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65468
	W = *(*int32)(unsafe.Add(a, _consts[130]))
	g = Fn15667(m, l1, W, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65469
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Y = Fn1723(m, c, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65470
	aa = Fn1573(m, c)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ac
		m.G0 = b + 32
		return aa
	}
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
}
func Fn9122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, b, y, e, f, z, g, A, k, h, B, l, C, D, E int32
	var F, n, o, p, q, r, s, c, G, H, I, d, J, K, L, i int32
	var N, t, O, P, Q, u, R, v, S, T, U, w, V, W int32
	_, _ = K, P
	j = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 83439
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83440
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	f = Fn20799(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83442
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	g = Fn19197(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83443
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83445
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if e == 0 {
		goto b
	}
	h = Fn15613(m, e, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83446
	C = Fn20800(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 3 <= C {
		goto d
	}
	p = 89351092
	q = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83448
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	c = Fn22911(m, 82569200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83449
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83450
	I = *(*int32)(unsafe.Add(a, _consts[132]))
	d = Fn1572(m, c, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83451
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83452
	K = Fn1626(m, d, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83453
	i = Fn1572(m, d, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83455
	if i == t {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[133]))
	P = Fn1572(m, i, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	u = Fn1573(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83458
	if s == v {
		goto b
	}
	S = Fn9111(m, b, h, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = S
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return w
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
c:
	U = *(*int32)(unsafe.Add(a, _consts[134]))
	w = U
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83447
	E = Fn20800(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = E + -2
	if n == 1 {
		goto g
	}
	o = 40884
h:
	p = 89310208 + o
	q = n
	goto e
g:
	o = 40880
	goto h
}
func Fn9138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, b, y, e, f, z, g, A, k, h, B, l, C, D, E int32
	var F, n, o, p, q, r, s, c, G, H, I, d, J, K, L, i int32
	var N, t, O, P, Q, u, R, v, S, T, U, w, V, W int32
	_, _ = K, P
	j = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 85677
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85678
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	f = Fn20799(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85680
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f == 0 {
		goto b
	}
	g = Fn19197(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85681
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85683
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if e == 0 {
		goto b
	}
	h = Fn15613(m, e, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85684
	C = Fn20800(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 3 <= C {
		goto d
	}
	p = 89351092
	q = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85686
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	c = Fn22911(m, 82569200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85687
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85688
	I = *(*int32)(unsafe.Add(a, _consts[132]))
	d = Fn1572(m, c, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85689
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85690
	K = Fn1626(m, d, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85691
	i = Fn1572(m, d, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85693
	if i == t {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[133]))
	P = Fn1572(m, i, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	u = Fn1573(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85696
	if s == v {
		goto b
	}
	S = Fn9131(m, b, h, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = S
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return w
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
c:
	U = *(*int32)(unsafe.Add(a, _consts[135]))
	w = U
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85685
	E = Fn20800(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = E + -2
	if n == 1 {
		goto g
	}
	o = 40884
h:
	p = 89310208 + o
	q = n
	goto e
g:
	o = 40880
	goto h
}
func Fn9144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, z, e, A, c, B, g, C, h, D, i int32
	var E, j, k, F, G, l, H, n, I, d, J, o, K, L, N, O int32
	var P, f, Q, R, S, p, q, T, r, s, U, V, W, X int32
	var t int64
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 367906898575365
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85661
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
d:
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if base.B2i32(uint32(z+-1451) < 2) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = l1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85662
	B = *(*int32)(unsafe.Add(a, _consts[136]))
	g = Fn5573(m, c, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85663
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	h = Fn5511(m, c, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85665
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	i = Fn5521(m, c, 1, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85666
	k = Fn5530(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85667
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85668
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	G = *(*int32)(unsafe.Add(a, _consts[137]))
	l = Fn15667(m, l3, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85669
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	n = Fn12457(m, k, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85670
	d = Fn4163(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85671
	if d == o {
		f = j
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if uint32(N+-4975) < 2 {
		f = d
		goto c
	}
	O = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85672
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if Q&1 != 0 {
		goto g
	}
	Fn5900(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85673
	S = 0
	p = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	q = Fn5516(m, c, l2, f, n, p, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85675
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if s == r {
		goto b
	}
	U = Fn9132(m, b, l2, c, l3, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 48
	return U
e:
	e = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 85661
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = e
	goto f
a:
	return 0
}
func Fn9408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, b, q, r, s, t, u, v, w, j, c, x, y, z, A int32
	var B, C, D, d, E, F, f, G, H, g, I, h, J, K, L, N int32
	var k, O, P, e, Q, R, i, S, T, U, V, l, W, X, Y, Z int32
	var aa, n, ab int64
	_, _, _, _ = v, z, L, U
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16137
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, _consts[139]))
	s = *(*int32)(unsafe.Add(a, _consts[140]))
	t = Fn2174(m, r, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16138
	v = 0
	w = m.G0
	j = 16
	c = w - j
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 3264175144960
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	aa = Fn25633(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = c + j
	n = aa + -1798024157000
	if n < 12096000000 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16139
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 69398081568768
	B = *(*int32)(unsafe.Add(a, _consts[141]))
	Fn9396(m, l0, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16140
	d = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16141
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16142
	f = Fn1572(m, d, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16144
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	ab = base.I64_div_u_s(n, int64(86400000))
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	g = Fn1572(m, f, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16146
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1751(m, g, ab)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16148
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[143]))
	L = Fn1572(m, h, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn1573(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16150
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn9396(m, l0, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16151
	e = Fn22911(m, 82569200)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16152
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16153
	i = Fn1572(m, e, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[144]))
	U = Fn1572(m, i, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16156
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn1573(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16157
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn9396(m, l0, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 48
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
func Fn9940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, n, b, o, i, p, q, r, s, d, t, g, u, j, v, w int32
	var x, y, c, z, k, A, B, C, D, E, l, F, G, H, I, e int32
	var J, f, K, L, N, O, P, Q, R int32
	var S, T float64
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185505
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l2 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185506
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	i = Fn13819(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185507
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185508
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+192))
	d = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185509
	g = Fn12395(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185511
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	j = Fn12321(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185513
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	c = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185514
	S = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	k = Fn13825(m, base.F64_add(S, float64(-10)))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185515
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185516
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+120))
	m.T0[D].(func(*base.Module, int32, int32))(m, c, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185517
	T = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	l = Fn12063(m, base.F64_add(T, float64(-10)))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185518
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+192))
	e = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185519
	f = Fn22911(m, 83119296)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185520
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = float64(-10)
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = float64(10)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185522
	if e == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+120))
	m.T0[O].(func(*base.Module, int32, int32))(m, e, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return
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
	return
}
func Fn10494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, z, b, A, B, C, D, E, F, c, G, H, I, J, K, d int32
	var i, j, k, e, L, r, N, O, P, Q, R, l, s, S, n, o int32
	var p, f, T, t, U, V, W, X, Y, q, u, Z, aa, v, w, ab int32
	var x int64
	var y, g float32
	h = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 470316098781188
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if l1 == h {
		c = h
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if uint32(D+-1) < 2 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 109505
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l2 == 0 {
		d = h
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if uint32(I+-1) < 2 {
		d = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 109506
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 109508
	k = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	e = Fn12367(m, k, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 109510
	if j == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 109511
	if e == 0 {
		l = 0
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if P&-2 == 2170 {
		l = e
		goto e
	}
	Q = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = Q
e:
	s = Fn12391(m, j, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 109512
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 109514
	p = *(*int32)(unsafe.Add(a, uint32(n)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	f = Fn12367(m, p, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 109516
	if o == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 109517
	if f == 0 {
		q = 0
		goto f
	}
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+16))
	if W&-2 == 2170 {
		q = f
		goto f
	}
	X = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = X
f:
	u = Fn12391(m, o, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 32
	if s == u {
		goto g
	}
	y = float32(1)
h:
	if s-u < 0 {
		goto i
	}
	g = y
j:
	if base.F32_gt(g, float32(0)) != 0 {
		goto k
	}
	v = -2147483648
l:
	if base.F32_lt(base.F32_abs(g), float32(2.1474836e+09)) != 0 {
		goto m
	}
	w = v
n:
	return w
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
g:
	y = float32(0)
	goto h
i:
	g = float32(-1)
	goto j
k:
	v = 2147483647
	goto l
m:
	w = base.I32_trunc_sat_f32_s(g)
	goto n
}
func Fn11004(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191262
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 82991344)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191263
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[146])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191264
	f = Fn22911(m, 82991344)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[147]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[148])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191266
	g = Fn22911(m, 82991344)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[149]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[150])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191268
	h = Fn22911(m, 82991344)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191269
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[151]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[152])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191270
	i = Fn22911(m, 82991344)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191271
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[153]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[154])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191272
	c = Fn22911(m, 82991344)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191273
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[155]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[156])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191274
	Z = Fn25510(m, 82991344)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[146]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[157])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[148]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[150]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[152]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[154]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn11407(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, f, x, y, c, z, l, n, e, g, h, i, A int32
	var B, o, C, D, E, F, G, H, p, q, j, I, J, k, K, L int32
	var N, d, O, P, Q, R, S, r, T, U, V, W, X, Y, s, Z int32
	var aa, ab, ac, ad int32
	var t int64
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 545117249208324
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if l0 == u {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126921
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Fn25510(m, 82509392)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn22907(m, x, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f < 1 {
		goto d
	}
	l = 15
	n = -4
	e = 0
	g = (c + l) & n
	h = (l0 + l) & n
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126922
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = Fn22911(m, 82509392)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126923
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B <= e {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126924
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn413(m, i, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126925
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= e {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	p = 4
	q = e + 1
	if f != q {
		e = q
		g = g + p
		h = h + p
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 126926
	j = Fn22911(m, 82510672)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126927
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn428(m, j, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126928
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	k = Fn22911(m, 82510928)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126929
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	L = Fn25510(m, 82509136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = Fn22907(m, L, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(d-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	r = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126930
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	T = Fn415(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(d-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126931
	s = Fn409(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126932
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	Fn434(m, k, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return k
b:
	Fn22930(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
func Fn12275(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57923
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 83050640)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57924
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[158]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[159])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57925
	f = Fn22911(m, 83050640)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57926
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[160]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[161])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57927
	g = Fn22911(m, 83050640)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57928
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[162]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[163])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57929
	h = Fn22911(m, 83050640)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57930
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[164]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[165])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57931
	i = Fn22911(m, 83050640)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57932
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[166]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[167])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 57933
	c = Fn22911(m, 83050640)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57934
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[168]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[169])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 57935
	Z = Fn25510(m, 83050640)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[159]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[170])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[161]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[163]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[165]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[167]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12613(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 183973
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 83064352)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183974
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[171]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[172])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 183975
	f = Fn22911(m, 83064352)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183976
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[173]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[174])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 183977
	g = Fn22911(m, 83064352)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183978
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[175]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[176])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 183979
	h = Fn22911(m, 83064352)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183980
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[177]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[178])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 183981
	i = Fn22911(m, 83064352)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183982
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[179]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[180])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 183983
	c = Fn22911(m, 83064352)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183984
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[181]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[182])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183985
	Z = Fn25510(m, 83064352)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[172]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[183])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[174]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[176]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[178]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[180]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, q, b, r, s, t, u, d, v, w, x, y, c, z, k, A int32
	var B, C, D, E, F, G, H, e, I, l, J, K, L, N, O, g int32
	var h, n, P, f, Q, R, S, T, o, U, i, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah int32
	var p int64
	_ = Y
	j = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 792795128266757
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184588
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+108))
	d = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184590
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+224))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184591
	if c == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184592
	A = *(*int32)(unsafe.Add(a, _consts[9]))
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184593
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+104))
	e = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184594
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	l = 0
	if e == l {
		g = l
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if uint32(L+-1) < 2 {
		g = e
		goto c
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184595
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	n = Fn22911(m, 83075224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184597
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if h == 0 {
		goto b
	}
	f = Fn4161(m, h, g, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184600
	if f == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+16))
	if uint32(T+-862) < 26 {
		i = f
		goto f
	}
	o = Fn25607(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	i = o
f:
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+184))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, i, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184592
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac<<3)+108))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto e
	}
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
func Fn12882(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, d, s, t, c, u, v, w, x, e, h, y, z int32
	var A, g, i, B, C, D, E, F, G, H, j, I, J, K, k, L int32
	var N, O, P, Q, f, l, R, S, n, T, U, V, W, X int32
	var o int64
	_, _, _, _, _, _, _, _ = p, C, E, G, J, N, P, V
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 783582423416836
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	d = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182443
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn3419(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182444
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182446
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182447
	w = Fn1709(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 1 {
		goto e
	}
	e = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182448
	h = Fn1702(m, l0, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 57600 {
		goto g
	}
	if h != 92 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182449
	z = Fn1709(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z+-1 <= e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182450
	g = e + 1
	i = Fn1702(m, l0, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 92 {
		goto h
	}
	if i == 110 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182451
	C = Fn1586(m, c, 92)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182452
	E = Fn1586(m, c, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182447
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = f + 1
	R = Fn1709(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l < R {
		e = l
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = Fn1573(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182463
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if d != 0 {
		goto j
	}
c:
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
j:
	V = Fn3413(m, d, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182460
	P = Fn1586(m, c, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = e
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182457
	k = Fn1573(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182459
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if d == 0 {
		goto c
	}
	N = Fn3413(m, d, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	f = e
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182454
	j = Fn1573(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182456
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto c
	}
	J = Fn3413(m, d, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	f = g
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 182453
	G = Fn1586(m, c, 92)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = g
	goto b
}
func Fn13142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, t, b, u, v, e, f, w, x, c, l, y, n, z, A, B int32
	var C, D, o, g, E, i, p, q, r, F, G, H, I, J, K, L int32
	var d, h, N, s, O, P, Q, R, j, S, T, U, V, W int32
	k = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103733
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if l2 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103734
	v = 0
	e = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if e == v {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103735
	if l1 < 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w <= l1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+l1<<2)))
	if f != x {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103736
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != y {
		o = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103737
	n = Fn3639(m, c, l<<1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	o = n
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103738
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = E + f
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if i <= p {
		d = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103740
	q = p << 1
	if i < q {
		goto g
	}
	r = i
h:
	F = Fn3640(m, g, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = base.I32_div_s(l0-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = L
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103741
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103742
	if h < 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N <= h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4+h<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103743
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn1608(m, l2, 0, s, O, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R + f
	m.G0 = b + 32
	return l0
c:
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103744
	j = Fn22911(m, 82573472)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103745
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103746
	Fn22925(m, j)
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
g:
	r = q
	goto h
}
func Fn13205(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, o, b, p, q, r, s, t, u, d, v, w, x, y, z, c int32
	var A, B, j, g, C, h, k, D, E, F, l, G, H, n, I, i int32
	var J, K, L, e, N, O, P int32
	_ = E
	f = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 114134
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l1 == f {
		d = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-4605) < 2 {
		d = l1
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114135
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if l6 == 0 {
		c = f
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-5089) {
		c = l6
		goto d
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114136
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if d == 0 {
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114138
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	if l5 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 672123727118337
	B = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == B {
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114140
	h = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == C {
		goto b
	}
	k = Fn12324(m, h, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114141
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114142
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	l = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 459802018840577
	Fn13206(m, c, k, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 114143
	n = Fn1744(m, A)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114144
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	i = Fn22911(m, 82645600)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114145
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn3393(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 114146
	L = *(*int32)(unsafe.Add(a, _consts[186]))
	e = 0
	Fn13207(m, c, n, base.F64_add(l2, float64(-5)), base.F64_add(l3, float64(5)), L, 14, e, e, e, float64(0), i, e, e)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 48
		return
	}
a:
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
}
func Fn13274(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, u, b, v, g, c, h, w, d, x, y, z, A, l, B, n int32
	var o, C, D, E, F, i, e, G, H, I, J, p, K, q, j, f int32
	var L, N, O, P, r, Q, s, R, k, S, T int32
	var U, V float64
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 798335636078595
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == t {
		goto a
	}
	c = 0
	h = g
c:
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if w <= c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185878
	d = Fn3618(m, h, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185881
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-2169) < 14 {
		n = d
		goto e
	}
	l = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	n = l
e:
	o = Fn12324(m, n, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185882
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if l6 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185883
	Fn13226(m, l6, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185884
	if l4 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185886
	E = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	Fn13222(m, l6, base.F64_div(base.F64_convert_i32_s(E), float64(28)), 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185888
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto a
	}
	e = Fn3618(m, i, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185890
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if J&-2 == 750 {
		q = e
		goto f
	}
	p = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	q = p
f:
	U = *(*float64)(unsafe.Add(a, uint32(q)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185892
	if j == 0 {
		goto a
	}
	f = Fn3618(m, j, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185894
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if P&-2 == 750 {
		s = f
		goto g
	}
	r = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	s = r
g:
	V = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185895
	Fn13251(m, l6, l1, base.F64_add(l2, U), base.F64_add(l1, l3), base.F64_add(l2, V), float64(0))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185877
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k != 0 {
		c = c + 1
		h = k
		goto c
	}
a:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return
b:
	return
}
func Fn13356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, r, b, s, h, c, t, u, v, w, i, x, y, z, A, j int32
	var B, d, C, k, l, D, n, e, E, F, G, H, o, I, J, K int32
	var L, N, O, f, p, P, Q, R, S, T, U, V, W, X, Y int32
	var q int64
	g = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109487306309638
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	h = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25493
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn17681(m, l1, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25494
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25495
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+176))
	i = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	j = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25498
	d = Fn18268(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25499
	k = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = Fn12308(m, l2, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25500
	n = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	e = Fn17681(m, l1, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25501
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+176))
	o = m.T0[H].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25503
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+100))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, e, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25504
	p = Fn18266(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25505
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+100))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 25506
	V = Fn12901(m, p, f, j, d, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 48
	return V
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
}
func Fn13512(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var C, D, c, E, F, k, G, e, H, I, l, n, J, f, K, L int32
	var g, N, h, O, P, b, t, d, u, v, w, o, p, q, x, Q int32
	var R, r, i, S, T, U, j, V, W, X, y, Y, z, Z, aa, ab int32
	var A int64
	var ac, B, s, ad float64
	_ = T
	C = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 783015487733765
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	if l0 == C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182311
	ac = Fn13449(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182312
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182313
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	e = Fn22911(m, 82673568)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182314
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	Fn4057(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182316
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	if l == 0 {
		goto b
	}
	n = Fn4071(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182318
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	if n == 0 {
		goto b
	}
	f = Fn4085(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182319
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182320
	L = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if base.B2i32(L != 0) == 0 {
		goto d
	}
	B = base.F64_div(base.F64_sub(l2, ac), base.F64_convert_i32_s(G+1))
	s = B
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182322
	g = Fn4097(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182323
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182324
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	if h != 0 {
		goto f
	}
	r = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182325
	i = Fn22911(m, 83102656)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182328
	if e == 0 {
		goto b
	}
	T = Fn4068(m, e, r, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182330
	if j == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+16))
	if 4294967291 < uint32(X+-3077) {
		z = j
		goto g
	}
	y = Fn25607(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	z = y
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 182320
	ad = *(*float64)(unsafe.Add(a, uint32(z)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if Z != 0 {
		s = base.F64_add(s, base.F64_add(B, ad))
		goto e
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = c + 48
	return e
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
f:
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	b = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	t = -28
	d = -2
	u = -4
	v = -42
	w = -12
	o = -14
	p = -22
	q = -10
	x = -20
	if base.B2i32(uint32(b+-1415) < 6894)&base.B2i32(uint32(b+-1432) < 4294967291)&(base.B2i32(uint32(b+-1462) < uint32(t))&base.B2i32(uint32(b+-1839) < 4294966921))&(base.B2i32(uint32(b+-1843) < uint32(d))&base.B2i32(uint32(b+-2051) < uint32(d)))&(base.B2i32(uint32(b+-2183) < 4294967166)&base.B2i32(uint32(b+-3705) < 4294965776))&(base.B2i32(uint32(b+-3769) < 4294967234)&base.B2i32(uint32(b+-4049) < 4294967018))&(base.B2i32(uint32(b+-4371) < 4294966976)&base.B2i32(uint32(b+-4381) < uint32(u)))&(base.B2i32(uint32(b+-4719) < 4294966960)&base.B2i32(uint32(b+-4865) < 4294967152))&(base.B2i32(uint32(b+-4875) < 4294967288)&base.B2i32(uint32(b+-5019) < 4294967154))&(base.B2i32(uint32(b+-5109) < 4294967208)&base.B2i32(uint32(b+-5607) < 4294966800))&(base.B2i32(uint32(b+-5703) < 4294967202)&base.B2i32(uint32(b+-5711) < uint32(d)))&base.B2i32(uint32(b&-9+-5717) < uint32(d))&(base.B2i32(uint32(b+-5771) < uint32(v))&base.B2i32(uint32(b+-6061) < 4294967090))&(base.B2i32(uint32(b+-6529) < 4294966832)&base.B2i32(uint32(b+-6763) < 4294967064))&(base.B2i32(uint32(b+-6819) < 4294967246)&base.B2i32(uint32(b+-6835) < uint32(w)))&(base.B2i32(uint32(b+-6857) < 4294967278)&base.B2i32(uint32(b+-6873) < uint32(o)))&(base.B2i32(uint32(b+-6901) < uint32(p))&base.B2i32(uint32(b+-6915) < uint32(q)))&(base.B2i32(uint32(b+-6925) < uint32(d))&base.B2i32(uint32(b+-6955) < uint32(t)))&(base.B2i32(uint32(b+-7069) < 4294967226)&base.B2i32(uint32(b+-7073) < uint32(d)))&(base.B2i32(uint32(b+-7191) < 4294967180)&base.B2i32(uint32(b+-7203) < uint32(q)))&(base.B2i32(uint32(b+-7221) < 4294967280)&base.B2i32(uint32(b+-7247) < 4294967272))&(base.B2i32(uint32(b+-7341) < 4294967204)&base.B2i32(uint32(b+-7363) < uint32(x)))&(base.B2i32(uint32(b+-7377) < uint32(w))&base.B2i32(uint32(b+-7391) < uint32(u)))&(base.B2i32(uint32(b+-7431) < 4294967258)&base.B2i32(uint32(b+-7447) < uint32(q)))&(base.B2i32(uint32(b+-7455) < 4294967290)&base.B2i32(uint32(b+-7483) < uint32(p)))&(base.B2i32(uint32(b+-7641) < 4294967140)&base.B2i32(uint32(b+-7707) < uint32(v)))&(base.B2i32(uint32(b+-7717) < uint32(d))&base.B2i32(uint32(b+-7741) < uint32(p)))&(base.B2i32(uint32(b+-7797) < uint32(x))&base.B2i32(uint32(b+-7813) < uint32(o)))&(base.B2i32(uint32(b+-7817) < uint32(d))&base.B2i32(uint32(b+-7833) < uint32(o)))&base.B2i32(uint32(b+-8307) < 4294966824) != 0 {
		r = h
		goto c
	}
	Q = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = Q
	goto c
}
func Fn13566(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137555
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 83108064)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[190]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[191])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137557
	f = Fn22911(m, 83108064)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137558
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[192]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[193])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137559
	g = Fn22911(m, 83108064)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137560
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[194]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[195])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137561
	h = Fn22911(m, 83108064)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137562
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[196]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[197])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137563
	i = Fn22911(m, 83108064)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137564
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[198]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[199])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137565
	c = Fn22911(m, 83108064)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137566
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[200]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[201])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137567
	Z = Fn25510(m, 83108064)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[191]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[202])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[193]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[195]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[197]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[199]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, u, v, w, i, x, f, y, c, z, A, B, e int32
	var C, j, D, E, k, F, G, d, l, H, I, J, K, n, L, N int32
	var O, P, Q, R, S, T, U, o, V, g, W, p, X, Y, Z, aa int32
	var q int64
	var h, ab float64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 195975062749188
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if l1 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45630
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+184))
	i = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45631
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	f = Fn13735(m, l0, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45633
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45634
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45635
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(A < B) == 0 {
		goto d
	}
	h = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45636
	e = Fn3478(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45637
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = 0
	if e == j {
		d = j
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(k+-1928) < 4294967224 {
		goto f
	}
	if 67 < uint32(k+-1858) {
		d = e
		goto c
	}
f:
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45638
	l = Fn12062(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45639
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+192))
	n = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l1, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45640
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45641
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+148))
	m.T0[P].(func(*base.Module, int32, int32))(m, d, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45642
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+184))
	o = m.T0[U].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	g = Fn13616(m, d, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45645
	if g == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45635
	ab = *(*float64)(unsafe.Add(a, uint32(g)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if X < Y {
		h = base.F64_add(h, ab)
		goto e
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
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
}
func Fn13889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, b, n, o, c, p, q, i, r, e, s, d, t, u, v int32
	var f, w, x, y, j, z, g, A, h, B, C, D, E, F int32
	var G, H, I, J, K, L float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, _consts[203]))
	if l2 != o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 87878
	c = Fn22911(m, 83113704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	G = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4611686018427387904
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87880
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87881
	Fn12435(m, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87882
	H = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	i = Fn12063(m, base.F64_add(H, float64(-2)))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87883
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	e = Fn12434(m, l1, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87884
	d = Fn22911(m, 83113704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	I = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4611686018427387904
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87887
	if e == 0 {
		goto b
	}
	Fn12435(m, e, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, _consts[204]))
	if l2 != v {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 87888
	f = Fn22911(m, 83113704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87889
	J = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn13724(m, f, J, float64(2))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87890
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87891
	Fn12435(m, l1, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87892
	K = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	j = Fn12062(m, base.F64_add(K, float64(-2)))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	g = Fn12434(m, l1, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87894
	h = Fn22911(m, 83113704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87895
	L = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn13724(m, h, L, float64(2))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 87897
	if g == 0 {
		goto b
	}
	Fn12435(m, g, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn14333(m *base.Module, l0 int32) {
	a := m.M
	var B, C, b, D, i, E, j, F, e, f, G, H, k, I, J, K int32
	var l, L, n, N, o, O, p, q, P, Q, R, S, r, T, s, U int32
	var t, u, V, W, X, Y, Z int32
	var c, g, v, w, x, d, h, y, z, A float64
	B = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 430952723513347
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == B {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 209534274502657
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	if j == E {
		goto b
	}
	F = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100341
	e = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[205]))
	if f == G {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[206]))
	if f != H {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100342
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	I = *(*int32)(unsafe.Add(a, _consts[207]))
	J = *(*int32)(unsafe.Add(a, _consts[208]))
	Fn14355(m, l0, k, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100343
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if e == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100344
	L = *(*int32)(unsafe.Add(a, _consts[209]))
	n = Fn14256(m, e, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100345
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = Fn14250(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = float64(0.02)
	g = *(*float64)(unsafe.Add(a, uint32(o)+8))
	if base.F64_ne(c, c) != 0 {
		w = c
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
	x = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100346
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	q = Fn18644(m, base.F64_mul(x, float64(72)))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100347
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	Q = *(*int32)(unsafe.Add(a, _consts[209]))
	Fn14355(m, l0, p, Q, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100348
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	S = *(*int32)(unsafe.Add(a, _consts[210]))
	r = Fn14256(m, e, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100349
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	s = Fn14250(m, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = float64(0.02)
	h = *(*float64)(unsafe.Add(a, uint32(s)+8))
	if base.F64_ne(d, d) != 0 {
		z = d
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto d
	}
	A = h
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100350
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = Fn18644(m, base.F64_mul(A, float64(72)))
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100351
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	W = *(*int32)(unsafe.Add(a, _consts[210]))
	Fn14355(m, l0, t, W, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 48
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
e:
	x = w
	goto j
c:
	if base.F64_ge(c, g) != 0 {
		goto m
	}
	v = g
n:
	w = v
	goto e
m:
	v = c
	goto n
f:
	A = z
	goto l
d:
	if base.F64_ge(d, h) != 0 {
		goto o
	}
	y = h
p:
	z = y
	goto f
o:
	y = d
	goto p
}
func Fn14433(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, z, c, A, B, C, e, D, E, h, F, G, l, i int32
	var H, j, I, n, J, K, o, p, d, L, N, O, q, f, P, r int32
	var s, k, t, g, Q, R, u, S, T, U, v, V, W int32
	var w int64
	_ = T
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 466579477233669
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	c = Fn22911(m, 82648584)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108635
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn3962(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108636
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	C = *(*int32)(unsafe.Add(a, _consts[211]))
	e = Fn14408(m, l0, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	E = 0
	h = *(*int32)(unsafe.Add(a, _consts[212]))
	if h == E {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	q = h
e:
	f = Fn5063(m, q, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108645
	if f == r {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s < 1 {
		goto c
	}
	k = (f + 15) & -4
	t = s
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108646
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108648
	Q = Fn1709(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108649
	u = Fn1740(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	if c == 0 {
		goto b
	}
	T = Fn3472(m, c, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	v = t + -1
	if v != 0 {
		k = k + 4
		t = v
		goto f
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return c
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108638
	F = *(*int32)(unsafe.Add(a, _consts[213]))
	G = *(*int32)(unsafe.Add(a, _consts[214]))
	l = 0
	i = Fn5117(m, F, G, 1, 2, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108639
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = Fn5127(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108640
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	n = Fn5133(m, i, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108641
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	K = *(*int32)(unsafe.Add(a, _consts[215]))
	o = 0
	p = -1
	d = Fn5102(m, K, o, n, o, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108642
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	Fn5103(m, i, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[212])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108644
	if d == O {
		goto b
	}
	q = d
	goto e
}
func Fn14754(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var t, u, b, v, g, w, c, x, y, z, n, e, A, B, C, D int32
	var o, E, h, F, i, f, G, H, I, J, p, K, d, L, j, N int32
	var O, q, P, r, k, l, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, s, ac float64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 131499
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	g = Fn14796(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131501
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn3477(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131502
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131503
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y < z {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131505
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	e = Fn3618(m, g, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131507
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+32))
	if D == 83717536 {
		h = e
		goto h
	}
	o = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	h = o
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131508
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F <= 0 {
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32((h+19)&-8)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131510
	if i != 0 {
		l = i
		s = X
		goto d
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
a:
	return float64(0)
c:
	Fn22930(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+164))
	ac = m.T0[S].(func(*base.Module, int32) float64)(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return base.F64_add(s, ac)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 131517
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P <= q {
		goto c
	}
	ab = *(*float64)(unsafe.Add(a, uint32(j)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131519
	if k == r {
		goto b
	}
	l = k
	s = ab
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131511
	f = Fn3478(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131513
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+32))
	if J == 83717536 {
		d = f
		goto i
	}
	p = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	d = p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131514
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L <= 1 {
		goto c
	}
	j = (d + 19) & -8
	Y = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131515
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N <= 0 {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 131516
	aa = Fn14798(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if base.F64_ge(base.F64_sub(Y, Z), base.F64_add(aa, float64(-0.001))) == 0 {
		goto f
	}
	goto e
	goto e
}
func Fn14872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, s, t, u, l, v, d, w, c, x, y, z, A int32
	var B, C, D, E, e, f, F, G, H, I, J, n, g, K, L, N int32
	var O, P, Q int32
	var h, i, j, k, o, R float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 169374
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169375
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+184))
	l = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169376
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	d = Fn14871(m, l0, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169377
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169378
	i = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn12007(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169379
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169380
	j = base.F64_mul(i, float64(0.5))
	Fn12013(m, c, float64(0), j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169381
	k = base.F64_mul(h, float64(0.25))
	Fn12015(m, c, k, float64(0))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169382
	o = base.F64_sub(h, k)
	Fn12015(m, c, o, float64(0))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169383
	Fn12015(m, c, h, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169384
	Fn12015(m, c, o, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169385
	Fn12015(m, c, k, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169386
	Fn12015(m, c, float64(0), j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169387
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	R = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169389
	f = Fn12079(m, e, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169391
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+120))
	m.T0[I].(func(*base.Module, int32, int32))(m, f, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 169393
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == n {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+148))
	m.T0[N].(func(*base.Module, int32, int32))(m, g, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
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
a:
	return
}
func Fn15452(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32142
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 83194056)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[216]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[217])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32144
	f = Fn22911(m, 83194056)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32145
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[218]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[219])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32146
	g = Fn22911(m, 83194056)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32147
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[220]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[221])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32148
	h = Fn22911(m, 83194056)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[222]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[223])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32150
	i = Fn22911(m, 83194056)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32151
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[224]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[225])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32152
	c = Fn22911(m, 83194056)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32153
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[226]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[227])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32154
	Z = Fn25510(m, 83194056)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[217]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[228])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[219]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[221]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[223]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[225]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15650(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, r, s, t, u, e, v, w, x int32
	var d, y, h, z, A, B, C, D, E, F, G, f, H, I, J, K int32
	var i, L, g, N, O, P, j, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	_, _, _, _, _ = k, t, R, U, ad
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26077
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26078
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	p = *(*int32)(unsafe.Add(a, _consts[229]))
	Fn1721(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26079
	s = *(*int32)(unsafe.Add(a, _consts[230]))
	t = Fn1723(m, c, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26081
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+224))
	d = m.T0[x].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26082
	if d == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26083
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+108))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26084
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	f = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26087
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-2219) < 12 {
		g = f
		goto f
	}
	i = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	g = i
f:
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+100))
	j = m.T0[P].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26088
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	R = Fn1723(m, c, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26089
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	T = *(*int32)(unsafe.Add(a, _consts[231]))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26083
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
		goto e
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26090
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ad = Fn1586(m, c, 41)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26091
	af = Fn1573(m, c)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ah
		m.G0 = b + 32
		return af
	}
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
}
func Fn16358(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48185
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 83236064)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48186
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[232]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[233])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48187
	f = Fn22911(m, 83236064)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48188
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[234]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[235])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48189
	g = Fn22911(m, 83236064)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48190
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[236]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[237])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48191
	h = Fn22911(m, 83236064)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[238]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[239])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48193
	i = Fn22911(m, 83236064)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48194
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[240]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[241])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 48195
	c = Fn22911(m, 83236064)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48196
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[242]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[243])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 48197
	Z = Fn25510(m, 83236064)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[233]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[244])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[235]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[237]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[239]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[241]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16561(m *base.Module) {
	a := m.M
	var l, n, b, o, e, p, q, k, r, s, t, f, u, v, w, x int32
	var y, z, g, A, B, C, D, E, F, h, G, H, I, J, K, L int32
	var i, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126291
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = Fn22911(m, 83245928)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126292
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	k = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = base.I32_div_s(e-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[245])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126293
	f = Fn22911(m, 83245928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126294
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[147]))
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = base.I32_div_s(f-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[246])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126295
	g = Fn22911(m, 83245928)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = *(*int32)(unsafe.Add(a, _consts[247]))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[248])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126297
	h = Fn22911(m, 83245928)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126298
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	H = *(*int32)(unsafe.Add(a, _consts[249]))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(h-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[250])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126299
	i = Fn22911(m, 83245928)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126300
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	O = *(*int32)(unsafe.Add(a, _consts[251]))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = base.I32_div_s(i-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[252])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126301
	c = Fn22911(m, 83245928)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126302
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	U = *(*int32)(unsafe.Add(a, _consts[253]))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[254])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126303
	Z = Fn25510(m, 83245928)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Fn22907(m, Z, 6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[245]))
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		ag = base.I32_div_s(j-af, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ae+ag))) = uint8(ac)
		d = (j + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
		*(*int32)(unsafe.Add(a, _consts[255])) = j
		ah = *(*int32)(unsafe.Add(a, _consts[246]))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[248]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[250]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
		ak = *(*int32)(unsafe.Add(a, _consts[252]))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = al
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, j, t, f, u, v, w, x, y, c, d, z, A int32
	var B, C, D, k, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var h, i, R, l, S, T, U, n, V, W, X, o, Y, Z, e, aa int32
	var ab, g, ac, ad int32
	var p int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 259613593174020
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	j = *(*int32)(unsafe.Add(a, _consts[256]))
	if j&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[256])) = j | 1
	Fn16648(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	if l0 == 0 {
		g = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60447
	f = Fn22911(m, 82679816)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60448
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	v = *(*int32)(unsafe.Add(a, _consts[257]))
	Fn4241(m, f, l0, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60449
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	x = Fn4243(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		g = l1
		goto d
	}
	c = l1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60450
	d = Fn4244(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60451
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60452
	A = *(*int32)(unsafe.Add(a, _consts[258]))
	B = Fn1736(m, d, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60454
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[259]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if c == D {
		goto b
	}
	E = Fn16894(m, c, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60449
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	aa = Fn4243(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		c = e
		goto f
	}
	g = e
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	m.G0 = b + 32
	return g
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60455
	G = *(*int32)(unsafe.Add(a, _consts[260]))
	H = Fn1736(m, d, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60456
	J = *(*int32)(unsafe.Add(a, _consts[261]))
	K = Fn1736(m, d, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60457
	N = *(*int32)(unsafe.Add(a, _consts[262]))
	O = Fn1736(m, d, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60459
	Q = 0
	h = *(*int32)(unsafe.Add(a, _consts[263]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == Q {
		goto b
	}
	i = Fn12281(m, h, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i != 0 {
		goto j
	}
	g = 0
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60465
	X = 0
	o = *(*int32)(unsafe.Add(a, _consts[259]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if c == X {
		goto b
	}
	Y = Fn16894(m, c, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Y
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60463
	U = 0
	n = *(*int32)(unsafe.Add(a, _consts[264]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if c == U {
		goto b
	}
	V = Fn16894(m, c, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = V
	goto c
j:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60461
	if c == l {
		goto b
	}
	S = Fn16895(m, c, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
	goto c
}
func Fn17008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, z, c, A, d, B, C, h, f, D, E, g, F, p int32
	var G, i, j, e, q, H, k, r, s, I, t, J, u, K, v, L int32
	var N, O, l, n, P, Q, R, S, T int32
	var o, w int64
	var U float64
	_ = x
	x = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 636638707318790
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	c = Fn17010(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148230
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148231
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B <= c {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32((d+15)&-4+c<<2)))
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	n = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148247
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if P <= c {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32((n+15)&-4+c<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
	return Q
a:
	return 0
c:
	Fn22930(m)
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
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148232
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if c == 0 {
		g = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148234
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	D = Fn16960(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = D
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148236
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148237
	U = Fn17011(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = Fn17012(m, g, U)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148239
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if i == 0 {
		goto b
	}
	q = Fn16409(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148241
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if k == 0 {
		goto b
	}
	s = Fn16418(m, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148243
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	if j == 0 {
		goto b
	}
	t = Fn18015(m, j, q, p, r, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = b + 32
	w = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = w
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148244
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148245
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K <= c {
		goto c
	}
	v = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = base.I32_div_s(e-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4+c<<2))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148246
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == v {
		goto b
	}
	n = l
	goto e
}
func Fn17254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, b, D, E, e, F, G, i, j, c, H, I, J, k, f int32
	var K, L, N, O, o, P, d, Q, p, q, r, R, l, s, S, g int32
	var T, t, U, u, v, w, x, y, V, z, W, X, Y, Z, aa, n int32
	var ab, ac int32
	var h, A int64
	_ = W
	B = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == B {
		goto d
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150990
	e = Fn22911(m, 82646704)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150991
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn3419(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150992
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150994
	j = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	c = Fn3477(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150995
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150996
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(I < J) == 0 {
		n = e
		goto c
	}
	k = b + 28
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150997
	f = Fn3478(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150999
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if O&-2 == 4954 {
		d = f
		goto f
	}
	o = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	d = o
f:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, _consts[245]))
	if base.B2i32(Q == p) == base.B2i32(l1 != p) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151000
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = Fn16552(m, d, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151001
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	s = Fn16546(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151003
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if g == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[265]))
	if g == T {
		goto h
	}
	t = 89443304
i:
	U = *(*int32)(unsafe.Add(a, _consts[266]))
	if g == U {
		goto j
	}
	u = t
k:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151005
	w = *(*int32)(unsafe.Add(a, uint32(d)+32))
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if l == 0 {
		goto b
	}
	y = Fn17997(m, l, s, v, r, x, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = A
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	z = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 151007
	if e == z {
		goto b
	}
	W = Fn3413(m, e, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 150996
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Y < Z {
		goto e
	}
	n = e
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 48
	return n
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
	aa = *(*int32)(unsafe.Add(a, _consts[267]))
	n = aa
	goto c
a:
	return 0
h:
	t = 89443436
	goto i
j:
	u = 89443440
	goto k
}
func Fn17368(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, b, o, w, d, e, x, p, y, f, z, g, A, h, B int32
	var i, C, j, k, D, q, r, E, c, F, l, G, n, H, I, J int32
	var s, K int32
	var t int64
	var L, N, O, P, Q float64
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 650940948414469
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if l1 == u {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if w != 0 {
		s = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151560
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151562
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	L = Fn15477(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151563
	p = Fn12062(m, L)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151565
	f = Fn16962(m, l1, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151566
	g = Fn17363(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151568
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	N = Fn16973(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151570
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if i == 0 {
		goto b
	}
	O = Fn16972(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151571
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k == 0 {
		goto b
	}
	P = Fn15477(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151574
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if g == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151575
	r = Fn16970(m, base.F64_sub(base.F64_sub(N, O), P), float64(1))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151576
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	c = Fn22911(m, 83039216)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151578
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if l == 0 {
		goto b
	}
	Q = Fn16972(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151579
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = float64(10)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151581
	if f == 0 {
		goto b
	}
	n = Fn16962(m, f, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151583
	Fn16971(m, g, n, r, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = J
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 48
	return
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
a:
	return
}
func Fn17446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, b, r, s, t, u, c, v, w, x, y, g, z, A, B int32
	var C, d, D, E, F, G, h, H, e, I, f, J, i, K, l, j int32
	var L, n, o, N, O, P, Q, R, S, T, U, V, W int32
	var k int64
	var X, Y float64
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 560012195790854
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l1 == p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130389
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+128))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130390
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+136))
	g = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130391
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130392
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+128))
	d = m.T0[C].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130393
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+136))
	h = m.T0[G].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130394
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	e = Fn17447(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130395
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn17447(m, l0, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	if e == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130398
	i = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto c
	}
	X = Fn15477(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130401
	j = *(*int32)(unsafe.Add(a, uint32(f)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == l {
		goto c
	}
	Y = Fn15477(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if base.F64_le(X, Y) == n {
		goto d
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130402
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+104))
	m.T0[P].(func(*base.Module, int32, int32))(m, d, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 48
	return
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
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130403
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+104))
	m.T0[T].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, b, u, d, i, v, w, x, y, e, z, j, A, B, C int32
	var f, D, k, l, n, o, E, p, F, G, H, g, I, q, J, K int32
	var L, N, h, O, r, P, Q, R, S, T, U, V int32
	var W, c, X float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177257
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	if l2 == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177258
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = Fn17493(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177259
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177260
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+192))
	e = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177262
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+192))
	f = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177263
	if d == k {
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)+8))
	c = base.F64_mul(W, float64(0.5))
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto c
	}
	o = base.I32_trunc_sat_f64_s(c)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177265
	E = 0
	p = *(*int32)(unsafe.Add(a, _consts[268]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if f == E {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+192))
	g = m.T0[H].(func(*base.Module, int32, int32) int32)(m, f, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177266
	q = Fn12063(m, base.F64_convert_i32_s(o))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177268
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+192))
	h = m.T0[N].(func(*base.Module, int32, int32) int32)(m, g, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177269
	X = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	r = Fn13861(m, X)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177271
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if h == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+120))
	m.T0[S].(func(*base.Module, int32, int32))(m, h, r)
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
c:
	if base.F64_gt(c, float64(0)) != 0 {
		goto e
	}
	l = -2147483648
f:
	if base.F64_ne(c, c) != 0 {
		goto g
	}
	n = l
h:
	o = n
	goto d
e:
	l = 2147483647
	goto f
g:
	n = 0
	goto h
}
func Fn17988(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, e, q, r, s, t, f, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var g, d, h, i, j float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156080
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = Fn22911(m, 83119808)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156081
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn13868(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156082
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156083
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if q != 0 {
		goto d
	}
	g = float64(1)
e:
	d = base.F64_mul(g, float64(10))
	r = Fn17566(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[269]))
	if r == t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156085
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	u = Fn17566(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[270]))
	if u == w {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156086
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13873(m, c, d, float64(-4))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156087
	h = float64(0)
	Fn13873(m, c, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156088
	Fn13873(m, c, d, float64(4))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156089
	Fn13873(m, c, base.F64_add(d, base.F64_mul(g, float64(-4))), float64(0))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return c
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = float64(-1)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156093
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = base.F64_add(d, float64(-1))
	Fn13873(m, c, j, float64(-4))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156094
	Fn13873(m, c, float64(-1), float64(0))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156095
	Fn13873(m, c, j, float64(0))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156090
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = base.F64_add(d, float64(-1))
	Fn13873(m, c, i, float64(0))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156091
	Fn13873(m, c, float64(-1), float64(0))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156092
	Fn13873(m, c, i, float64(4))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, u, b, v, c, d, w, g, x, y, z, h, A, p, B, C int32
	var e, i, q, j, r, s, k, D, l, n, E, t, f, F, G, H int32
	var I, J, K, L, N, O int32
	o = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 43283
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43284
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	w = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 46293
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	if g == w {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y == x {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	z = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 46293
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	if h == z {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if A != 0 {
		goto d
	}
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43288
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43289
	if j == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43290
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if r < q {
		goto e
	}
	s = r
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43291
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if D != 0 {
		goto g
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43292
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n == l {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if E == 0 {
		t = l
		goto h
	}
g:
	t = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 43293
	f = Fn22911(m, 83308112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43294
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	G = Fn18237(m, s, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(f-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
	return f
a:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43287
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	B = Fn18188(m, c, p)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		e = B
		goto b
	}
c:
	return 0
e:
	s = q
	goto f
}
func Fn18667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, r, b, s, t, u, v, d, w, x, y, z, g, A, h, B int32
	var j, k, l, C, D, E, F, c, G, n, H, I, J, K, e, L int32
	var N, O, P, o, p, Q, R, S, T, f, U, q, V, W, X, Y int32
	var Z, aa int32
	var ab float64
	i = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 180749
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if l1 == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180750
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+164))
	d = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180752
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	g = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn12395(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180755
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h != 0 {
		j = h
		k = 180756
		goto c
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
	l = Fn12321(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+192))
	c = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l1, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180759
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180760
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+120))
	m.T0[J].(func(*base.Module, int32, int32))(m, c, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180761
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+108))
	ab = m.T0[O].(func(*base.Module, int32) float64)(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.F64_gt(ab, float64(2)) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180762
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = Fn12025(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180763
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+192))
	f = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180765
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if f == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+120))
	m.T0[X].(func(*base.Module, int32, int32))(m, f, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 180757
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	j = g
	k = 180758
	goto c
}
func Fn19114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, u, v, w, h, x, c, y, d, z, A, B, e int32
	var C, j, i, D, k, E, F, G, H, I, l, f, g, J, K, L int32
	var N, n, O, o, P, Q, R, S, T, U int32
	var p int64
	var V, W, X, Y, Z, aa, q float64
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 742857543516164
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if l1 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172961
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+184))
	h = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172962
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn13616(m, l0, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172964
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+152))
	e = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172965
	if c == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172966
	V = *(*float64)(unsafe.Add(a, uint32(c)+8))
	W = *(*float64)(unsafe.Add(a, uint32(c)+16))
	i = Fn13684(m, V, W)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172968
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	k = Fn13685(m, i, float64(5))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172969
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+120))
	m.T0[H].(func(*base.Module, int32, int32))(m, l1, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172970
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if e == l {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(e)+8))
	Z = *(*float64)(unsafe.Add(a, uint32(e)+16))
	aa = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172971
	g = Fn22911(m, 83039216)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172972
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	q = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_mul(base.F64_sub(aa, Z), q)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_mul(base.F64_sub(X, Y), q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172973
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+192))
	n = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 172975
	if f == o {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+148))
	m.T0[R].(func(*base.Module, int32, int32))(m, f, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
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
func Fn19154(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, e, p, q, r, s, c, t, u, v, w, x, y int32
	var z, A, B, f, C, D, E, F, g, G, d, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, h, U, i, j, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 572918572515332
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	e = Fn19146(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 133395
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+224))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 133396
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 133397
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+108))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 133398
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	f = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 133400
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-1) < 2 {
		d = f
		goto f
	}
	g = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 133401
	H = *(*int32)(unsafe.Add(a, _consts[271]))
	I = Fn2174(m, d, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 133402
	K = *(*int32)(unsafe.Add(a, _consts[272]))
	L = Fn2174(m, d, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 133403
	O = *(*int32)(unsafe.Add(a, _consts[273]))
	P = Fn2174(m, d, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 133404
	R = *(*int32)(unsafe.Add(a, _consts[274]))
	S = Fn2174(m, d, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 133405
	h = Fn19150(m, l0, d, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 133406
	i = *(*int32)(unsafe.Add(a, _consts[275]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn19144(m, b, i, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 133407
	Fn19155(m, l0, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 133408
	Fn19155(m, l0, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 133397
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+108))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto e
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return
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
func Fn19561(m *base.Module, l0 int32) {
	a := m.M
	var q, r, b, s, t, h, u, v, w, i, j, x, y, z, A, B int32
	var C, k, c, D, E, l, F, G, H, I, J, K, n, d, L, N int32
	var O, e, P, f, Q, o, R, S, T, p, U, g, V, W, X, Y int32
	_, _, _ = y, G, S
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 27826
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l0 == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27827
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[276]))
	h = Fn1952(m, l0, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27828
	v = Fn1709(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = base.B2i32(h != 0)
	if v <= i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27830
	j = Fn1702(m, l0, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 120194659778560
	A = Fn1930(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	if j == 95 {
		goto e
	}
	if A == 0 {
		goto c
	}
e:
	if h != 0 {
		goto f
	}
	k = 1
g:
	c = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27831
	D = Fn1709(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= c {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27833
	l = Fn1702(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 120198954745856
	I = Fn1931(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	n = c + 1
	if l == 95 {
		c = n
		goto d
	}
	if I != 0 {
		c = n
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27834
	d = Fn22911(m, 82569200)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27835
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27836
	O = *(*int32)(unsafe.Add(a, _consts[277]))
	e = Fn1572(m, d, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27838
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27840
	if f == o {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[278]))
	S = Fn1572(m, f, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 27841
	p = Fn1573(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27842
	g = Fn23467(m, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27844
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	Fn22925(m, g)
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
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 48
	return
f:
	k = 2
	goto g
}
func Fn19779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, u, b, v, w, p, c, x, y, d, z, A, q, e, B, C int32
	var r, f, D, g, E, F, h, G, i, H, I, j, J, k, K, L int32
	var l, N, n, O, P, s, o, Q, R, S int32
	_, _, _ = t, E, K
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int32)(unsafe.Add(a, _consts[279]))
	if l3 == w {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177660
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn19760(m, p, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[280]))
	if l3 == y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177662
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	z = Fn3917(m, d, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177664
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == q {
		goto b
	}
	B = Fn19755(m, e, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177665
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	f = Fn19760(m, r, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177667
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	E = Fn3462(m, g, f, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177669
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	Fn19496(m, h, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177670
	i = Fn22911(m, 83384968)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn21080(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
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
e:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177680
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o == s {
		goto b
	}
	Fn19759(m, o, l1, l2, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177675
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	K = Fn3462(m, k, c, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177676
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn19496(m, l, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177677
	n = Fn22911(m, 83385224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177678
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn21080(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177673
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	Fn19759(m, j, l1, l2, l3, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, u, v, w, x, y, e, z, A, B, C int32
	var h, D, i, j, E, F, G, H, f, I, J, K, L, k, N, l int32
	var n, O, c, P, Q, R, S, o, T, U, V, W, X, Y, Z, g int32
	var aa, ab, ac int32
	var p int64
	_, _ = q, U
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 63153199120388
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	d = Fn22911(m, 83034216)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14705
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn11875(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14706
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14707
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+100))
	e = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l4, v)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14710
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-1777) {
		i = e
		goto c
	}
	h = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
c:
	j = Fn19924(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14711
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+100))
	f = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l4, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14714
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if 4294967293 < uint32(L+-1777) {
		l = f
		goto d
	}
	k = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
d:
	n = Fn19924(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14715
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	c = Fn22911(m, 82679816)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14716
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn4241(m, c, j, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 14717
	R = Fn4243(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14718
	o = Fn4244(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14719
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	U = Fn11878(m, d, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 14717
	W = Fn4243(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14720
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 65979287601152
	g = Fn22911(m, 83387520)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
		ab = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = ab
		m.G0 = b + 48
		return g
	}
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
func Fn20384(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, d, w, x, j, y, k, z, l, n, f, g, c int32
	var A, h, B, e, C, D, E, F, G, o, p, q, H, i, I, r int32
	var J, K, L, N, O int32
	var s int64
	_, _ = t, C
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 196400264511492
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	d = Fn22911(m, 83402192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45729
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn20327(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45730
	if l0 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45731
	Fn19379(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45732
	k = Fn19369(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	l = 0
	n = k
	f = l
	g = l
d:
	if f != 0 {
		goto e
	}
	switch n + -41 {
	case 0, 3:
		goto f
	default:
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45736
	c = Fn20385(m, g, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45737
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45738
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, _consts[281]))
	if h == B {
		goto g
	}
	e = c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[282]))
	E = *(*int32)(unsafe.Add(a, _consts[283]))
	Fn20332(m, d, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45731
	Fn19379(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45732
	if h == E {
		goto i
	}
	o = 0
j:
	if h == D {
		goto k
	}
	p = o
l:
	q = Fn19369(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		n = q
		f = f + p
		g = e
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 45733
	i = Fn22911(m, 83355544)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45734
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	J = *(*int32)(unsafe.Add(a, _consts[284]))
	Fn19355(m, i, J, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 45735
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, i)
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
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return d
g:
	e = g
	goto h
i:
	o = -1
	goto j
k:
	p = 1
	goto l
}
func Fn20723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, b, o, p, e, q, r, h, s, t, f, u, v, i, w int32
	var x, y, z, d, c, A, B, j, k, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab int32
	var l int64
	_, _, _, _, _, _, _, _ = D, F, I, L, O, R, U, W
	g = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 333177793019909
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if l2 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77575
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[285]))
	e = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77576
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	r = *(*int32)(unsafe.Add(a, _consts[124]))
	h = Fn15667(m, l2, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77577
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	t = *(*int32)(unsafe.Add(a, _consts[68]))
	f = Fn15667(m, l2, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77578
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	v = *(*int32)(unsafe.Add(a, _consts[286]))
	i = Fn15667(m, l2, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77579
	x = *(*int32)(unsafe.Add(a, _consts[287]))
	y = Fn15667(m, l2, x, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77580
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77581
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn1584(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	j = 77583
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if e != 0 {
		goto f
	}
	k = 45832
g:
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[288])))
	D = Fn1723(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77584
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	F = Fn1723(m, c, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	H = *(*int32)(unsafe.Add(a, _consts[125]))
	I = Fn1723(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77586
	K = *(*int32)(unsafe.Add(a, _consts[289]))
	L = Fn1723(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77587
	O = Fn1723(m, c, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77588
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[290]))
	R = Fn1723(m, c, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77589
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	T = *(*int32)(unsafe.Add(a, _consts[291]))
	U = Fn1723(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77590
	W = Fn1723(m, c, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77591
	Y = Fn1573(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 48
	return Y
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
d:
	j = 77582
	goto e
f:
	k = 45828
	goto g
}
func Fn20771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, f, o, p, g, q, c, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, e, H, d, I, J int32
	var K, L, N, O, P, Q, h, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac int32
	var i int64
	_, _, _, _, _, _, _, _ = u, w, z, B, E, P, S, V
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 333431196090372
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l2 == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77634
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[292]))
	f = Fn15667(m, l2, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77635
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	p = *(*int32)(unsafe.Add(a, _consts[293]))
	g = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77638
	t = *(*int32)(unsafe.Add(a, _consts[294]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77639
	w = Fn1723(m, c, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77640
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	y = *(*int32)(unsafe.Add(a, _consts[295]))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77641
	B = Fn1723(m, c, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77642
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[125]))
	E = Fn1723(m, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77643
	G = *(*int32)(unsafe.Add(a, _consts[296]))
	e = Fn15667(m, l2, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77644
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	d = Fn22911(m, 82679816)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77645
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	J = *(*int32)(unsafe.Add(a, _consts[257]))
	Fn4241(m, d, e, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 77646
	L = Fn4243(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77647
	O = *(*int32)(unsafe.Add(a, _consts[297]))
	P = Fn1723(m, c, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77648
	h = Fn4244(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 77649
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	S = Fn1723(m, c, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 77650
	U = *(*int32)(unsafe.Add(a, _consts[125]))
	V = Fn1723(m, c, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 77646
	X = Fn4243(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 77651
	Z = Fn1573(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return Z
c:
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
func Fn21079(m *base.Module, l0 int32) {
	a := m.M
	var f, A, b, i, j, n, g, o, p, q, B, C, D, E, F, G int32
	var r, s, d, c, h, e, H, I, J, K, L, t, N, u, O, P int32
	var Q, R, S, T, v, w, x, k, y, z, U, l, V, W, X, Y int32
	var Z int64
	_ = B
	f = 0
	A = m.G0
	b = A - 208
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
		d = g
		c = o
		h = p
		e = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 17090
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	D = Fn25522(m, 83436656)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	Fn1612(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	r = b + 8
	s = b + 4
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	d = b + 180
	c = i
	h = 0
	e = j
e:
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 17091
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	H = Fn25522(m, 83436656)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 208
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto h
b:
	goto i
a:
	T = int32(m.ExcTag)
	Z = int64(m.ExcVals[0])
	m.ExcPending = 0
	if T == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(L)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if h != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	N = 0
	u = *(*int32)(unsafe.Add(a, _consts[298]))
	*(*int32)(unsafe.Add(a, _consts[298])) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 17092
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	O = Fn25522(m, 83436656)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 17093
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, t, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
j:
	v = int32(Z)
	m.G0 = b
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(v+w)))
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	y = b + w
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if z == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if U == y {
		goto m
	}
	l = 0
n:
	if l != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(b)+204))
		W = *(*int32)(unsafe.Add(a, uint32(b)+200))
		X = *(*int32)(unsafe.Add(a, uint32(b)+196))
		n = l
		g = X
		o = W
		p = x
		q = V
		goto d
	}
	Fn95(m, k, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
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
	l = z
	goto n
}
func Fn21080(m *base.Module, l0 int32) {
	a := m.M
	var f, A, b, i, j, n, g, o, p, q, B, C, D, E, F, G int32
	var r, s, d, c, h, e, H, I, J, K, L, t, N, u, O, P int32
	var Q, R, S, T, v, w, x, k, y, z, U, l, V, W, X, Y int32
	var Z int64
	_ = B
	f = 0
	A = m.G0
	b = A - 208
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
		d = g
		c = o
		h = p
		e = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 17094
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	D = Fn25522(m, 83436656)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	Fn1612(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	r = b + 8
	s = b + 4
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	d = b + 180
	c = i
	h = 0
	e = j
e:
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 17095
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	H = Fn25522(m, 83436656)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 208
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto h
b:
	goto i
a:
	T = int32(m.ExcTag)
	Z = int64(m.ExcVals[0])
	m.ExcPending = 0
	if T == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(L)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if h != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	N = 0
	u = *(*int32)(unsafe.Add(a, _consts[298]))
	*(*int32)(unsafe.Add(a, _consts[298])) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 17096
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	O = Fn25522(m, 83436656)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 17097
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, t, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
j:
	v = int32(Z)
	m.G0 = b
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(v+w)))
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	y = b + w
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if z == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if U == y {
		goto m
	}
	l = 0
n:
	if l != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(b)+204))
		W = *(*int32)(unsafe.Add(a, uint32(b)+200))
		X = *(*int32)(unsafe.Add(a, uint32(b)+196))
		n = l
		g = X
		o = W
		p = x
		q = V
		goto d
	}
	Fn95(m, k, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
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
	l = z
	goto n
}
func Fn21349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, b, p, k, q, r, s, f, t, u, v, w, c, x, y int32
	var z, A, B, C, D, d, E, F, g, G, e, H, I, J, h, K int32
	var i, L, N, O, l, P, Q, R, j, S, T, U, V int32
	_, _, _ = n, N, S
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, _consts[299]))
	if k == q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[300]))
	if k != r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = s
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32178
	if d == 0 {
		goto b
	}
	E = Fn3917(m, d, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32179
	g = Fn22911(m, 83448440)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32180
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	e = Fn22911(m, 82569200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32181
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32182
	J = *(*int32)(unsafe.Add(a, _consts[301]))
	h = Fn1572(m, e, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32184
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32186
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	N = Fn1586(m, i, 39)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32187
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn1573(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32188
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn21339(m, g, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32189
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32175
	c = Fn22911(m, 82673568)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32176
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn4057(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = base.I32_div_s(l0-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	D = *(*int32)(unsafe.Add(a, _consts[300]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	d = c
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32172
	f = Fn22911(m, 82587408)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32173
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	u = *(*int32)(unsafe.Add(a, _consts[302]))
	Fn1605(m, f, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32174
	Fn22925(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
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
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32191
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	S = Fn4068(m, j, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return
}
func Fn21502(m *base.Module, l0 int32, l1 int32, l2 float32) float32 {
	a := m.M
	var l, B, b, C, D, n, E, o, g, p, d, F, c, G, q, H int32
	var I, h, i, J, r, K, s, L, t, u, e, N, v, f, j, w int32
	var x, y, O, P, z, A, Q, R, k, S int32
	l = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if D == l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52317
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52318
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	n = Fn1709(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n < 1 {
		goto d
	}
	o = 0
	g = o
	p = o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52319
	d = Fn1702(m, l1, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if d < 128 {
		goto h
	}
	if uint32(d+-256) < 4294967200 {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52320
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52321
	if d < 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G <= d {
		goto c
	}
	s = (c+15)&-4 + d<<2
j:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L + p
	u = g + 1
	if n != u {
		g = u
		p = t
		goto g
	}
	k = t
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return base.F32_mul(l2, base.F32_mul(base.F32_convert_i32_s(k), float32(0.001)))
d:
	k = 0
	goto e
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52327
	e = Fn21504(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52328
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v < 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = e + 12
	w = 0
	x = v
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52329
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52330
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52331
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O <= y {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+y<<2)))
	z = P + w
	A = x + -1
	if A != 0 {
		j = j + 1
		w = z
		x = A
		goto k
	}
	k = z
	goto e
a:
	return float32(0)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52322
	q = *(*int32)(unsafe.Add(a, _consts[303]))
	if q&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[303])) = q | 1
	Fn21500(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52324
	I = 0
	h = *(*int32)(unsafe.Add(a, _consts[304]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == I {
		goto b
	}
	i = Fn21503(m, h, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52325
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if c == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52326
	if i < 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K <= i {
		goto c
	}
	s = (c+15)&-4 + i<<2
	goto j
}
func Fn21606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, b, H, I, J, p, K, q, L, f, N, O, P, r, s int32
	var t, Q, R, g, S, T, U, d, V, W, X, j, u, Y, Z, aa int32
	var ab, ac, v, w, x, k, ad, ae, af, y, c, ag, ah, ai, aj, ak int32
	var al, am, an, l, ao, ap, aq, n, z, ar, as, at, au, av int32
	var h, o, A, B, e, C, D, E, i, aw, ax, ay, az float32
	_, _, _ = F, T, as
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94554
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	I = Fn21533(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94555
	if l1 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94557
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	as = Fn21517(m, n, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = au
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94568
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94569
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = Fn22911(m, 83469880)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94570
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	ae = 0
	af = m.G0
	y = 16
	c = af - y
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 863795232636928
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = Fn21535(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201119
	ai = Fn21535(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201120
	aj = Fn21535(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201121
	ak = Fn21535(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201123
	i = float32(255)
	aw = Fn21532(m, base.F32_div(base.F32_convert_i32_s(ah), i))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201124
	ax = Fn21532(m, base.F32_div(base.F32_convert_i32_s(ai), i))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201125
	ay = Fn21532(m, base.F32_div(base.F32_convert_i32_s(aj), i))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 201126
	az = Fn21532(m, base.F32_div(base.F32_convert_i32_s(ak), i))
	a = m.M
	Fn21531(m, k, ae, aw, ax, ay, az)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	m.G0 = c + y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94571
	Fn21593(m, l0, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94572
	Fn21591(m, l0, x, w, v)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94574
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[305]))
	ap = Fn21519(m, l, ao)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		n = ap
		z = 94576
		goto c
	}
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = K << 3
	L = *(*int32)(unsafe.Add(a, uint32(p+q)+16))
	if uint32(L+-4539) < 4294967294 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94557
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	r = l1
	s = p
	t = q
g:
	Q = *(*int32)(unsafe.Add(a, uint32(s+t)+100))
	h = m.T0[Q].(func(*base.Module, int32) float32)(m, r)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 94559
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = Fn22911(m, 83457880)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94560
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	o = base.F32_div(base.F32_convert_i32_s(R), float32(255))
	T = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 408640368410624
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	A = float32(1)
	if base.F32_gt(h, A) != 0 {
		goto h
	}
	B = h
i:
	if base.F32_lt(h, float32(0)) != 0 {
		goto j
	}
	e = B
k:
	C = float32(1)
	if base.F32_gt(o, C) != 0 {
		goto l
	}
	D = o
m:
	if base.F32_lt(o, float32(0)) != 0 {
		goto n
	}
	E = D
o:
	Fn21531(m, g, 1, e, e, e, E)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(g)+28)) = e
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94561
	Fn21593(m, l0, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94563
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	u = Fn21524(m, j, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94565
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Z = *(*int32)(unsafe.Add(a, _consts[306]))
	aa = Fn21519(m, u, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = aa
	z = 94567
	goto c
f:
	f = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94557
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	r = f
	s = P
	t = O << 3
	goto g
h:
	B = A
	goto i
j:
	e = float32(0)
	goto k
l:
	D = C
	goto m
n:
	E = float32(0)
	goto o
}
func Fn21825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, u, b, v, w, x, p, y, z, q, d, c, j, f, g, A int32
	var B, C, D, k, r, E, s, t, F, G, l, H, I, J, n, h int32
	var i, K, L, e, N, O, P int32
	_ = A
	o = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if l3 == o {
		e = o
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if w != 0 {
		goto f
	}
	d = l2
	c = l3
	j = 0
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170585
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170586
	A = Fn4163(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d|c < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170587
	if l1 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C < d+c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170588
	Fn1805(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170590
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	r = Fn22921(m, k, l1, d, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r < 1 {
		goto i
	}
	s = r
j:
	e = s + j
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return e
d:
	Fn22930(m)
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
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n <= h {
		e = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170594
	if n < h+c {
		goto k
	}
	i = c
l:
	Fn1608(m, f, h, l1, d, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L + i
	e = i + j
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 170591
	l = Fn22911(m, 82571680)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170592
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn1610(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170593
	Fn22925(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 170583
	if l1 == t {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l2 < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G <= l2 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+12+l2))) = uint8(F)
	e = 1
	goto c
f:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(x)
	if l3 == 1 {
		goto m
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 170581
	if l1 == p {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170582
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l2 < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z <= l2 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+12+l2))) = uint8(y)
	q = 1
	d = l2 + q
	c = l3 + -1
	j = q
	goto g
a:
	return 0
i:
	s = -1
	goto j
k:
	i = n - h
	goto l
}
func Fn21854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, r, b, s, t, c, u, j, v, w, x, y, e, z, d, A int32
	var B, C, f, D, g, E, F, G, H, k, I, J, K, l, L, N int32
	var O, P, Q, n, R, S, h, T, o, U, i, V, W, X, Y, Z int32
	var aa int32
	var p int64
	_, _ = q, G
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = p
	s = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 207166
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	c = Fn22523(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207167
	if c == j {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 10 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 207168
	e = Fn22911(m, 83471432)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207169
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	d = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207170
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207171
	C = *(*int32)(unsafe.Add(a, _consts[307]))
	f = Fn1572(m, d, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207173
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207175
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[308]))
	G = Fn1572(m, g, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn1573(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207177
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1605(m, e, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207178
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = base.I32_div_s(l0-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	if l1 == l {
		i = l1
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = P + Q<<3
	R = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if R&-2 != 8120 {
		i = l1
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 207179
	S = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if S&-2 == 8120 {
		o = l1
		goto e
	}
	h = Fn25607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207180
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	o = h
e:
	U = *(*int32)(unsafe.Add(a, uint32(o)+32))
	i = U
c:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = base.I32_div_s(l0-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return
}
func Fn22024(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, b, z, i, n, A, B, C, o, c, j, p, D, q, E int32
	var F, G, d, H, k, e, r, I, f, J, s, K, L, N, t, O int32
	var u, v, w, P, g, Q, h, l, R, S, T, U, V, W, X int32
	_ = F
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == x {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200628
	n = Fn1902(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200629
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	B = Fn3917(m, i, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto f
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200630
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200631
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	p = Fn1902(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200632
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = Fn1902(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200633
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	F = Fn3462(m, c, p, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200634
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200635
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j < H {
		h = d
		l = j
		goto c
	}
d:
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
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = base.I32_div_s(h-T, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32((h+15)&-4+l<<2))) = l2
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200643
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200644
	if l1 < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Q <= l1 {
		goto d
	}
	h = g
	l = l1
	goto c
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200636
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	r = Fn1902(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200638
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if k == 0 {
		goto b
	}
	f = Fn3383(m, k, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200640
	if f == s {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if uint32(N+-1559) < 2 {
		u = f
		goto g
	}
	t = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	u = t
g:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200641
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if e == w {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 200642
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P <= v {
		goto d
	}
	h = e
	l = v
	goto c
}
func Fn22499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, j, s, t, e, u, d, v, c, w, x, f, y int32
	var z, A, B, g, C, D, E, F, h, G, H, I, J, K, i, L int32
	var k, N, O, P int32
	var l, n, o float32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199273
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	j = *(*int32)(unsafe.Add(a, _consts[309]))
	if j&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[309])) = j | 1
	Fn22516(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199274
	t = *(*int32)(unsafe.Add(a, _consts[310]))
	e = Fn22523(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199276
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	d = Fn21890(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199277
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199278
	c = Fn22911(m, 83493472)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199279
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn22288(m, c, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199280
	f = Fn22911(m, 83490080)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	l = float32(0)
	Fn22236(m, f, 5, float32(-6), l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199282
	Fn22522(m, c, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22522(m, c, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199284
	g = Fn22911(m, 83490080)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199285
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	n = float32(0)
	Fn22236(m, g, 5, float32(-6), n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199286
	Fn22522(m, c, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199287
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22522(m, c, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199288
	h = Fn22911(m, 83490080)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199289
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	o = float32(0)
	Fn22236(m, h, 5, float32(-6), o, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199290
	Fn22522(m, c, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199291
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22522(m, c, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199292
	i = Fn22911(m, 83498336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199293
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	k = 1
	Fn22541(m, i, k, k, c)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 32
		return i
	}
a:
	return 0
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
}
func Fn22512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, i, w, g, x, j, y, z, d, A, k, l, B int32
	var c, C, D, e, E, n, f, F, G, H, I, o, J, K, L, p int32
	var N, h, O, q, P, Q int32
	var r, s int64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 850755711926276
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	i = *(*int32)(unsafe.Add(a, _consts[309]))
	if i&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[309])) = i | 1
	Fn22516(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198083
	g = Fn22911(m, 83499616)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198084
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	j = *(*int32)(unsafe.Add(a, _consts[311]))
	if j&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[311])) = j | 1
	Fn22242(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198085
	z = 0
	d = *(*int32)(unsafe.Add(a, _consts[312]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198086
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A <= 61 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198087
	k = *(*int32)(unsafe.Add(a, uint32((d+15)&-4)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = Fn22523(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	c = Fn22911(m, 83496032)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198089
	D = 0
	e = *(*int32)(unsafe.Add(a, _consts[312]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198090
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E <= 63 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198091
	n = *(*int32)(unsafe.Add(a, uint32((e+15)&-4)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	f = Fn22523(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198092
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198093
	if f != 0 {
		goto f
	}
b:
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
f:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	o = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	s = 4604930618986332160
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198094
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = 1
	Fn22552(m, g, l, c, 5, float32(2.5), p, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198095
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn22911(m, 83498336)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198096
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	q = 3
	Fn22541(m, h, q, q, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return h
c:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22584(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, f, c, g, d, h, a, i int32
	_ = e
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 838819997810688
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[0])) = c
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	d = *(*int32)(unsafe.Add(b, _consts[313]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[313])) = d | 1
	Fn22547(m)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	if l0 == 1643 {
		a = 46
		goto a
	}
	if 9 < uint32(l0+-1632) {
		goto d
	}
	a = l0&47 | 16
a:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, _consts[0])) = i
	m.G0 = c + 16
	return a
c:
	return 0
d:
	if !(9 < uint32(l0+-1776)) {
		a = l0 & 63
		goto a
	}
	if !(9 < uint32(l0+-2406)) {
		a = (l0 + 10) & 63
		goto a
	}
	if !(9 < uint32(l0+-2534)) {
		a = (l0 + 10) & 63
		goto a
	}
	if !(9 < uint32(l0+-2662)) {
		a = (l0 + 10) & 63
		goto a
	}
	if !(9 < uint32(l0+-2790)) {
		a = (l0 + 10) & 63
		goto a
	}
	if !(9 < uint32(l0+-2918)) {
		a = (l0 + 10) & 63
		goto a
	}
	if !(9 < uint32(l0+-3174)) {
		a = (l0 + 10) & 63
		goto a
	}
	if !(9 < uint32(l0+-3430)) {
		a = (l0 + 10) & 63
		goto a
	}
	if !(9 < uint32(l0+-3664)) {
		a = l0&31 | 32
		goto a
	}
	if !(9 < uint32(l0+-3792)) {
		a = l0&31 | 32
		goto a
	}
	if !(9 < uint32(l0+-3872)) {
		a = (l0 + 112) & 159
		goto a
	}
	if !(9 < uint32(l0+-4160)) {
		a = l0&15 | 48
		goto a
	}
	if !(9 < uint32(l0+-6112)) {
		a = l0&47 | 16
		goto a
	}
	if !(9 < uint32(l0+-6160)) {
		a = l0&31 | 32
		goto a
	}
	if !(9 < uint32(l0+-6992)) {
		a = l0&31 | 32
		goto a
	}
	if !(9 < uint32(l0+-7088)) {
		a = l0 & 63
		goto a
	}
	if !(9 < uint32(l0+-7232)) {
		a = l0&15 | 48
		goto a
	}
	if !(9 < uint32(l0+-7248)) {
		a = l0&31 | 32
		goto a
	}
	if !(uint32(l0+-43216) <= 9) {
		a = l0
		goto a
	}
	a = l0&31 | 32
	goto a
}
func Fn23117(m *base.Module) int32 {
	a := m.M
	var r, S, b, e, h, n, s, t, u, v, w, x, i, y, z, T int32
	var U, V, d, W, A, B, o, c, C, D, j, f, p, k, X, g int32
	var Y, E, Z, aa, F, G, ab, H, I, ac, J, ad, K, ae, af, L int32
	var ag, ah, ai, aj, ak, al, am, N, O, an, l, ao, P, ap, aq, Q int32
	var ar, as, at, au, av, aw, q, R, ax, ay int32
	r = 0
	S = m.G0
	b = S - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == r {
		z = r
		goto e
	}
	h = 0
	n = e
f:
	s = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if s < 0 {
		i = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[314])))
	if t == 0 {
		goto g
	}
	u = h
	v = t
h:
	w = u + 1
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if x != 0 {
		u = w
		v = x
		goto h
	}
	i = w
c:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if y != 0 {
		h = i
		n = y
		goto f
	}
	z = i
e:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = Fn25510(m, 82589944)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = Fn22907(m, U, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if e == 0 {
		goto i
	}
	A = (d + 15) & -4
	B = 89310216
	o = e
	c = 0
j:
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if C < 0 {
		q = c
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(C<<3)+uint32(_consts[314])))
	if D == 0 {
		goto k
	}
	j = c
	f = D
	p = A + c<<2
l:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, _consts[315]))
	g = Fn22908(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[315]))
	if E == 0 {
		goto m
	}
	base.MemoryFill(m, g, int32(0), E)
m:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(82589944-aa) >> 3)
	if k == Z {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if F != 0 {
		goto o
	}
	G = B
p:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if H != 0 {
		goto q
	}
	I = B
r:
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if J != 0 {
		goto s
	}
	K = 0
t:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn2152(m, g, ac, ab, K, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
u:
	if j < 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai <= j {
		goto b
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	am = base.I32_div_s(d-al, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(ak+am))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	N = j + 1
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O != 0 {
		j = N
		f = O
		p = p + 4
		goto l
	}
	q = N
d:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R != 0 {
		o = R
		c = q
		goto j
	}
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ax
	m.G0 = b + 32
	return d
g:
	i = h + 1
	goto c
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	an = *(*int32)(unsafe.Add(a, _consts[315]))
	l = Fn22908(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[315]))
	if P == 0 {
		goto v
	}
	base.MemoryFill(m, l, int32(0), P)
v:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(uint32(82589944-aq) >> 3)
	Q = *(*int32)(unsafe.Add(a, _consts[316]))
	Fn2152(m, l, Q, Q, ap, -1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if c < 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as <= c {
		goto b
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = base.I32_div_s(d-av, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(au+aw))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(A+c<<2))) = l
	q = c + 1
	goto d
n:
	L = *(*int32)(unsafe.Add(a, _consts[316]))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn2152(m, g, L, L, 0, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto u
o:
	G = F
	goto p
q:
	I = H
	goto r
s:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ad
	goto t
}
func Fn23800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, p, b, q, f, j, k, r, s, c, t, u, g, v, w, x int32
	var y, z, A, l, d, B, C, D, e, E, F, G, H, I, J, n int32
	var K, h, L, N, O, P int32
	var o, Q, R, S int64
	_, _ = F, I
	i = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37400
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37401
	if l2 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37402
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37403
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	o = Fn23742(m, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37404
	Fn23759(m, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37405
	c = Fn24671(m, o+-719163)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37406
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37407
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= 0 {
		goto c
	}
	g = (c + 19) & -8
	Q = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37408
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= 1 {
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37409
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= 2 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37410
	x = Fn23732(m, f, Q, R, S)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
e:
	Fn22925(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22930(m)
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
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37411
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	l = *(*int32)(unsafe.Add(a, _consts[317]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	d = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37412
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37413
	D = *(*int32)(unsafe.Add(a, _consts[318]))
	e = Fn1572(m, d, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37415
	F = Fn1626(m, e, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37416
	H = *(*int32)(unsafe.Add(a, _consts[319]))
	I = Fn1572(m, e, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn1573(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37418
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	h = Fn24163(m, l, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37420
	if h != 0 {
		goto e
	}
	goto b
a:
	return 0
}
func Fn23806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, p, b, q, f, k, l, r, g, s, c, t, u, h, v, w int32
	var x, y, z, A, n, d, B, C, D, e, E, F, G, H, I, J int32
	var o, K, i, L, N, O, P int32
	var Q, R, S int64
	_, _ = F, I
	j = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37438
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37439
	if l2 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37440
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	l = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37441
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	r = *(*int32)(unsafe.Add(a, _consts[320]))
	g = Fn23743(m, l, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37442
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn23768(m, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37443
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37444
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= 0 {
		goto c
	}
	h = (c + 19) & -8
	Q = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37445
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= 1 {
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37446
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= 2 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37447
	x = Fn23732(m, f, Q, R, S)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	m.G0 = b + 32
	return x
e:
	Fn22925(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22930(m)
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
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37448
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	n = *(*int32)(unsafe.Add(a, _consts[317]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	d = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37449
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37450
	D = *(*int32)(unsafe.Add(a, _consts[321]))
	e = Fn1572(m, d, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37452
	F = Fn1626(m, e, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37453
	H = *(*int32)(unsafe.Add(a, _consts[319]))
	I = Fn1572(m, e, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37454
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn1573(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37455
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	i = Fn24163(m, n, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37457
	if i != 0 {
		goto e
	}
	goto b
a:
	return 0
}
func Fn23924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, y, z, A, B, C, D, E, F, f, G, g, H, c int32
	var n, I, h, o, i, J, K, L, N, O, P, Q, j, R, p, d int32
	var q, r, k, s, t, S, T, u, U, v, V, l, W, X, Y, e int32
	var Z int32
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if l1 == w {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if base.B2i32(uint32(B+-2497) < 2) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 20084
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, uint32(E+C<<3)+16))
	if base.B2i32(uint32(F+-2497) < 2) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20085
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	g = l1
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20086
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20088
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	n = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == n {
		i = n
		goto f
	}
	h = c
i:
	if h != g {
		goto j
	}
	i = 1
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	e = i
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	m.G0 = b + 32
	return e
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20094
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	v = *(*int32)(unsafe.Add(a, _consts[317]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	V = *(*int32)(unsafe.Add(a, _consts[322]))
	l = Fn24163(m, v, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20096
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto a
	}
	Fn22925(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if base.B2i32(uint32(L+-2535) < 2) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 20089
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+N<<3)+16))
	if base.B2i32(uint32(Q+-2535) < 2) == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	p = l1
l:
	d = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20091
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r < 1 {
		e = q
		goto c
	}
	k = (d + 15) & -4
	s = r
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20092
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20093
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	S = Fn23924(m, l0, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto n
	}
	u = s + -1
	if u == 0 {
		e = q
		goto c
	}
	k = k + 4
	s = u
	goto m
g:
	f = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20085
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	g = f
	goto h
b:
	return 0
o:
	i = 0
	goto f
j:
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if o != 0 {
		h = o
		goto i
	}
	goto o
k:
	j = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	p = j
	goto l
n:
	e = 1
	goto c
}
func Fn24205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, i, z, A, B, C, c, D, E, F, G int32
	var j, e, H, f, g, k, l, n, I, o, J, K, L, d, N, O int32
	var P, p, Q, q, r, R, S, T, U, V, W, X, h, Y, Z, aa int32
	var ab, s, ac, ad, ae, t, af, ag, ah, ai, aj, ak int32
	_, _ = u, ag
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 39733
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = int32(*(*uint8)(unsafe.Add(a, _consts[323])))
	if x&1 != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39734
	i = 0
	z = *(*int32)(unsafe.Add(a, _consts[324]))
	Fn24093(m, l2, i, i, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39735
	B = Fn25510(m, 82575928)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn22907(m, B, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[325]))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, _consts[326]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = G - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if j < 1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (c + 15) & -4
	g = H
	k = j
e:
	l = 4
	n = g + l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	o = k + -1
	if o != 0 {
		f = f + l
		g = n
		k = o
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	J = *(*int32)(unsafe.Add(a, _consts[324]))
	Fn23995(m, l3, J, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 39737
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L <= 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39740
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if d == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if 4294967293 < uint32(P+-2533) {
		q = d
		goto g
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
g:
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39741
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39742
	R = *(*int32)(unsafe.Add(a, _consts[325]))
	S = Fn3917(m, l3, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39744
	U = *(*int32)(unsafe.Add(a, _consts[325]))
	V = Fn4067(m, l3, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39745
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	Y = *(*int32)(unsafe.Add(a, _consts[326]))
	Z = Fn3917(m, l3, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39747
	ab = *(*int32)(unsafe.Add(a, _consts[326]))
	s = Fn4067(m, l3, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 39748
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	ad = Fn24206(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		t = 1
		goto k
	}
j:
	t = 0
k:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 39749
	Fn24200(m, r, l1, h, t)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, _consts[0])) = ah
		ai = *(*int32)(unsafe.Add(a, _consts[327]))
		m.G0 = b + 48
		return ai
	}
a:
	return 0
f:
	Fn22930(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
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
h:
	X = *(*int32)(unsafe.Add(a, _consts[327]))
	h = X
	goto i
}
func Fn24293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, i, u, v, g, w, c, d, x, y, z int32
	var A, f, e, B, C, D, E, F, h, G, H, I, J, j, k, K int32
	var L, N, O, P, l, Q, R, S, T, U, n, V, W, X, Y, Z int32
	var aa int32
	var o int64
	_, _, _, _ = p, L, O, R
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 168736380157956
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = int32(*(*uint8)(unsafe.Add(a, _consts[323])))
	if s&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39288
	i = 0
	u = *(*int32)(unsafe.Add(a, _consts[328]))
	Fn24093(m, l2, i, i, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39289
	g = Fn24092(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39290
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39291
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39292
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39293
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39294
	z = Fn1709(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 1 {
		goto e
	}
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39295
	e = Fn24221(m, c, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39296
	C = Fn1928(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39297
	E = Fn1927(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39298
	h = Fn24294(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39299
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	H = int32(*(*uint8)(unsafe.Add(a, _consts[329])))
	if H&1 != 0 {
		goto i
	}
	Fn4157(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39301
	J = 0
	j = *(*int32)(unsafe.Add(a, _consts[330]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if h == J {
		goto b
	}
	k = Fn2188(m, h, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39302
	L = Fn1723(m, d, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39306
	T = Fn24222(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39294
	n = T + f
	V = Fn1709(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if n < V {
		f = n
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39307
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	X = Fn1573(m, d)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = Z
		m.G0 = b + 32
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39304
	l = Fn24105(m, c, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39305
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	R = Fn1723(m, d, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39303
	O = Fn24295(m, d, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, j, u, v, w, x, y, z, A, B, C, D, E int32
	var c, k, F, e, q, f, G, g, l, H, I, J, K, L, N, O int32
	var n, d, h, o, P, Q, R, S, T, U, V, p, i, W, X, Y int32
	var Z int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40137
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[323])))
	if w&1 != 0 {
		goto h
	}
	Fn24110(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40138
	Fn24093(m, l2, 0, 1, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40139
	if l2 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z < 2 {
		c = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40140
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)+4))
	C = *(*int32)(unsafe.Add(a, _consts[327]))
	if B == C {
		c = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40141
	D = Fn24094(m, l2, 1, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40142
	k = Fn24092(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40143
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40144
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40145
	q = 0
	f = Fn1709(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v&255 == 0 {
		d = q
		goto b
	}
	if f < 1 {
		d = q
		goto b
	}
	g = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40146
	l = Fn24221(m, e, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40147
	I = Fn24095(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto g
	}
	d = g
b:
	if u&255 == 0 {
		i = f
		goto c
	}
	if f <= d {
		i = f
		goto c
	}
	h = f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40150
	o = Fn24315(m, e, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40151
	Q = Fn24095(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto e
	}
	i = h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40154
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = Fn1706(m, e, d, i)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = Y
		m.G0 = b + 32
		return W
	}
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = n
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40149
	N = Fn24222(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = N + g
	if n < f {
		g = n
		goto i
	}
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40148
	K = Fn24314(m, c, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		d = g
		goto b
	}
	goto g
n:
	i = p
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40153
	U = Fn24222(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = h - U
	if d < p {
		h = p
		goto k
	}
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40152
	S = Fn24314(m, c, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		i = h
		goto c
	}
	goto e
	goto e
}
func Fn24655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, c, Q, R, S, d, T, e, U, g, V, W, X, h, Y, f int32
	var Z, aa, ab, ac int32
	_ = W
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 27134
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l0 == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27135
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[331]))
	n = Fn1952(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27136
	p = *(*int32)(unsafe.Add(a, _consts[331]))
	q = Fn2169(m, l0, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27137
	s = Fn1709(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 5 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27138
	u = *(*int32)(unsafe.Add(a, _consts[332]))
	v = Fn1714(m, l0, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27139
	x = *(*int32)(unsafe.Add(a, _consts[333]))
	y = Fn1714(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27140
	A = *(*int32)(unsafe.Add(a, _consts[334]))
	B = Fn1714(m, l0, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27141
	D = *(*int32)(unsafe.Add(a, _consts[335]))
	E = Fn1714(m, l0, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27142
	G = *(*int32)(unsafe.Add(a, _consts[336]))
	H = Fn1714(m, l0, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27143
	J = *(*int32)(unsafe.Add(a, _consts[337]))
	K = Fn1714(m, l0, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27144
	N = *(*int32)(unsafe.Add(a, _consts[338]))
	O = Fn1714(m, l0, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27145
	c = Fn22911(m, 82569200)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27146
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27147
	S = *(*int32)(unsafe.Add(a, _consts[339]))
	d = Fn1572(m, c, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	e = Fn1572(m, d, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27151
	if e == g {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[340]))
	W = Fn1572(m, e, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 27152
	h = Fn1573(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27153
	f = Fn24637(m, h, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 27155
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	Fn22925(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return
a:
	return
}
func Fn25132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, h, D, i, j, k, l, E, n, o, p, q, r, F, s int32
	var t, G, u, H, v, w, x, I, y, J, d, z, K, g int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, A int64
	var b, B, ab, ac, e, f, ad, ae, af, ag int64
	var ah float64
	C = m.G0
	c = C - 16
	m.G0 = c
	switch l1 + -9 {
	case 0:
		h = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = h + 4
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
	case 1:
		i = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = i + 4
		L = int64(*(*int32)(unsafe.Add(a, uint32(i))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
	case 2:
		j = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = j + 4
		N = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = N
	case 3:
		E = *(*int32)(unsafe.Add(a, uint32(l2)))
		n = (E + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = n + 8
		Q = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	case 4:
		k = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = k + 4
		O = int64(*(*int32)(unsafe.Add(a, uint32(k))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = O
	case 5:
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
		P = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = P
	case 6:
		o = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
		R = int64(*(*int16)(unsafe.Add(a, uint32(o))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
	case 7:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		S = int64(*(*uint16)(unsafe.Add(a, uint32(p))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
	case 8:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		T = int64(*(*int8)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
	case 9:
		r = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 4
		U = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 10:
		F = *(*int32)(unsafe.Add(a, uint32(l2)))
		s = (F + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 8
		V = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 11:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		W = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 12:
		G = *(*int32)(unsafe.Add(a, uint32(l2)))
		u = (G + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 8
		X = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 13:
		H = *(*int32)(unsafe.Add(a, uint32(l2)))
		v = (H + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 8
		Y = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 14:
		w = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 4
		Z = int64(*(*int32)(unsafe.Add(a, uint32(w))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 15:
		x = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 4
		aa = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 16:
		I = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = (I + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 8
		ah = *(*float64)(unsafe.Add(a, uint32(y)))
		J = m.G0
		d = J - 16
		m.G0 = d
		A = base.I64_reinterpret_f64(ah)
		b = A & 9223372036854775807
		if 9214364837600034815 < uint64(b+-4503599627370496) {
			if uint64(b) < 9218868437227405312 {
				if base.B2i32(b == 0) == 0 {
					z = base.I32_wrap_i64(base.I64_clz(b))
					Fn25681(m, d, b, 0, z+49)
					a = m.M
					ab = *(*int64)(unsafe.Add(a, uint32(d)+8))
					ac = *(*int64)(unsafe.Add(a, uint32(d)))
					e = base.I64_extend_i32_u(15361-(z+117)&127)<<48 | (ab ^ 281474976710656)
					f = ac
				} else {
					B = 0
					e = B
					f = B
				}
			} else {
				e = int64(uint64(b)>>4) | 9223090561878065152
				f = b << 60
			}
		} else {
			e = int64(uint64(b)>>4) + 4323455642275676160
			f = b << 60
		}
		*(*int64)(unsafe.Add(a, uint32(c))) = f
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = e | A&int64(-9223372036854775807-1)
		m.G0 = d + 16
		ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	case 17:
		K = *(*int32)(unsafe.Add(a, uint32(l2)))
		g = (K + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = g + 16
		af = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = af
		ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	default:
	}
	m.G0 = c + 16
	return
}
func Fn25203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, Q, q, r, s, t, R, u, v, S, T, w, x, U, y int32
	var z, A, B, V, C, D, W, j, k, E, F, G, X, d, l, H int32
	var n, I, J, Y, e, f, Z, aa, ab, K, L, ac, c, g, ad, N int32
	var ae, af, O, ag, ah, ai, aj, b, o, p, P int32
	h = 1
	i = h << (uint(l1) % 32)
	switch l3 {
	case 0:
		Q = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
		*(*int32)(unsafe.Add(a, uint32(l0))) = Q << 16
		b = h
	case 1:
		q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
		r = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
		if uint32(q) <= uint32(r) {
			u = 16
			v = 1
			*(*int32)(unsafe.Add(a, uint32(l0))) = q<<(uint(u)%32) | v
			S = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S<<(uint(u)%32) | v
			b = 2
		} else {
			s = 16
			t = 1
			*(*int32)(unsafe.Add(a, uint32(l0))) = r<<(uint(s)%32) | t
			R = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R<<(uint(s)%32) | t
			b = 2
		}
	case 2:
		T = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
		w = 16
		x = 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = T<<(uint(w)%32) | x
		U = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U<<(uint(w)%32) | x
		y = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
		if uint32(y) <= uint32(z) {
			C = 16
			D = 2
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y<<(uint(C)%32) | D
			W = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W<<(uint(C)%32) | D
			b = 4
		} else {
			A = 16
			B = 2
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z<<(uint(A)%32) | B
			V = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V<<(uint(A)%32) | B
			b = 4
		}
	case 3:
		j = 0
		k = 2
		for {
			E = 1
			F = j + E
			G = l2 + j<<(uint(E)%32)
			X = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
			d = X
			l = k
			for {
				H = l2 + l
				n = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
				if uint32(d&65535) <= uint32(n) {
					I = d
				} else {
					*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(d)
					*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(n)
					I = n
				}
				J = l + 2
				if J != 8 {
					d = I
					l = J
					continue
				}
				break
				break
			}
			if F != 3 {
				j = F
				k = k + 2
				continue
			}
			break
			break
		}
		Y = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
		e = 16
		f = 2
		*(*int32)(unsafe.Add(a, uint32(l0))) = Y<<(uint(e)%32) | f
		Z = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z<<(uint(e)%32) | f
		aa = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa<<(uint(e)%32) | f
		ab = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab<<(uint(e)%32) | f
		b = 4
	case 4:
		K = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
		L = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
		if uint32(L) <= uint32(K) {
		} else {
			*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(K)
			*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(L)
		}
		ac = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
		c = 16
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = ac<<(uint(c)%32) | g
		ad = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
		N = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad<<(uint(c)%32) | N
		ae = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae<<(uint(c)%32) | g
		af = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
		O = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af<<(uint(c)%32) | O
		ag = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag<<(uint(c)%32) | g
		ah = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah<<(uint(c)%32) | N
		ai = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai<<(uint(c)%32) | g
		aj = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aj<<(uint(c)%32) | O
		b = 8
	default:
		b = h
	}
	if b == i {
	} else {
		o = b
		for {
			p = o << 2
			if p == 0 {
			} else {
				base.MemoryCopy(m, l0+p, l0, p)
			}
			P = o << 1
			if P != i {
				o = P
				continue
			}
			break
			break
		}
	}
	return i
}
func Fn25453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aJ, d, aK, aL, W, aM, X, aN, aO, aP, Y, aQ, aR, Z, aS, aT int32
	var aa, aU, ab, ac, aV, aW, ad, aX, aY, f, g, h, aZ, j, C, a0 int32
	var D, E, a1, F, ae, a2, i, a3, a4, a5, b, a6, a7, a8, af, ag int32
	var a9, k, l, c, ba, t, u, G, H, ah, I, J, n, K, ai, L int32
	var aj, bb, ak, o, v, al, am, N, an, bc, ao, r, w, ap, bd, aq int32
	var be, ar, bf, as, at, bg, bh, O, au, x, y, P, Q, av, R, S int32
	var p, T, aw, U, ax, bi, ay, q, z, az, aA, V, aB, bj, aC, s int32
	var A, aD, bk, aE, bl, aF, bm, aG, aH, bn, bo, B, e int32
	var bp, bq, aI int64
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = bp
	aK = Fn25430(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	W = Fn25430(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aK != 80 {
		goto k
	}
	if 253 < uint32((W+-55)&255) {
		goto l
	}
k:
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = bq
f:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab
	e = ab
b:
	m.G0 = d + 16
	return e
a:
	return 0
m:
	if 255 < aa {
		goto n
	}
	ac = 8
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ac
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aV) < 16777217 {
		goto p
	}
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[341])) = 68805480
	e = aW
	goto b
l:
	if W == 54 {
		goto q
	}
	X = 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	aN = Fn25430(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aN)
	Fn25480(m, l0, d+15)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = Fn25481(m, l0, d+15)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	if Y != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[341])) = 68775615
	goto f
q:
	X = 3
	goto r
s:
	Fn25480(m, l0, d+15)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Z = Fn25481(m, l0, d+15)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	if Z == 0 {
		*(*int32)(unsafe.Add(a, _consts[341])) = 68775615
		goto f
	}
	Fn25480(m, l0, d+15)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aa = Fn25481(m, l0, d+15)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aa < 65536 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[341])) = 68806200
	goto f
n:
	ac = 16
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(uint32(ad) < 16777217) {
		aX = 0
		*(*int32)(unsafe.Add(a, _consts[341])) = 68805480
		e = aX
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = base.I32_div_s(aZ, int32(8))
	C = 0
	if g|f < C {
		i = C
		goto c
	}
	if g == 0 {
		goto t
	}
	a0 = base.I32_div_u_s(int32(2147483647), g)
	if a0 < f {
		i = C
		goto c
	}
t:
	D = 0
	E = g * f
	if h|E < D {
		i = D
		goto c
	}
	if h == 0 {
		goto u
	}
	a1 = base.I32_div_u_s(int32(2147483647), h)
	if a1 < E {
		i = D
		goto c
	}
u:
	F = 0
	ae = E * h
	if j|ae < F {
		i = F
		goto c
	}
	if j == 0 {
		goto v
	}
	a2 = base.I32_div_u_s(int32(2147483647), j)
	if a2 < ae {
		i = F
		goto c
	}
v:
	i = 1
c:
	if i == 0 {
		a3 = 0
		*(*int32)(unsafe.Add(a, _consts[341])) = 68805480
		e = a3
		goto b
	}
	a4 = Fn25482(m, f, g, h, j)
	a = m.M
	if a4 != 0 {
		goto w
	}
	b = 0
x:
	if b == 0 {
		a6 = 0
		*(*int32)(unsafe.Add(a, _consts[341])) = 68771575
		e = a6
		goto b
	}
	a7 = Fn25440(m, l0, b, g*f*h*j)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto y
	}
	if b == 0 {
		goto z
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	af = base.I32_wrap_i64(aI)
	ag = int32(1) << (uint(af) % 32)
	Fn86(m, b-ag, int32(int64(ag)+int64(base.I32_wrap_i64(int64(uint64(aI)>>5)))), af)
	a = m.M
z:
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[341])) = 68806040
	e = a9
	goto b
w:
	a5 = Fn83(m, g*f*h*j)
	a = m.M
	b = a5
	goto x
y:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 4 {
		e = b
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ba != 16 {
		goto A
	}
	t = Fn83(m, c*l<<3)
	a = m.M
	if t == 0 {
		goto B
	}
	if l < 1 {
		goto C
	}
	u = k<<3 | 4
	if 28 < uint32(u) {
		goto h
	}
	if int32(1)<<(uint(u)%32)&269488128 == 0 {
		goto h
	}
	G = c + -1
	H = 0
D:
	ah = H * c
	I = t + ah<<3
	J = b + ah*k<<1
	if u == 20 {
		goto E
	}
	if u == 28 {
		goto F
	}
	if G < 0 {
		goto e
	}
	n = I
	K = J
	ai = c
G:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(n+4))) = uint16(L)
	aj = 2
	*(*uint16)(unsafe.Add(a, uint32(n+aj))) = uint16(L)
	bb = 65535
	*(*uint16)(unsafe.Add(a, uint32(n+6))) = uint16(bb)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(L)
	ak = ai + -1
	if ak != 0 {
		n = n + 8
		K = K + aj
		ai = ak
		goto G
	}
e:
	at = H + 1
	if at != l {
		H = at
		goto D
	}
C:
	Fn88(m, b)
	a = m.M
	O = t
i:
	e = O
	goto b
A:
	if k != 4 {
		goto H
	}
	B = b
g:
	e = B
	goto b
h:
	Fn88(m, b)
	a = m.M
	Fn88(m, t)
	a = m.M
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[341])) = 68805656
	O = bh
	goto i
B:
	Fn88(m, b)
	a = m.M
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[341])) = 68771575
	O = bg
	goto i
F:
	if G < 0 {
		goto e
	}
	r = I
	w = J
	ap = c
I:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bd)
	aq = 6
	be = 65535
	*(*uint16)(unsafe.Add(a, uint32(r+aq))) = uint16(be)
	ar = 2
	bf = *(*int32)(unsafe.Add(a, uint32(w+ar)))
	*(*int32)(unsafe.Add(a, uint32(r+ar))) = bf
	as = ap + -1
	if as != 0 {
		r = r + 8
		w = w + aq
		ap = as
		goto I
	}
	goto e
E:
	if G < 0 {
		goto e
	}
	o = I
	v = J
	al = c
J:
	am = 4
	N = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	*(*uint16)(unsafe.Add(a, uint32(o+am))) = uint16(N)
	an = 2
	*(*uint16)(unsafe.Add(a, uint32(o+an))) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(N)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(v+an))))
	*(*uint16)(unsafe.Add(a, uint32(o+6))) = uint16(bc)
	ao = al + -1
	if ao != 0 {
		o = o + 8
		v = v + am
		al = ao
		goto J
	}
	goto e
H:
	au = 0
	x = Fn25436(m, 4, c, l, au)
	a = m.M
	if x == au {
		goto K
	}
	if l < 1 {
		goto L
	}
	y = k<<3 | 4
	if 28 < uint32(y) {
		goto j
	}
	if int32(1)<<(uint(y)%32)&269488128 == 0 {
		goto j
	}
	P = c + -1
	Q = 0
M:
	av = Q * c
	R = x + av<<2
	S = b + av*k
	if y == 20 {
		goto N
	}
	if y == 28 {
		goto O
	}
	if P < 0 {
		goto d
	}
	p = R
	T = S
	aw = c
P:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(p+2))) = uint8(U)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(p+ax))) = uint8(U)
	bi = 255
	*(*uint8)(unsafe.Add(a, uint32(p+3))) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(U)
	ay = aw + -1
	if ay != 0 {
		p = p + 4
		T = T + ax
		aw = ay
		goto P
	}
d:
	aH = Q + 1
	if aH != l {
		Q = aH
		goto M
	}
L:
	Fn88(m, b)
	a = m.M
	B = x
	goto g
j:
	Fn88(m, b)
	a = m.M
	Fn88(m, x)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[341])) = 68805656
	B = bo
	goto g
K:
	Fn88(m, b)
	a = m.M
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[341])) = 68771575
	B = bn
	goto g
O:
	if P < 0 {
		goto d
	}
	s = R
	A = S
	aD = c
Q:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bk)
	aE = 3
	bl = 255
	*(*uint8)(unsafe.Add(a, uint32(s+aE))) = uint8(bl)
	aF = 1
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(A+aF))))
	*(*uint16)(unsafe.Add(a, uint32(s+aF))) = uint16(bm)
	aG = aD + -1
	if aG != 0 {
		s = s + 4
		A = A + aE
		aD = aG
		goto Q
	}
	goto d
N:
	if P < 0 {
		goto d
	}
	q = R
	z = S
	az = c
R:
	aA = 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(q+aA))) = uint8(V)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(q+aB))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(V)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(z+aB))))
	*(*uint8)(unsafe.Add(a, uint32(q+3))) = uint8(bj)
	aC = az + -1
	if aC != 0 {
		q = q + 4
		z = z + aA
		az = aC
		goto R
	}
	goto d
	goto d
}
func Fn25655(m *base.Module, l0 float64) float64 {
	h := m.M
	var b, n, i, j int64
	var o, a, p, d, q, r, s, e, f, k, x, t, u, y, z, A float64
	var c, v, l float64
	var g, w int32
	b = base.I64_reinterpret_f64(l0)
	if 854320534781951 < uint64(b+-4606619468846596096) {
		goto c
	}
	if b != 4607182418800017408 {
		goto d
	}
	return float64(0)
b:
	j = i + -4604367669032910848
	g = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	x = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[342])))
	w = 20
	t = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(j)>>52)) << (uint(w) % 32) >> (uint(w) % 32))
	u = base.F64_add(x, base.F64_mul(t, float64(0.6931471805598903)))
	y = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[343])))
	z = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[344])))
	A = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[345])))
	c = base.F64_mul(y, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), z), A))
	v = base.F64_add(u, c)
	l = base.F64_mul(c, c)
	return base.F64_add(v, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(t, float64(5.497923018708371e-14)), base.F64_add(c, base.F64_sub(u, v))), base.F64_mul(l, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(c, l), base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(l, base.F64_add(base.F64_mul(c, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
a:
	return k
d:
	a = base.F64_add(l0, float64(-1))
	p = base.F64_mul(a, float64(1.34217728e+08))
	d = base.F64_sub(base.F64_add(a, p), p)
	q = float64(-0.5)
	r = base.F64_mul(base.F64_mul(d, d), q)
	s = base.F64_add(a, r)
	e = base.F64_mul(a, a)
	f = base.F64_mul(a, e)
	k = base.F64_add(s, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(e, float64(0.19999999999320328))), base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(e, float64(-0.12499997863982555))), base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(e, float64(0.09181994006195467))), base.F64_mul(f, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(r, base.F64_sub(a, s)), base.F64_mul(base.F64_add(a, d), base.F64_mul(base.F64_sub(a, d), q)))))
	goto a
c:
	if 9232379236109516800 <= uint64(b+-9218868437227405312) {
		i = b
		goto b
	}
	if base.F64_ne(l0, float64(0)) == 0 {
		return math.Float64frombits(uint64(0xfff0000000000000))
	}
	if b == 9218868437227405312 {
		return l0
	}
	o = math.Float64frombits(uint64(0x7ff8000000000000))
	if b < 0 {
		k = o
		goto a
	}
	n = 9218868437227405312
	if b&n == n {
		k = o
		goto a
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto b
}
