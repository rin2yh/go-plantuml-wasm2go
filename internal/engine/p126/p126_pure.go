package p126

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p125"
	"math"
	"unsafe"
)

func Fn78(m *base.Module, l0 float64) float64 {
	j := m.M
	var s, g, c, e, k int32
	var h int64
	var l, n, d, a, i, b, o, p, t, u, q, r, f float64
	s = m.G0
	g = s - 16
	m.G0 = g
	h = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if uint32(c) < 1141899264 {
		goto c
	}
	if -1 < h {
		goto d
	}
	l = float64(-1.5707963267948966)
e:
	if base.F64_ne(l0, l0) != 0 {
		goto f
	}
	n = l
g:
	f = n
a:
	m.G0 = g + 16
	return f
c:
	if 1071382527 < uint32(c) {
		goto h
	}
	if uint32(c) < 1044381696 {
		goto i
	}
	a = l0
	e = 0
b:
	i = base.F64_mul(a, a)
	b = base.F64_mul(i, i)
	o = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	p = base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(c) <= 1071382527 {
		goto j
	}
	k = e << 3
	t = *(*float64)(unsafe.Add(j, uint32(k)+uint32(_consts[0])))
	u = *(*float64)(unsafe.Add(j, uint32(k)+uint32(_consts[1])))
	q = base.F64_sub(t, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(o, p)), u), a))
	if -1 < h {
		goto k
	}
	r = base.F64_neg(q)
l:
	f = r
	goto a
d:
	l = float64(1.5707963267948966)
	goto e
f:
	n = l0
	goto g
h:
	d = base.F64_abs(l0)
	if uint32(c) < 1072889856 {
		goto m
	}
	if 1073971200 <= uint32(c) {
		goto n
	}
	a = base.F64_div(base.F64_add(d, float64(-1.5)), base.F64_add(base.F64_mul(d, float64(1.5)), float64(1)))
	e = 2
	goto b
i:
	if 1048575 < uint32(c) {
		f = l0
		goto a
	}
	*(*float32)(unsafe.Add(j, uint32(g)+12)) = base.F32_demote_f64(l0)
	f = l0
	goto a
o:
	a = base.F64_div(base.F64_add(base.F64_add(d, d), float64(-1)), base.F64_add(d, float64(2)))
	e = 0
	goto b
n:
	a = base.F64_div(float64(-1), d)
	e = 3
	goto b
m:
	if uint32(c) < 1072037888 {
		goto o
	}
	a = base.F64_div(base.F64_add(d, float64(-1)), base.F64_add(d, float64(1)))
	e = 1
	goto b
j:
	f = base.F64_sub(a, base.F64_mul(a, base.F64_add(o, p)))
	goto a
k:
	r = q
	goto l
}
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, c, f, r, s, t, u, v, w, d, x, y int32
	var z, A, B, g, C, e, D, E, F, G, H, h, I, j, i, J int32
	var K, L, N, O, P, Q, R, S, T, U, V int32
	var k, l int64
	_, _ = u, N
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 518454092234756
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l2 == n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120713
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q <= 0 {
		goto b
	}
	c = (l2 + 15) & -4
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120714
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 5422 {
		goto c
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120715
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w <= 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120716
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto h
	}
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120717
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C <= 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120718
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto i
	}
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120719
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I <= 3 {
		goto b
	}
	j = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120721
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if L&-2 == 5370 {
		goto f
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	P = Fn560(m, b, g, h, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120722
	R = Fn2054(m, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = T
	m.G0 = b + 32
	return R
b:
	Fn22930(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
h:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-5335) < 2 {
		g = d
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto d
i:
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-5335) < 2 {
		h = e
		goto e
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto e
}
func Fn572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, c, f, r, s, t, u, v, w, d, x, y int32
	var z, A, B, g, C, e, D, E, F, G, H, h, I, j, i, J int32
	var K, L, N, O, P, Q, R, S, T, U, V int32
	var k, l int64
	_, _ = u, N
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 518514221776900
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l2 == n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120727
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q <= 0 {
		goto b
	}
	c = (l2 + 15) & -4
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120728
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 5422 {
		goto c
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120729
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w <= 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120730
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto h
	}
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120731
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C <= 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120732
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto i
	}
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120733
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I <= 3 {
		goto b
	}
	j = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120735
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if L&-2 == 5370 {
		goto f
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	P = Fn561(m, b, g, h, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120736
	R = Fn2054(m, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = T
	m.G0 = b + 32
	return R
b:
	Fn22930(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
h:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-5335) < 2 {
		g = d
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto d
i:
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-5335) < 2 {
		h = e
		goto e
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto e
}
func Fn589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, c, f, r, s, t, u, v, w, d, x, y int32
	var z, A, B, g, C, e, D, E, F, G, H, h, I, j, i, J int32
	var K, L, N, O, P, Q, R, S, T, U, V int32
	var k, l int64
	_, _ = u, N
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 511333036457988
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l2 == n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119055
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q <= 0 {
		goto b
	}
	c = (l2 + 15) & -4
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119056
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 5422 {
		goto c
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119057
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w <= 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119058
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto h
	}
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119059
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C <= 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119060
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto i
	}
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119061
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I <= 3 {
		goto b
	}
	j = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119063
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if L&-2 == 5370 {
		goto f
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	P = Fn585(m, b, g, h, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 119064
	R = Fn2054(m, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = T
	m.G0 = b + 32
	return R
b:
	Fn22930(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
h:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-5331) < 2 {
		g = d
		goto d
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto d
i:
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-5331) < 2 {
		h = e
		goto e
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto e
}
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, s, c, f, t, u, v, w, x, y, d, z, A int32
	var j, B, C, g, D, e, E, F, k, G, H, h, I, l, i, J int32
	var K, L, N, O, P, Q, R, S, T, U, V int32
	var n, o int64
	_, _ = w, N
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 518239343869956
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l2 == p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120663
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s <= 0 {
		goto b
	}
	c = (l2 + 15) & -4
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120664
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 5422 {
		goto c
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120665
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y <= 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto h
	}
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120667
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D <= 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120668
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto i
	}
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120669
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I <= 3 {
		goto b
	}
	l = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120671
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if L&-2 == 5370 {
		goto f
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	P = Fn630(m, b, g, h, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120672
	R = Fn2054(m, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = T
	m.G0 = b + 32
	return R
b:
	Fn22930(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
h:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if base.B2i32(uint32(j+-5119) < 378)&base.B2i32(uint32(j+-5327) < 4294967220) != 0 {
		g = d
		goto d
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
	goto d
i:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if base.B2i32(uint32(k+-5119) < 378)&base.B2i32(uint32(k+-5327) < 4294967220) != 0 {
		h = e
		goto e
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto e
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, s, c, f, t, u, v, w, x, y, d, z, A int32
	var j, B, C, g, D, e, E, F, k, G, H, h, I, l, i, J int32
	var K, L, N, O, P, Q, R, S, T, U, V int32
	var n, o int64
	_, _ = w, N
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 518299473412100
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l2 == p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120677
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s <= 0 {
		goto b
	}
	c = (l2 + 15) & -4
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120678
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 5422 {
		goto c
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120679
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y <= 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120680
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto h
	}
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120681
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D <= 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120682
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto i
	}
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120683
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I <= 3 {
		goto b
	}
	l = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120685
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if L&-2 == 5370 {
		goto f
	}
	N = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	P = Fn631(m, b, g, h, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120686
	R = Fn2054(m, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = T
	m.G0 = b + 32
	return R
b:
	Fn22930(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
h:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if base.B2i32(uint32(j+-5119) < 378)&base.B2i32(uint32(j+-5327) < 4294967220) != 0 {
		g = d
		goto d
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
	goto d
i:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if base.B2i32(uint32(k+-5119) < 378)&base.B2i32(uint32(k+-5327) < 4294967220) != 0 {
		h = e
		goto e
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto e
}
func Fn787(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, j, r, s, e, t, u, v, w, x, y, z int32
	var A, B, C, h, D, f, E, F, G, H, k, I, c, J, i, K int32
	var d, L, N, O, P, Q, R, S, g, l, T, U, V, W int32
	_, _, _, _ = n, v, y, B
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128813
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = 12
	*(*int32)(unsafe.Add(a, _consts[2])) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	r = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if r&j != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128814
	e = Fn786(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128815
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = Fn24794(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128816
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = Fn24794(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128817
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = Fn24794(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128818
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128818
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128820
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	f = Fn24721(m, h, D+-1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128822
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if H&-2 == 5414 {
		c = f
		goto g
	}
	k = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	c = k
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if J != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128824
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	d = Fn24721(m, i, K+-1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128825
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128827
	goto b
c:
	T = Fn1247(m, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = V
	m.G0 = b + 32
	return T
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128827
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	l = g
	goto c
h:
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = S
	goto d
i:
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if base.B2i32(P&-2 == 5360) != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128827
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		l = d
		goto c
	}
	Q = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
	goto d
}
func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, b, t, j, u, c, v, d, w, e, x, f, y, z, A int32
	var g, k, B, C int32
	var l int64
	var D, n, E, o, F, G, H, I, h, i, p, q float64
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 497206889021444
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if j&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = j | 1
	Fn820(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 115766
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 115767
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	c = Fn1247(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 115768
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 115769
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = Fn1247(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 115770
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 115771
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	e = Fn1247(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 115772
	if l3 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 115773
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	f = Fn1247(m, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 115774
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	z = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if z&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 115775
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 115776
	if e == 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 115777
	n = *(*float64)(unsafe.Add(a, uint32(e)+16))
	E = *(*float64)(unsafe.Add(a, uint32(f)+16))
	o = *(*float64)(unsafe.Add(a, uint32(e)+24))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if c == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 115778
	F = *(*float64)(unsafe.Add(a, uint32(c)+16))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if d == k {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)+24))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = B
	H = *(*float64)(unsafe.Add(a, uint32(d)+16))
	I = *(*float64)(unsafe.Add(a, uint32(d)+24))
	m.G0 = b + 32
	h = base.F64_sub(E, n)
	i = base.F64_sub(D, o)
	p = base.F64_sub(base.F64_mul(o, h), base.F64_mul(i, n))
	q = float64(0)
	return base.F64_ge(base.F64_sub(base.F64_sub(base.F64_mul(I, h), base.F64_mul(H, i)), p), q) ^ base.F64_ge(base.F64_sub(base.F64_sub(base.F64_mul(h, G), base.F64_mul(i, F)), p), q) ^ 1
b:
	return 0
a:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, v, w, k, x, c, y, l, z, d, n, A, e int32
	var g, B, C, D, E, o, F, h, G, i, f, H, I, J, K, L int32
	var N, j, p, O, q, P, Q, R, S int32
	var r int64
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 623882654449668
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if v&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145260
	k = Fn626(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	c = k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145261
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn24881(m, c, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145262
	l = Fn526(m, l0, l1, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	d = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145263
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	n = Fn24961(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	e = n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145264
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = Fn537(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145265
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	C = Fn24908(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145266
	Fn24881(m, g, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145267
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn537(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145268
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	h = Fn24916(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145269
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145271
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto c
	}
	f = Fn24729(m, i, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-5335) < 2 {
		j = f
		goto j
	}
	L = Fn25607(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = L
j:
	if j != 0 {
		e = j
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145273
	p = Fn528(m, l0, l1, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145274
	q = Fn627(m, l0, l1, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 145275
	Fn955(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[2])) = R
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
func Fn970(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, b, p, q, r, s, t, f, u, v, w, c, x, y, i int32
	var z, A, B, C, D, g, E, F, G, d, H, I, J, j, K, h int32
	var L, N, O, P, k, Q, e, R, l, S, T, U int32
	_, _ = n, C
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 119147
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if q&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119148
	s = Fn543(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l1 == s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119149
	f = Fn22911(m, 83713752)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119150
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn24747(m, f, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119151
	c = Fn22911(m, 83717064)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119152
	y = 0
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 119153
	C = Fn547(m, l0, l1, f, c, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	if l1 != l2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119154
	g = Fn543(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119155
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	F = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if F&1 != 0 {
		goto f
	}
	Fn25009(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119156
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119158
	d = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-5347) < 2 {
		h = d
		goto g
	}
	j = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	h = j
g:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = *(*int32)(unsafe.Add(a, _consts[12]))
	P = base.I32_div_s(h-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = l2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119159
	k = Fn673(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if k == 0 {
		goto h
	}
	e = k
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119160
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn970(m, l0, e, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119161
	l = Fn674(m, l0, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto i
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = T
	m.G0 = b + 32
	return
a:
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
}
func Fn1070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, s, n, t, u, c, v, d, e, w, f, x, g int32
	var y, z, h, A, i, j, B, k, C, l, D, E, o, F, G int32
	var H, I, J, K, L, N float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 118836
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = 12
	*(*int32)(unsafe.Add(a, _consts[2])) = b + s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	t = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if t&n != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118837
	c = Fn24819(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118838
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118839
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 118840
	e = Fn24882(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118841
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 118842
	f = Fn24819(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118843
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118844
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 118845
	y = Fn24975(m, H, I, J)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118846
	h = Fn24819(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118848
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 118849
	K = *(*float64)(unsafe.Add(a, uint32(i)+24))
	j = Fn24882(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118850
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 118851
	L = *(*float64)(unsafe.Add(a, uint32(j)+24))
	k = Fn24819(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118852
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 118853
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 118854
	N = *(*float64)(unsafe.Add(a, uint32(l)+24))
	D = Fn24975(m, K, L, N)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		o = 1
		goto e
	}
d:
	o = 0
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = F
	m.G0 = b + 32
	return o
a:
	return 0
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
}
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, w, b, x, y, k, z, A, l, B, C, D, f, g, E, c int32
	var F, G, H, I, n, J, o, p, q, K, L, r, N, O, P, d int32
	var h, i, Q, e, R, S, T, U, s, V, t, W, X, Y, j, u int32
	var Z, aa, ab, ac int32
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 138389
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = 12
	*(*int32)(unsafe.Add(a, _consts[2])) = b + y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	z = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if z&k != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138390
	l = Fn24853(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138391
	C = Fn24849(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < l {
		goto c
	}
	f = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138392
	g = Fn24864(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138394
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	c = Fn24721(m, g, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138396
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+16))
	if I&-2 == 5442 {
		o = c
		goto f
	}
	n = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
f:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+64)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138391
	q = f + p
	K = Fn24849(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q <= K {
		f = q
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138397
	r = Fn24853(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138398
	O = Fn24849(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < r {
		goto g
	}
	d = r
	h = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138399
	i = Fn24864(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138401
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	e = Fn24721(m, i, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138403
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if U&-2 == 5442 {
		t = e
		goto i
	}
	s = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	t = s
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t)+64)))
	if W == 0 {
		j = h
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 138404
	X = Fn1120(m, l0, l1, d, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = X + h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 138398
	u = d + 1
	Z = Fn24849(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if u <= Z {
		d = u
		h = j
		goto h
	}
	if 0 < j {
		goto c
	}
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = ab
	m.G0 = b + 32
	return
a:
	return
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
func Fn1314(m *base.Module) {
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151840
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn22911(m, 82550448)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151841
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[15])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151842
	e = Fn22911(m, 82550448)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151843
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[17])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151844
	f = Fn22911(m, 82550448)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = base.I32_div_s(f-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[19])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151846
	g = Fn22911(m, 82550448)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[21])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151848
	c = Fn22911(m, 82550448)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151849
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*int32)(unsafe.Add(a, _consts[22]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[23])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151850
	S = Fn25510(m, 82550448)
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
		W = *(*int32)(unsafe.Add(a, _consts[15]))
		X = *(*int32)(unsafe.Add(a, _consts[11]))
		Y = *(*int32)(unsafe.Add(a, _consts[12]))
		Z = base.I32_div_s(i-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(V)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = W
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[24])) = i
		aa = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
		ab = *(*int32)(unsafe.Add(a, _consts[19]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
		ac = *(*int32)(unsafe.Add(a, _consts[21]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = ad
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, b, l, r, s, d, e, c, t, u, v, f, w, n, x int32
	var o, g, y, z, A, h, B, C, D, i, E, F, G, j, H, I int32
	var J, K, k, L, N, O int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l3 < p {
		goto c
	}
	if l3 == 0 {
		o = l
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	if l2 < 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s-l3 < l2 {
		goto b
	}
	d = l2
	e = l3
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34389
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	f = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, d, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f <= -1 {
		goto i
	}
	n = e - f
	if 0 < n {
		d = f + d
		e = n
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = x
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = o
	m.G0 = b + 32
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34390
	k = Fn22911(m, 82575416)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34391
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn1610(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34392
	Fn22925(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34402
	j = Fn22911(m, 82571680)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34403
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn1610(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34404
	Fn22925(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34399
	i = Fn22911(m, 82572704)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34400
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn1610(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34401
	Fn22925(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34396
	h = Fn22911(m, 82572704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34397
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1610(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34398
	Fn22925(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34393
	g = Fn22911(m, 82571680)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34394
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1610(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34395
	Fn22925(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn1728(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, c, r, f, s, t, k, u, v, d, w, g, x int32
	var y, l, h, z, A, B, C, D, n, E, F, i, G, H, j, I int32
	var J, e, K, L int32
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 46355582025729
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	r = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 62
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if f == r {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10794
	t = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	k = *(*int32)(unsafe.Add(a, _consts[25]))
	if k&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = k | 1
	Fn1700(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10796
	v = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	d = Fn1729(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == -1 {
		e = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10798
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	x = Fn1702(m, g, s+-1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	if x == l {
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10800
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 528280977408
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	B = Fn1730(m, h, l, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[2])) = D
	if B != d {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10801
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	E = Fn1719(m, b, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if E != 0 {
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10803
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	G = Fn1706(m, i, 0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = K
	m.G0 = b + 48
	return e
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10805
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	I = Fn1706(m, j, 0, d+1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
	goto c
}
func Fn1923(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, b, D, E, i, F, q, r, s, t, u, G, j, d, H int32
	var v, e, w, I, x, k, l, y, f, J, c, K, z, g, A, n int32
	var L, N, o, p, h, O, P, Q int32
	_ = B
	B = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	if 65534 < uint32(l0+-1) {
		goto e
	}
	if l0&63488 != 55296 {
		goto e
	}
	h = 19
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	m.G0 = b + 32
	return h
a:
	Fn22930(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	if i == E {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13252
	e = i
h:
	w = 0
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = I + -1
	if x < w {
		h = w
		goto b
	}
	k = x
	l = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13253
	y = l + k
	f = base.I32_div_s(y, int32(2))
	if y < -1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J <= f {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K <= l0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l0 < z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13255
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13256
	n = l0 - z
	if n < 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if L <= n {
		goto a
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(g+12+n))))
	h = N
	goto b
g:
	F = 0
	q = *(*int32)(unsafe.Add(a, _consts[28]))
	if q != 0 {
		s = q
		goto l
	}
	r = 82592244
	*(*int32)(unsafe.Add(a, _consts[28])) = r
	s = r
l:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 13250
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if u == t {
		j = F
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	j = G
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13251
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	d = Fn23092(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = d
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 13252
	if d == v {
		goto d
	}
	e = d
	goto h
c:
	return 0
n:
	h = 0
	goto b
f:
	if p <= o {
		k = o
		l = p
		goto i
	}
	goto n
j:
	o = k
	p = f + 1
	goto f
k:
	o = f + -1
	p = l
	goto f
}
func Fn2387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, x, b, y, j, f, k, g, l, n, o, p, d, c, e, z int32
	var q, A, r, B, C, D, E, s, t, u, F, G, h, i, H, v int32
	var I, J, K int32
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if l3 == w {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40277
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if l0 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= 0 {
		goto a
	}
	k = (l0 + 15) & -4
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(k+g<<2))) = 0
	if g <= l2 {
		goto c
	}
	l = 2
	n = f<<(uint(l)%32) + -8
	o = 0
	p = 31
	d = k + n
	c = g
	e = (l1+15)&-4 + (n - l2<<(uint(l)%32))
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40279
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z <= c {
		goto a
	}
	q = d + 4
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40280
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40281
	r = o - l2 + c + -1
	if r < 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B <= r {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(q))) = int32(uint32(C)>>(uint((o-l3)&p)%32)) | A
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40282
	if c < 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E < c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D << (uint(l3&p) % 32)
	s = -4
	t = c + -1
	if l2 < t {
		d = d + s
		c = t
		e = e + s
		goto f
	}
c:
	if l2 < 1 {
		goto g
	}
	h = (l0 + 15) & -4
	i = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40285
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H <= i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	v = i + 1
	if l2 != v {
		h = h + 4
		i = v
		goto h
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = I
	m.G0 = b + 32
	return
a:
	Fn22930(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 40283
	if l0 == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40284
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1608(m, l1, 0, l0, l2, F-l2)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto c
	}
d:
	return
}
func Fn2493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, s, b, t, c, u, v, w, x, y, l, z, n, A, d, e int32
	var o, B, p, C, q, f, g, D, E, r, F, G, h, H, I, J int32
	var i, K, L, N, j, O, P, Q, R int32
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4013
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if l1 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4014
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn1709(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4016
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if v != 0 {
		goto e
	}
	if c < 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4017
	w = Fn1709(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < c {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y-l < c {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = z + l<<1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if A == 0 {
		goto g
	}
	if c == 0 {
		goto b
	}
	d = n
	e = 0
h:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4022
	o = Fn1702(m, l1, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 8
	C = (o<<(uint(p)%32) | int32(uint32(o&65280)>>(uint(p)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(C)
	q = e + 1
	if c != q {
		d = d + 2
		e = q
		goto h
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G + c
	m.G0 = b + 32
	return l0
c:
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4029
	j = Fn22911(m, 82600040)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4030
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4031
	Fn22925(m, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4026
	i = Fn22911(m, 82571680)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4027
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1610(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4028
	Fn22925(m, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4023
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn22911(m, 82599272)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4024
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1610(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4025
	Fn22925(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if c == 0 {
		goto b
	}
	f = n
	g = 0
i:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4020
	D = Fn1702(m, l1, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(D)
	r = g + 1
	if c != r {
		f = f + 2
		g = r
		goto i
	}
	goto b
	goto b
}
func Fn2647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, q, r, c, s, t, u, v, d int32
	var w, e, x, y, z, A, f, B, C, D, E, F, G, H, I, g int32
	var h, J, K, L, N int32
	var O int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if l1 == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-4723) < 2 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if base.B2i32(uint32(r+-737) < 22) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99967
	c = Fn22911(m, 82660136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99968
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if base.B2i32(uint32(v+-737) < 22) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99970
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	e = l1
g:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+108))
	O = m.T0[A].(func(*base.Module, int32) int64)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99971
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99973
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l0 != 0 {
		h = c
		goto c
	}
d:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = Fn2823(m, l0, h, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = L
	m.G0 = b + 32
	return J
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99977
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-4723) < 2 {
		g = l1
		goto h
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = H
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99979
	if l0 == 0 {
		goto d
	}
	h = g
	goto c
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99974
	f = Fn22911(m, 82573472)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99975
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn1610(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99976
	Fn22925(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	d = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99970
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto d
	}
	e = d
	goto g
}
func Fn2944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, f, t, g, u, v, d, w, h, x, c int32
	var y, z, A, e, B, C, D, i, j, E, F, G, H, I, J, K int32
	var L, k, N, O, P, l, Q, R int32
	var n int64
	_ = C
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if l1 == o {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r + s<<3
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if t&-2 != 426 {
		goto e
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54982
	if l0 == g {
		goto b
	}
	u = Fn2945(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 54983
	d = Fn22911(m, 82644576)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54984
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	h = Fn1583(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54985
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54986
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54987
	A = *(*int32)(unsafe.Add(a, _consts[29]))
	e = Fn1572(m, c, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	C = Fn1572(m, e, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54990
	j = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54991
	Fn1605(m, d, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54992
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54995
	goto b
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = Q
	m.G0 = b + 32
	return l
e:
	k = b + 20
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54996
	N = *(*int32)(unsafe.Add(a, uint32(f)+132))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = O
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54994
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+136))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		l = K
		goto c
	}
a:
	return 0
}
func Fn3195(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, q, b, r, e, s, t, l, u, n, v, w, c, f, x, o int32
	var d, y, z, A, g, B, h, C, p, D, i, E, j, F, G, H int32
	var I, J, K, L, N, O int32
	_ = J
	k = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 229183749881860
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == k {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	l = Fn2175(m, e, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53362
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	if n&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = n | 1
	Fn3128(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53363
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == w {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53364
	if f < 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x <= f {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53365
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	d = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53366
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53367
	A = *(*int32)(unsafe.Add(a, _consts[34]))
	g = Fn1572(m, d, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53371
	if h == p {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[35]))
	i = Fn1572(m, h, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53373
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	j = Fn1572(m, i, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 53375
	if j != 0 {
		goto e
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
e:
	I = *(*int32)(unsafe.Add(a, _consts[36]))
	J = Fn1572(m, j, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 53376
	L = Fn1573(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	m.G0 = b + 32
	return L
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
a:
	return 0
}
func Fn3218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, u, b, v, j, k, w, l, n, o, d, x, y, z, f, A int32
	var p, q, c, B, C, g, D, E, F, r, G, H, I, J, h, K int32
	var L, s, N, O, i, P, Q int32
	var R, t int64
	_ = N
	e = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53582
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = Fn3175(m, l1, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		i = e
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(k)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53585
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+100))
	f = m.T0[z].(func(*base.Module, int32, int32, int64, int32, int32) int32)(m, d, o, R, n, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		h = p
		goto e
	}
	q = b + 32
	t = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(q))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53586
	c = Fn22911(m, 82631776)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	D = *(*int32)(unsafe.Add(a, _consts[37]))
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	r = 2048
	G = base.I32_div_s(c-F, r)
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 81604378625
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	J = base.I32_div_s(l0-I, r)
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	h = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53589
	K = Fn3190(m, h, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = P
	m.G0 = b + 48
	return i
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
d:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53590
	if l2 == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53591
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	N = Fn1723(m, l2, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 1
	goto c
}
func Fn3387(m *base.Module) {
	a := m.M
	var k, l, b, n, c, o, p, q, d, r, s, t, e, u, v, w int32
	var f, x, y, z, A, B, g, C, D, E, F int32
	var h, i, j int64
	_, _, _, _, _ = p, s, v, y, D
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 391035297464321
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 55212
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	c = Fn22911(m, 82644832)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	i = 7
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	p = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91046
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 55218
	d = Fn22911(m, 82644832)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 6
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
	s = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91047
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 55218
	e = Fn22911(m, 82644832)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 54
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 52
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 1
	v = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91048
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 55218
	f = Fn22911(m, 82644832)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 53
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 52
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[2])) = z
	*(*int32)(unsafe.Add(a, _consts[41])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91049
	A = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if A&1 != 0 {
		goto b
	}
	Fn3279(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91050
	g = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g != 0 {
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
	return
c:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, _consts[44])) = F
	m.G0 = b + 48
	return
}
func Fn3989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, i, d, j, w, k, e, f, l, h, x, n, y int32
	var g, o, p, z, A, q, B, C, D, r, E, F, G, H, s, I int32
	var J, K, c, L, N int32
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l0 == l1 {
		c = 1
		goto a
	}
	i = 0
	if l1 == i {
		c = i
		goto a
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = j + w<<3
	e = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(e+-6367) < 658 {
		c = d
		goto a
	}
	if uint32(e+-7027) < 1262 {
		c = d
		goto a
	}
	if uint32(e+-4351) < 2014 {
		c = d
		goto a
	}
	if uint32(e+-8291) < 4294960502 {
		c = d
		goto a
	}
	if uint32(e+-1507) < 2 {
		c = d
		goto a
	}
	if uint32(e+-1513) < 2456 {
		c = d
		goto a
	}
	if uint32(e+-3971) < 376 {
		c = d
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 10593
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(f+-6367) < 658 {
		goto b
	}
	if uint32(f+-7027) < 1262 {
		goto b
	}
	if uint32(f+-4351) < 2014 {
		goto b
	}
	if uint32(f+-8291) < 4294960502 {
		goto b
	}
	if uint32(f+-1507) < 2 {
		goto b
	}
	if uint32(f+-1513) < 2456 {
		goto b
	}
	if uint32(f+-3971) < 376 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	g = l1
	o = j
	p = l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10595
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o+z<<3)+116))
	q = m.T0[A].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	C = Fn3990(m, p, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10597
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+140))
	s = m.T0[H].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10598
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	J = Fn3990(m, r, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J != 0 {
		c = 1
		goto a
	}
e:
	c = 0
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = L
	m.G0 = b + 32
	return c
f:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10594
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if h == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	g = h
	o = y
	p = n
	goto d
c:
	return 0
}
func Fn4730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, b, r, h, c, s, t, u, v, w, x, d, y, z, i int32
	var A, B, C, D, E, e, F, j, k, G, H, I, J, K, l, L int32
	var N, O, P, Q, R, f, S, T, n, U, V, W, X, Y, g, Z int32
	var aa int32
	var o int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 167731357810692
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	h = -1
	c = Fn4711(m, l0, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39054
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	t = Fn1709(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39055
	if l3 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if v < t+l1 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39056
	w = Fn1709(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 1 {
		goto d
	}
	d = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39062
	y = Fn1702(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39063
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39064
	i = l1 + d
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+104))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l2, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if y == D {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39066
	e = Fn1702(m, c, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 25 < uint32(e+-97) {
		goto g
	}
	k = (e + 96) & 95
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39067
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+104))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l2, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k != J {
		g = h
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39056
	l = d + 1
	L = Fn1709(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l < L {
		d = l
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39058
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = Fn1709(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn4898(m, l3, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39059
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	S = Fn1709(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39061
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if f == n {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<3)+116))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, S+l1, l2, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = X
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = Z
	m.G0 = b + 32
	return g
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
a:
	return 0
g:
	if uint32(e+-65) < 26 {
		goto i
	}
	j = e
j:
	k = j
	goto h
i:
	j = e | 32
	goto j
}
func Fn4847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, n, b, o, d, p, q, r, i, s, f, t, u, v, w, x int32
	var g, y, e, j, z, A, B, C, D, k, E, F, G, H, I, l int32
	var J, K, L, N, O, c, P, Q int32
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40282498269186
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == h {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+120))
	i = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if -1 < i {
		c = i
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9380
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9381
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9382
	if l2 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9383
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+104))
	g = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9385
	e = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto c
	}
	j = -1
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9386
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if g&64512 == 55296 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9387
	if base.B2i32(g&64512 == 56320) == 0 {
		goto b
	}
	if l1 <= u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9388
	k = -1
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l2, l1+k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9389
	if base.B2i32(H&64512 == 55296) == 0 {
		goto b
	}
	c = k
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = P
	m.G0 = b + 32
	return c
c:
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
b:
	c = 1
	goto d
e:
	l = l1 + 1
	if t <= l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9390
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+104))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l2, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9391
	if N&64512 == 56320 {
		c = j
		goto d
	}
	goto b
	goto b
}
func Fn5018(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, r, s, t, u, c, v, w, j, x, y int32
	var z, A, B, C, D, k, f, E, F, G, H, I, g, J, K, e int32
	var L, h, l, N, O, P, Q, R, i, S, T int32
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 15483357102081
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == n {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3606
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if v != 0 {
		j = t
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if x < 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if y != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3607
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 16651588206592
	B = Fn5001(m, c, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3609
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	E = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 16651588206592
	F = Fn5001(m, f, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3611
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == H {
		goto b
	}
	J = Fn5003(m, g, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if F != J {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3612
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = L + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3613
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if j < l {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3614
	N = Fn5019(m, l0, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		i = 1
		goto d
	}
g:
	i = 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = S
	m.G0 = b + 48
	return i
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3615
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = Fn5019(m, l0, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = Q
	goto d
}
func Fn5088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, u, b, v, w, l, x, y, z, A, n, B, e, C, D, f int32
	var E, F, G, g, h, i, H, I, c, o, j, d, J, k, K, L int32
	var p, N, q, r, s, O, P, Q int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 8767
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	Fn4668(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8768
	if l1 == l {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	n = A + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8769
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = base.I32_div_s(B, n)
	C = Fn22907(m, 82491784, e<<7)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = C
	g = -128
	h = f
	i = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8771
	H = Fn5118(m, l0, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if e < 1 {
		goto e
	}
	c = 0
	o = g
	j = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8772
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = J*c + H
	if k < 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K <= k {
		goto b
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32((l2+13)&-2+k<<1))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8773
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8774
	if c == 16777216 {
		goto b
	}
	p = o + 128
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N <= p {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32((d+13)&-2+j))) = uint16(L)
	q = c + 1
	if e != q {
		c = q
		o = p
		j = j + 256
		goto f
	}
e:
	r = 1
	s = i + r
	if s != 128 {
		g = g + r
		h = h + 2
		i = s
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22930(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn5257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, j, y, z, d, e, k, A, f, B, l, n, C int32
	var D, o, E, g, F, p, q, G, H, r, I, h, J, s, K, L int32
	var N, t, O, i, P, u, Q, R, S, c, T, U int32
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	j = 1
	if l1 == v {
		c = j
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = y + z<<3
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(e+-1055) {
		goto d
	}
	if 4294967293 < uint32(e+-1023) {
		goto e
	}
	if 4294967291 < uint32(e+-1027) {
		goto f
	}
	if uint32(e+-1021) < 4294967294 {
		c = j
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9350
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(A+-1021) {
		l = l1
		goto g
	}
	f = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9351
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	l = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9352
	n = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	C = Fn4478(m, k, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = T
	m.G0 = b + 32
	return c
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9359
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(O+-1055) {
		u = l1
		goto h
	}
	i = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9360
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto c
	}
	u = i
h:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9361
	Q = *(*int32)(unsafe.Add(a, uint32(u)+32))
	R = Fn4477(m, t, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9356
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967293 < uint32(I+-1023) {
		s = l1
		goto i
	}
	h = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto c
	}
	s = h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9358
	K = int32(*(*uint16)(unsafe.Add(a, uint32(s)+28)))
	L = Fn4477(m, r, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = L
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9353
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 4294967291 < uint32(E+-1027) {
		p = l1
		goto j
	}
	g = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9354
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	p = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355
	q = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	G = Fn4478(m, o, q)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = G
		goto b
	}
a:
	return 0
}
func Fn5517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, g, u, c, v, w, x, e, y, z, A, B, i int32
	var C, d, D, E, F, G, j, h, k, l, n, H, o, f, I, p int32
	var J, K, L, N, O, P, Q, R int32
	var q int64
	_ = r
	r = 0
	s = m.G0
	b = s - 64
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 413493681455108
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	g = Fn5519(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96277
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96278
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(w < x) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96279
	e = Fn3478(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96281
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-4975) < 2 {
		d = e
		goto f
	}
	i = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	d = i
f:
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96282
	E = Fn15303(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96283
	G = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 73018738999297
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	if h == G {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96284
	k = *(*int32)(unsafe.Add(a, uint32(h)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	n = Fn12457(m, k, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96285
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	f = Fn5520(m, l0, l1, d, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96286
	if f == p {
		goto b
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	N = base.I32_div_s(f-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96278
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if O < P {
		goto e
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = Q
	m.G0 = b + 64
	return
a:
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
}
func Fn5711(m *base.Module) {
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101862
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn22911(m, 82749344)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[47])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101864
	e = Fn22911(m, 82749344)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101865
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[48]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[49])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101866
	f = Fn22911(m, 82749344)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101867
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[50]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = base.I32_div_s(f-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[51])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101868
	g = Fn22911(m, 82749344)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101869
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[52]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[53])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101870
	c = Fn22911(m, 82749344)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101871
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*int32)(unsafe.Add(a, _consts[54]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[55])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101872
	S = Fn25510(m, 82749344)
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
		W = *(*int32)(unsafe.Add(a, _consts[47]))
		X = *(*int32)(unsafe.Add(a, _consts[11]))
		Y = *(*int32)(unsafe.Add(a, _consts[12]))
		Z = base.I32_div_s(i-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(V)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = W
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[56])) = i
		aa = *(*int32)(unsafe.Add(a, _consts[49]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
		ab = *(*int32)(unsafe.Add(a, _consts[51]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
		ac = *(*int32)(unsafe.Add(a, _consts[53]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = ad
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn6212(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, t, b, u, e, g, v, k, c, w, l, f, x, y, z, A int32
	var n, B, o, C, D, h, E, F, G, p, H, q, I, J, i, K int32
	var L, N, r, O, s, P, d, Q, R int32
	j = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 698623675334658
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == j {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162662
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if v != 1 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162663
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	c = Fn6054(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if c == 0 {
		d = k
		goto b
	}
	l = 1
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(f+x<<3)+16))
	switch int32(uint32(y+-5032) >> (uint(l) % 32)) {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		d = l
		goto b
	case 5:
		goto f
	}
	d = 0
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = Q
	m.G0 = b + 48
	return d
a:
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
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162671
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(f+L<<3)+16))
	if N&-2 == 5032 {
		s = c
		goto g
	}
	r = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if r == 0 {
		goto a
	}
	s = r
g:
	P = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	d = P
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162669
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(f+F<<3)+16))
	if G&-2 == 5036 {
		q = c
		goto h
	}
	p = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if p == 0 {
		goto a
	}
	q = p
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	i = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 106050
	if i == I {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d = base.B2i32(K < 1)
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 162666
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(f+z<<3)+16))
	if A&-2 == 5042 {
		o = c
		goto i
	}
	n = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if n == 0 {
		goto a
	}
	o = n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 106050
	if h == C {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = base.B2i32(E < 1)
	goto b
}
func Fn6374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, p, b, q, r, s, t, u, v, c, w, f, x, d, y, z int32
	var g, A, B, C, e, D, E, F, i, G, j, H, I, J, K, L int32
	var k, N, O, l, P int32
	var n, o int64
	h = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 309881890406404
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if l1 == h {
		c = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 1454 {
		c = l1
		goto c
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72151
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72152
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	w = *(*int32)(unsafe.Add(a, _consts[57]))
	f = Fn15667(m, l3, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72153
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72156
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	y = Fn17723(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = Fn9670(m, d, f, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72157
	Fn6078(m, c, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72159
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	C = *(*int32)(unsafe.Add(a, _consts[58]))
	e = Fn15667(m, l3, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72160
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	E = Fn1709(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72161
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72162
	i = Fn5530(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72163
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = Fn12457(m, i, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72164
	Fn6076(m, c, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 72165
	J = Fn8460(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = J
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = P
	m.G0 = b + 32
	return l
a:
	return 0
f:
	k = b + 16
	o = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 72158
	N = Fn8461(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = N
	goto g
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
}
func Fn6565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, e, q, r, s, t int32
	var u, v, w, d, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, f, Q, R, S, T, U, V, W int32
	_, _, _, _, _, _, _, _, _ = g, n, r, u, B, D, G, N, R
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 71786
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71787
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71788
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	n = Fn1723(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71789
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71790
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	e = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = Fn1723(m, c, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71792
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71793
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	d = Fn15667(m, l2, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71794
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	y = Fn1708(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71795
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71796
	D = Fn1723(m, c, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = *(*int32)(unsafe.Add(a, _consts[62]))
	G = Fn1723(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71798
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	J = Fn15667(m, l2, I, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71799
	L = *(*int32)(unsafe.Add(a, _consts[63]))
	N = Fn1723(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71800
	P = *(*int32)(unsafe.Add(a, _consts[57]))
	f = Fn15667(m, l2, P, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71801
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	R = Fn1723(m, c, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 71802
	T = Fn1573(m, c)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = V
		m.G0 = b + 32
		return T
	}
a:
	return 0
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
}
func Fn6570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, e, q, r, s, t int32
	var u, v, w, d, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, f, Q, R, S, T, U, V, W int32
	_, _, _, _, _, _, _, _, _ = g, n, r, u, B, D, G, N, R
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 71846
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71847
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71848
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	n = Fn1723(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71849
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71850
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	e = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71851
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = Fn1723(m, c, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71852
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71853
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	d = Fn15667(m, l2, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71854
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	y = Fn1708(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71855
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71856
	D = Fn1723(m, c, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71857
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = *(*int32)(unsafe.Add(a, _consts[62]))
	G = Fn1723(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71858
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	J = Fn15667(m, l2, I, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71859
	L = *(*int32)(unsafe.Add(a, _consts[63]))
	N = Fn1723(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71860
	P = *(*int32)(unsafe.Add(a, _consts[57]))
	f = Fn15667(m, l2, P, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71861
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	R = Fn1723(m, c, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 71862
	T = Fn1573(m, c)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = V
		m.G0 = b + 32
		return T
	}
a:
	return 0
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
}
func Fn6904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, b, p, q, r, s, c, t, u, v, w, i, j, x, d int32
	var y, e, z, A, B, C, k, D, E, F, G, H, I, l, f, J int32
	var K, g, L, N, O int32
	var n int64
	_ = E
	h = 0
	o = m.G0
	b = o - 64
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 813020129263621
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if l0 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189297
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+196))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	u = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if u&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189300
	w = 0
	i = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if c == w {
		goto b
	}
	j = Fn17680(m, c, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189301
	d = Fn22911(m, 82803536)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189302
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	e = Fn22911(m, 82804048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189303
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+224))
	k = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189304
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 830874308313088
	Fn6896(m, e, j, k, 10)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[2])) = I
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189305
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	f = Fn22911(m, 82646704)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189306
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	Fn3419(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189307
	g = 0
	Fn6895(m, d, l0, g, l1, g, e, l, g, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = N
	m.G0 = b + 64
	return d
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
a:
	return 0
}
func Fn6906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, b, p, q, r, s, c, t, u, v, w, h, i, x, d int32
	var y, e, z, A, B, C, j, D, E, F, G, H, I, k, f, J int32
	var K, l, L, N, O int32
	var n int64
	_ = E
	g = 0
	o = m.G0
	b = o - 64
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 813071668871173
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if l0 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189309
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+196))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	u = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if u&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189312
	w = 0
	h = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if c == w {
		goto b
	}
	i = Fn17680(m, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189313
	d = Fn22911(m, 82803536)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189314
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	e = Fn22911(m, 82804048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189315
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+224))
	j = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189316
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 830874308313088
	Fn6896(m, e, i, j, 10)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[2])) = I
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189317
	k = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	f = Fn22911(m, 82646704)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189318
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	Fn3419(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189319
	l = 0
	Fn6895(m, d, l0, l, l1, l2, e, k, l, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = N
	m.G0 = b + 64
	return d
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
a:
	return 0
}
func Fn7139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, q, b, r, g, c, s, t, u, d, v, n, w, h, o, x int32
	var y, e, p, z, A, i, B, C, D, j, E, F, G, H, f, I int32
	var J int32
	var k, K float64
	l = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 868489631891458
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == l {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202212
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202213
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(t < u) == 0 {
		goto d
	}
	k = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202214
	d = Fn3478(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(n+w<<3)+16))
	if uint32(h+-7665) < 168 {
		goto c
	}
	if uint32(h+-7835) < 4294965232 {
		goto c
	}
	if 1785 < uint32(h+-5855) {
		e = d
		p = n
		goto f
	}
c:
	o = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	e = o
	p = y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202217
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(p+z<<3)+228))
	i = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == l1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202220
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202213
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C < D {
		k = base.F64_add(k, base.F64_add(K, float64(20)))
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202221
	j = Fn22911(m, 82573472)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202222
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202223
	Fn22925(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 202218
	f = Fn22911(m, 83039216)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 202219
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = float64(25)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = k
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = J
	m.G0 = b + 32
	return f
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
	return 0
}
func Fn7865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, g, d, t, u, c, v, w, x, e, y, j, k int32
	var h, z, i, A, l, B, C, D, E, f, F, n, G, H, I, J int32
	var K, o, L, N, O, P, Q, R int32
	var p int64
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 586211496296453
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == q {
		goto a
	}
	d = Fn12511(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 136489
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if u == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136491
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+112))
	e = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 136492
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136493
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k < j {
		goto d
	}
	h = k
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136494
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136495
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	A = base.I32_div_s(h-z, int32(2))
	l = Fn7812(m, l1, A, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136497
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if i == 0 {
		goto a
	}
	Fn12512(m, i, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136498
	F = base.I32_div_s(h-D, int32(2))
	n = Fn7812(m, l1, F, E+1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if f == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+100))
	m.T0[J].(func(*base.Module, int32, int32))(m, f, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = Q
	m.G0 = b + 48
	return
a:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136502
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if c == o {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+100))
	m.T0[O].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto f
d:
	h = j
	goto e
}
func Fn7989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, b, H, n, o, f, I, i, J, K, L, N, O, P, p int32
	var j, Q, R, S, T, k, U, V, q, W, r, X, Y, Z int32
	var s, c, d, aa, h, e, l, t, u, g, v, w, x, y, z, A float64
	var B, C, D, E float64
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 777818577305601
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == F {
		goto b
	}
	s = float64(0)
	o = n
	c = s
	d = s
	f = 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if I <= f {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181101
	i = Fn3618(m, o, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181103
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		goto l
	}
	p = 0
f:
	j = Fn7998(m, l0, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181105
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+152))
	k = m.T0[T].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181106
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(k)+8))
	h = base.F64_add(aa, float64(17))
	e = float64(12)
	l = *(*float64)(unsafe.Add(a, uint32(k)+16))
	if base.F64_ne(e, e) != 0 {
		u = e
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto c
	}
	g = l
m:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if V != 0 {
		goto n
	}
	if f != 0 {
		goto o
	}
	v = float64(0)
p:
	if base.F64_ne(d, d) != 0 {
		x = d
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto d
	}
	y = g
q:
	D = base.F64_add(c, base.F64_add(v, h))
	E = y
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181100
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q != 0 {
		o = q
		c = D
		d = E
		f = f + 1
		goto j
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
k:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 181107
	r = Fn22911(m, 83101624)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 181108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	Fn13485(m, r, c, d)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = Z
		m.G0 = b + 32
		return r
	}
a:
	return 0
l:
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if uint32(N+-1) < 2 {
		p = i
		goto f
	}
	O = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = O
	goto f
g:
	g = u
	goto m
c:
	if base.F64_ge(e, l) != 0 {
		goto s
	}
	t = l
t:
	u = t
	goto g
s:
	t = e
	goto t
n:
	if f != 0 {
		goto u
	}
	z = float64(0)
v:
	if base.F64_ne(c, c) != 0 {
		B = c
		goto i
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto e
	}
	C = h
w:
	D = C
	E = base.F64_add(d, base.F64_add(z, g))
	goto r
o:
	v = float64(15)
	goto p
h:
	y = x
	goto q
d:
	if base.F64_ge(d, g) != 0 {
		goto x
	}
	w = g
y:
	x = w
	goto h
x:
	w = d
	goto y
u:
	z = float64(7.5)
	goto v
i:
	C = B
	goto w
e:
	if base.F64_ge(c, h) != 0 {
		goto z
	}
	A = h
A:
	B = A
	goto i
z:
	A = c
	goto A
}
func Fn7999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, y, e, z, A, B, g, C, D, E, F, j, G, f int32
	var H, o, I, J, k, K, L, N, O, P int32
	var Q, R, p, c, S, T, d, U, V, h, q, r, s, W, X, i float64
	var t, u, v, l, n float64
	_ = w
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 165927
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	e = Fn8000(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165928
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165929
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A <= 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165930
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B <= 0 {
		goto c
	}
	g = (e + 19) & -8
	Q = *(*float64)(unsafe.Add(a, uint32(g)+16))
	R = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165931
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C <= 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165932
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D <= 1 {
		goto c
	}
	p = float64(40)
	c = base.F64_add(base.F64_sub(Q, R), p)
	S = *(*float64)(unsafe.Add(a, uint32(g)+24))
	T = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 165933
	d = base.F64_add(base.F64_sub(S, T), p)
	E = Fn8001(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		l = c
		n = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165934
	j = Fn8002(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	f = Fn7989(m, j, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, _consts[67]))
	if o == I {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	if o == J {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165937
	if f == 0 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(f)+16))
	V = *(*float64)(unsafe.Add(a, uint32(f)+8))
	h = base.F64_add(V, float64(40))
	if base.F64_ne(c, c) != 0 {
		r = c
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto d
	}
	s = h
j:
	l = s
	n = base.F64_add(d, base.F64_add(U, float64(20)))
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165939
	k = Fn22911(m, 83101624)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165940
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn13485(m, k, l, n)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = N
		m.G0 = b + 32
		return k
	}
a:
	return 0
c:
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 165938
	if f == 0 {
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(f)+8))
	X = *(*float64)(unsafe.Add(a, uint32(f)+16))
	i = base.F64_add(X, float64(40))
	if base.F64_ne(d, d) != 0 {
		u = d
		goto i
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto e
	}
	v = i
k:
	l = base.F64_add(c, base.F64_add(W, float64(20)))
	n = v
	goto f
h:
	s = r
	goto j
d:
	if base.F64_ge(c, h) != 0 {
		goto l
	}
	q = h
m:
	r = q
	goto h
l:
	q = c
	goto m
i:
	v = u
	goto k
e:
	if base.F64_ge(d, i) != 0 {
		goto n
	}
	t = i
o:
	u = t
	goto i
n:
	t = d
	goto o
}
func Fn8018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, y, e, z, A, B, g, C, D, E, F, G, j, H int32
	var f, I, o, J, K, k, L, N, O, P, Q int32
	var R, S, p, c, T, U, d, V, W, h, q, r, s, X, Y, i float64
	var t, u, v, l, n float64
	_ = w
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 164470
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	e = Fn8019(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164471
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164472
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A <= 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164473
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B <= 0 {
		goto c
	}
	g = (e + 19) & -8
	R = *(*float64)(unsafe.Add(a, uint32(g)+16))
	S = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164474
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C <= 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164475
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D <= 1 {
		goto c
	}
	p = float64(40)
	c = base.F64_add(base.F64_sub(R, S), p)
	T = *(*float64)(unsafe.Add(a, uint32(g)+24))
	U = *(*float64)(unsafe.Add(a, uint32(g)+8))
	d = base.F64_add(base.F64_sub(T, U), p)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = *(*int32)(unsafe.Add(a, _consts[69]))
	if E == G {
		l = c
		n = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164477
	j = Fn8020(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164479
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	f = Fn7989(m, j, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, _consts[67]))
	if o == J {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[68]))
	if o == K {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164480
	if f == 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(f)+16))
	W = *(*float64)(unsafe.Add(a, uint32(f)+8))
	h = base.F64_add(W, float64(40))
	if base.F64_ne(c, c) != 0 {
		r = c
		goto h
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto d
	}
	s = h
j:
	l = s
	n = base.F64_add(d, base.F64_add(V, float64(20)))
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164482
	k = Fn22911(m, 83101624)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn13485(m, k, l, n)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = O
		m.G0 = b + 32
		return k
	}
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164481
	if f == 0 {
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(f)+8))
	Y = *(*float64)(unsafe.Add(a, uint32(f)+16))
	i = base.F64_add(Y, float64(40))
	if base.F64_ne(d, d) != 0 {
		u = d
		goto i
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto e
	}
	v = i
k:
	l = base.F64_add(c, base.F64_add(X, float64(20)))
	n = v
	goto f
h:
	s = r
	goto j
d:
	if base.F64_ge(c, h) != 0 {
		goto l
	}
	q = h
m:
	r = q
	goto h
l:
	q = c
	goto m
i:
	v = u
	goto k
e:
	if base.F64_ge(d, i) != 0 {
		goto n
	}
	t = i
o:
	u = t
	goto i
n:
	t = d
	goto o
}
func Fn8133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, b, u, f, v, d, w, g, l, x, y, z, c, A, h int32
	var i, B, C, D, E, n, j, F, o, e, G, k, p, H, I, J int32
	var q, K, L, N, O, P, Q, R, r, S, T int32
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 165891
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	f = Fn8134(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165893
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	d = Fn17681(m, f, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165894
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165896
	l = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+100))
	c = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165898
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn17649(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165899
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if C&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165901
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if i == E {
		goto b
	}
	j = Fn17680(m, i, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165903
	if j == o {
		goto b
	}
	e = Fn17681(m, j, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165904
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165906
	p = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if e == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+100))
	q = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 165907
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+80))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		r = c
		goto e
	}
d:
	r = 0
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = S
	m.G0 = b + 32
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
}
func Fn8447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, g, l, e, n, o, f, p, q, r, c, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var h, d, K, L, N int32
	_ = q
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 66099
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	g = *(*int32)(unsafe.Add(a, _consts[71]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = g | 1
	Fn8439(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66100
	e = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66101
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1584(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66102
	f = Fn1572(m, e, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66104
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	q = Fn1572(m, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66105
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn1573(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66106
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66107
	t = *(*int32)(unsafe.Add(a, _consts[72]))
	u = Fn2174(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	d = 89353312
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	m.G0 = b + 32
	return L
a:
	return 0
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66108
	w = *(*int32)(unsafe.Add(a, _consts[73]))
	x = Fn2174(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = 89353308
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66109
	z = *(*int32)(unsafe.Add(a, _consts[74]))
	A = Fn2174(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = 89353304
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66110
	C = *(*int32)(unsafe.Add(a, _consts[75]))
	D = Fn2174(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = 89353300
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66111
	F = *(*int32)(unsafe.Add(a, _consts[76]))
	G = Fn2174(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = 89353300
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 66112
	I = Fn1708(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto f
	}
	h = 43088
g:
	d = 89310208 + h
	goto b
f:
	h = 43084
	goto g
}
func Fn8456(m *base.Module) int32 {
	a := m.M
	var t, u, b, v, h, w, d, e, c, x, y, z, A, B, C, D int32
	var i, j, E, k, F, l, n, G, o, H, f, I, g, J, p, K int32
	var L, q, r, s, N, O, P int32
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 66576
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	h = *(*int32)(unsafe.Add(a, _consts[71]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = h | 1
	Fn8439(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66577
	d = 0
	e = 1
	c = Fn5108(m, d, d, d, d, d, e, e, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66578
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn5109(m, c, 45, 47)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66579
	Fn5109(m, c, 48, 58)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66580
	Fn5109(m, c, 61, 62)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66581
	Fn5109(m, c, 65, 91)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66582
	Fn5109(m, c, 95, 96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66583
	Fn5109(m, c, 97, 123)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66584
	i = 1
	j = Fn5111(m, c, i, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66585
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn5121(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66586
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = 1
	n = Fn5110(m, l, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66587
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = Fn5113(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66588
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	f = Fn5112(m, k, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66589
	g = Fn5127(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66590
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	p = Fn5133(m, f, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66591
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	q = 0
	r = -1
	s = Fn5102(m, L, q, p, q, r, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 66592
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Fn5103(m, f, g)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = P
		m.G0 = b + 32
		return s
	}
a:
	return 0
}
func Fn8866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, q, b, r, s, h, t, u, i, v, j, w, c, x, y, z int32
	var d, A, e, B, k, C, D, l, E, F, G, f, H, n, I, J int32
	var K, L, N, o, O, P int32
	var g float64
	_ = C
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 203242147414019
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l3 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47322
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	s = *(*int32)(unsafe.Add(a, _consts[78]))
	h = Fn15667(m, l3, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	g = Fn21108(m, h, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if base.F64_eq(g, g) != 0 {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47324
	v = *(*int32)(unsafe.Add(a, _consts[78]))
	j = Fn15667(m, l3, v, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47325
	c = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47326
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47327
	z = *(*int32)(unsafe.Add(a, _consts[79]))
	d = Fn1572(m, c, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47329
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47331
	if e == k {
		goto b
	}
	C = Fn1586(m, e, 34)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47332
	l = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47333
	F = Fn8458(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = F
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	m.G0 = b + 32
	return o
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
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47334
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 82757872)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47335
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == 0 {
		goto b
	}
	n = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = base.I32_div_s(l1-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47336
	L = Fn8460(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = L
	goto d
}
func Fn8872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, q, b, r, s, h, t, u, i, v, j, w, c, x, y, z int32
	var d, A, e, B, k, C, D, l, E, F, G, f, H, n, I, J int32
	var K, L, N, o, O, P int32
	var g float64
	_ = C
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 203035988983811
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if l3 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47274
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	s = *(*int32)(unsafe.Add(a, _consts[80]))
	h = Fn15667(m, l3, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47275
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	g = Fn21108(m, h, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if base.F64_eq(g, g) != 0 {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47276
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	j = Fn15667(m, l3, v, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47277
	c = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47279
	z = *(*int32)(unsafe.Add(a, _consts[79]))
	d = Fn1572(m, c, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47281
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47283
	if e == k {
		goto b
	}
	C = Fn1586(m, e, 34)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47284
	l = Fn1573(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47285
	F = Fn8458(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = F
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	m.G0 = b + 32
	return o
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
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47286
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 82758128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47287
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l1 == 0 {
		goto b
	}
	n = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = base.I32_div_s(l1-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 47288
	L = Fn8460(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = L
	goto d
}
func Fn9027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, d, f, w, x, i, e, q, y, j, z, A, k int32
	var g, B, C, D, E, r, F, l, G, H, I, J, K, n, h, L int32
	var N, O, c, s, P, Q, o, R, S, p, T, U int32
	_ = R
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 212197154226180
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49407
	f = Fn22911(m, 82646704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49408
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn3419(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	e = 0
	q = i
d:
	y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if y <= e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49411
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	z = Fn3618(m, j, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49413
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	g = Fn3618(m, k, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49416
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-861) < 86 {
		l = g
		goto g
	}
	r = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	l = r
g:
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+128))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto h
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	h = Fn3618(m, n, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49419
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h != 0 {
		goto i
	}
	o = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49421
	if f == 0 {
		goto b
	}
	R = Fn3413(m, f, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p != 0 {
		e = e + 1
		q = p
		goto d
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
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = U
	m.G0 = b + 32
	return f
a:
	return 0
i:
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	s = -2
	if base.B2i32(uint32(c+-3137) < 1192)&base.B2i32(uint32(c+-3759) < 4294967172)&(base.B2i32(uint32(c+-4071) < 4294966986)&base.B2i32(uint32(c+-4109) < 4294967260))&(base.B2i32(uint32(c+-4179) < 4294967288)&base.B2i32(uint32(c+-4201) < 4294967286))&(base.B2i32(uint32(c+-4227) < uint32(s))&base.B2i32(uint32(c+-4321) < 4294967214))&base.B2i32(uint32(c+-4327) < uint32(s)) != 0 {
		o = h
		goto c
	}
	P = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = P
	goto c
}
func Fn9191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, v, w, x, y, z, c, e, A, f, B, k, l int32
	var g, C, h, D, d, E, F, G, i, n, H, o, I, p, J, K int32
	var q, L, N, O, r, P, Q int32
	var s int64
	j = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 358728553463812
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if l1 == j {
		c = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-1438) < 16 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83524
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83525
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = Fn20799(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83527
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn19197(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83528
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83529
	l = 1
	g = Fn20803(m, l2, l, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83531
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	h = Fn21010(m, g, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83533
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	d = Fn20804(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83534
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83535
	F = Fn20800(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83537
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	n = Fn15613(m, i, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83538
	o = Fn20805(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 83540
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	J = Fn9185(m, b, c, n, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = J
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = P
	m.G0 = b + 32
	return r
a:
	return 0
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
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 83541
	L = *(*int32)(unsafe.Add(a, _consts[81]))
	N = Fn8458(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = N
	goto e
}
func Fn9361(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, f, g, n, o, p, q, r, s, c, t, u, v int32
	var e, w, x, y, z, A, B, C, D, E, F, G, H, h, I, J int32
	var K, L, N, O, P, Q, R, i, S, T, U, V, W, X, d, Y int32
	var Z int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7732
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	if g&f != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = g | 1
	Fn9033(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7734
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 1 {
		goto c
	}
	c = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7735
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	e = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7736
	x = Fn1936(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	if e == 64 {
		goto d
	}
	if e == 92 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[83]))
	d = z
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = Y
	m.G0 = b + 32
	return d
a:
	return 0
g:
	Fn22909(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = *(*int32)(unsafe.Add(a, _consts[83]))
	d = X
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7734
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	i = c + 1
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+100))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if i < V {
		c = i
		goto h
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7737
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+100))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c^-1+D < 5 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7738
	F = *(*int32)(unsafe.Add(a, _consts[84]))
	G = Fn9362(m, F, l0, c+1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7739
	h = c + 6
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+100))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h < L {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, _consts[83]))
	d = O
	goto b
e:
	R = *(*int32)(unsafe.Add(a, _consts[83]))
	d = R
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7740
	P = Fn9363(m, l0, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
	goto b
}
func Fn9378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, p, b, q, e, f, r, s, t, g, u, k, v, c, w, x int32
	var y, h, z, A, B, l, n, C, D, E, d, F, G, H, o, I int32
	var J, K, L, N int32
	var i float64
	_ = A
	j = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 68148246085636
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == j {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 15868
	r = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if r&1 != 0 {
		goto c
	}
	Fn5656(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	if f == t {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15869
	g = Fn22911(m, 82587408)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15870
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	k = Fn1583(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15871
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	c = Fn22911(m, 82569200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15872
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15873
	y = *(*int32)(unsafe.Add(a, _consts[87]))
	h = Fn1572(m, c, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15875
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	A = Fn1572(m, h, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15876
	n = Fn1573(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15877
	Fn1605(m, g, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15878
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22925(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15879
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn9372(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15880
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	i = Fn9373(m, l0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15881
	Fn9374(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15882
	o = Fn9380(m, l0, i, d, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15883
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	J = Fn9376(m, l0, o, l1, d, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = L
	m.G0 = b + 32
	return J
}
func Fn9757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64) {
	a := m.M
	var w, x, b, y, f, z, n, o, p, c, k, g, A, h, B, C int32
	var D, q, E, F int32
	var i, d, l, e, j, r, G, H float64
	var s, t, u, v int64
	_, _ = w, C
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 135321
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	f = Fn13456(m, l3, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135322
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	i = *(*float64)(unsafe.Add(a, uint32(f)+72))
	d = base.F64_div(i, l5)
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_ne(d, d) != 0 {
		goto d
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto g
	}
	n = -2147483648
h:
	j = l5
	c = n
c:
	if c < 1 {
		goto e
	}
	r = base.F64_mul(j, float64(0.2))
	k = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135323
	g = Fn13457(m, f, base.F64_div(base.F64_mul(i, base.F64_convert_i32_u(k)), base.F64_convert_i32_u(c)), float64(0))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135324
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135325
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135326
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	t = (s*8602081037417187945 + 277363943098) & 281474976710655
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135327
	H = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	v = (u*8602081037417187945 + 277363943098) & 281474976710655
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 135328
	h = Fn22911(m, 83102656)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135329
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_add(H, base.F64_mul(r, base.F64_mul(base.F64_convert_i64_u(int64(uint64(v)>>21)|(u*806876925344+352)&9007199120523264), float64(1.1102230246251565e-16))))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_add(G, base.F64_mul(r, base.F64_mul(base.F64_convert_i64_u(int64(uint64(t)>>21)|(s*806876925344+352)&9007199120523264), float64(1.1102230246251565e-16))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135331
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if l2 == 0 {
		goto b
	}
	C = Fn3413(m, l2, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = k + 1
	if c != q {
		k = q
		goto i
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = E
	m.G0 = b + 32
	return
a:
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
d:
	l = base.F64_mul(i, float64(0.5))
	e = base.F64_div(i, l)
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto j
	}
	j = l
	c = base.I32_trunc_sat_f64_s(e)
	goto c
f:
	o = base.I32_trunc_sat_f64_s(d)
	if o != 0 {
		j = l5
		c = o
		goto c
	}
	goto d
g:
	n = 2147483647
	goto h
j:
	if base.F64_ne(e, e) != 0 {
		goto e
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto k
	}
	p = -2147483648
l:
	j = l
	c = p
	goto c
k:
	p = 2147483647
	goto l
}
func Fn9861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, d, x, e, y, z, A, i, B, f, C, D, E int32
	var j, F, k, l, g, G, n, o, H, p, c, I, q, h, J, r int32
	var K, L, N, s, O, P int32
	var t int64
	var Q, R float64
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 754522674692101
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	d = Fn9862(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175678
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+152))
	i = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175680
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+152))
	j = m.T0[E].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175682
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto b
	}
	g = Fn9855(m, b, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175683
	if d == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175684
	o = Fn13585(m, d, j, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175686
	if g == p {
		goto b
	}
	c = Fn9690(m, g, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175687
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == q {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if J == 0 {
		s = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175688
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175690
	if r == 0 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	R = Fn9854(m, b, Q, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 175691
	L = Fn13587(m, c, base.F64_add(R, float64(7)), float64(0))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = L
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	m.G0 = b + 48
	return s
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
func Fn10196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, x, b, y, z, g, n, d, A, B, C, h, D, i, E, o int32
	var F, G, p, q, c, H, I, J, r, e, K, s, t, j, u, v int32
	var k, L, N, O, w, f, P, Q int32
	l = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if l0 == l {
		f = l
		goto b
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[88]))
	if g == z {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69664
	r = g
f:
	e = Fn5063(m, r, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69665
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if t < 1 {
		f = s
		goto b
	}
	j = (e + 15) & -4
	u = t
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69666
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69667
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	k = Fn5754(m, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69669
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto c
	}
	N = Fn1736(m, k, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	w = u + -1
	if w == 0 {
		f = s
		goto b
	}
	j = j + 4
	u = w
	goto g
c:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = P
	m.G0 = b + 32
	return f
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 69655
	n = 0
	d = Fn5107(m, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69656
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn5109(m, d, 44, 45)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69657
	Fn5109(m, d, 59, 60)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69658
	h = Fn5120(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69659
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn5127(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69660
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	o = Fn5133(m, h, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69661
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	p = 0
	q = -1
	c = Fn5102(m, G, p, o, p, q, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69662
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn5103(m, h, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 69664
	if c == J {
		goto c
	}
	r = c
	goto f
a:
	return 0
d:
	f = 1
	goto b
	goto d
}
func Fn10400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, y, b, z, d, A, B, C, e, D, n, E, F, G, H, I int32
	var h, i, o, J, K, L, N, f, O, p, P, Q, j, R, S, T int32
	var U int32
	var q, r, s, c, g, t, u, k, V, v, w, x float64
	l = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 700285827678212
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if l1 == l {
		goto b
	}
	d = Fn3509(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163049
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163050
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	B = Fn3517(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto f
	}
	q = float64(0)
	w = q
	x = q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 163058
	j = Fn22911(m, 83101624)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163059
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn13485(m, j, x, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = T
	m.G0 = b + 32
	return j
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
f:
	r = float64(0)
	s = r
	c = r
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163051
	e = Fn3518(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163052
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = 0
	if e == n {
		h = n
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-1) < 2 {
		h = e
		goto d
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = H
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163054
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	o = Fn12854(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163055
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163056
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+100))
	f = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l2, o, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163057
	if f == p {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(c, c) != 0 {
		u = c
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
	k = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 163050
	V = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	v = base.F64_add(s, V)
	P = Fn3517(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		s = v
		c = k
		goto h
	}
	w = v
	x = k
	goto g
e:
	k = u
	goto i
c:
	if base.F64_ge(c, g) != 0 {
		goto j
	}
	t = g
k:
	u = t
	goto e
j:
	t = c
	goto k
}
func Fn10544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, r, b, s, c, t, u, v, w, h, x, i, j, d, y, z int32
	var k, A, B, l, C, D, E, F, G, H, e, I, n, f, J, o int32
	var p, K, q, L, N, O, P, Q, R, S int32
	g = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 43233140801540
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if l1 == g {
		goto b
	}
	c = Fn3618(m, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10068
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-1403) < 2 {
		i = c
		goto c
	}
	h = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
c:
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10069
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	d = Fn9361(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10071
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if d == z {
		goto b
	}
	A = Fn3590(m, d, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 10072
	l = Fn9390(m, l1, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10073
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn9313(m, l0, l, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	H = base.I32_div_s(l0-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 10074
	e = Fn22911(m, 82752720)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10075
	n = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	f = Fn10531(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10076
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10077
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = Fn10531(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10078
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = 0
	Fn5645(m, e, n, o, q, p, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = base.I32_div_s(l0-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = R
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
a:
	return
}
func Fn11504(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, b, x, c, y, z, d, A, l, B, n, C, D, e, E int32
	var F, G, H, I, J, o, g, K, h, i, p, q, r, L, s, t int32
	var N, f, O, j, P, Q, R, u, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var k int64
	_, _ = v, Y
	v = 0
	w = m.G0
	b = w - 64
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 368697172557830
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	c = Fn22911(m, 82646704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 85845
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn3419(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 85846
	d = Fn22911(m, 83010512)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 85847
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	l = *(*int32)(unsafe.Add(a, _consts[92]))
	if l&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = l | 1
	Fn11452(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 85848
	n = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	C = Fn25510(m, 82575928)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = Fn22907(m, C, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	H = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = J - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	if o < 1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = (e + 15) & -4
	i = K
	p = o
d:
	q = 4
	r = i + q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	s = p + -1
	if s != 0 {
		h = h + q
		i = r
		p = s
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 85849
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	t = Fn11407(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 85850
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	f = Fn22911(m, 83001032)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	j = 0
	P = *(*int32)(unsafe.Add(a, _consts[98]))
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	u = 2048
	S = base.I32_div_s(f-R, u)
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	V = base.I32_div_s(d-U, u)
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 85852
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	Fn11838(m, d, n, t, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 85854
	if c != 0 {
		goto e
	}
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
e:
	Y = Fn3413(m, c, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[2])) = aa
	m.G0 = b + 64
	return c
}
func Fn12008(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, u, b, v, i, j, e, w, x, y, z, A, B, k, c, C int32
	var l, n, f, D, E, F, G, H, I, o, d, J, p, K, g, L int32
	var N, O int32
	var q, r, s, P, Q, t float64
	h = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 569289325150211
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if i == h {
		goto b
	}
	e = Fn3618(m, i, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132549
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		k = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-4653) < 2 {
		k = e
		goto c
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132551
	if j == 0 {
		goto b
	}
	c = Fn12010(m, j, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132553
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l == 0 {
		goto b
	}
	f = Fn3618(m, l, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		goto e
	}
	o = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132556
	if n == 0 {
		goto b
	}
	d = Fn12010(m, n, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132557
	if c == p {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132558
	r = Fn13602(m, c, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132559
	if d == 0 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132560
	Q = *(*float64)(unsafe.Add(a, uint32(d)+16))
	t = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	g = Fn22911(m, 83102656)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132561
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_add(t, base.F64_mul(q, base.F64_div(base.F64_sub(t, Q), r)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(s, base.F64_mul(q, base.F64_div(base.F64_sub(s, P), r)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = N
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
a:
	return 0
e:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-4653) < 2 {
		o = f
		goto d
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = H
	goto d
}
func Fn12128(m *base.Module) {
	a := m.M
	var t, u, b, v, h, w, d, e, c, x, y, z, A, B, C, D int32
	var i, j, E, k, F, l, n, G, o, H, f, I, g, J, p, K int32
	var L, q, r, s, N, O, P, Q int32
	_, _ = t, P
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 88177
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	h = *(*int32)(unsafe.Add(a, _consts[99]))
	if h&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = h | 1
	Fn12128(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88178
	d = 0
	e = 1
	c = Fn5108(m, d, d, d, d, d, e, e, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88179
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn5109(m, c, 32, 33)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88180
	Fn5109(m, c, 45, 46)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88181
	Fn5109(m, c, 48, 58)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88182
	Fn5109(m, c, 65, 91)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88183
	Fn5109(m, c, 95, 96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88184
	Fn5109(m, c, 97, 123)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88185
	i = 1
	j = Fn5111(m, c, i, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88186
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn5121(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88187
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = 1
	n = Fn5110(m, l, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88188
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = Fn5113(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88189
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	f = Fn5112(m, k, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88190
	g = Fn5127(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88191
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	p = Fn5133(m, f, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	q = 0
	r = -1
	s = Fn5102(m, L, q, p, q, r, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88193
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Fn5103(m, f, g)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = 0
		*(*int32)(unsafe.Add(a, _consts[101])) = s
		Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = Q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12295(m *base.Module) {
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90809
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn22911(m, 83051496)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[102]))
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[103])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90811
	e = Fn22911(m, 83051496)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[105])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90813
	f = Fn22911(m, 83051496)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[106]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = base.I32_div_s(f-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[107])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90815
	g = Fn22911(m, 83051496)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[108]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[109])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 90817
	c = Fn22911(m, 83051496)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90818
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*int32)(unsafe.Add(a, _consts[110]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[111])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90819
	S = Fn25510(m, 83051496)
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
		W = *(*int32)(unsafe.Add(a, _consts[103]))
		X = *(*int32)(unsafe.Add(a, _consts[11]))
		Y = *(*int32)(unsafe.Add(a, _consts[12]))
		Z = base.I32_div_s(i-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(V)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = W
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[112])) = i
		aa = *(*int32)(unsafe.Add(a, _consts[105]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
		ab = *(*int32)(unsafe.Add(a, _consts[107]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
		ac = *(*int32)(unsafe.Add(a, _consts[109]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = ad
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12543(m *base.Module) {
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177602
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn22911(m, 83062048)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[113]))
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[114])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177604
	e = Fn22911(m, 83062048)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177605
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[115]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[116])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177606
	f = Fn22911(m, 83062048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177607
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = base.I32_div_s(f-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[118])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177608
	g = Fn22911(m, 83062048)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177609
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[119]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[120])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177610
	c = Fn22911(m, 83062048)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*int32)(unsafe.Add(a, _consts[121]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[122])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177612
	S = Fn25510(m, 83062048)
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
		W = *(*int32)(unsafe.Add(a, _consts[114]))
		X = *(*int32)(unsafe.Add(a, _consts[11]))
		Y = *(*int32)(unsafe.Add(a, _consts[12]))
		Z = base.I32_div_s(i-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(V)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = W
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[123])) = i
		aa = *(*int32)(unsafe.Add(a, _consts[116]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
		ab = *(*int32)(unsafe.Add(a, _consts[118]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
		ac = *(*int32)(unsafe.Add(a, _consts[120]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = ad
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12832(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, d, s, t, c, u, v, f, e, j, w, x, g int32
	var k, y, z, A, B, h, C, D, E, F, l, G, H, n, I, J int32
	var i, K, L, o, N, O, P int32
	_, _ = p, I
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95098
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	d = Fn22911(m, 82646704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95099
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95100
	c = Fn22911(m, 82569200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95101
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95103
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	e = 0
	j = f
c:
	w = Fn1709(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95105
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	k = Fn1702(m, g, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if z != 0 {
		goto e
	}
	n = 95112
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	I = Fn1586(m, c, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95103
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		e = e + 1
		j = i
		goto c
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
a:
	return 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L < 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn1573(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95114
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn12833(m, l0, d, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = P
	m.G0 = b + 32
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95107
	A = Fn1846(m, c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = Fn12539(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	D = Fn12539(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != D {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[118]))
	if h != F {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95109
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn1573(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95110
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn12833(m, l0, d, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = 95111
	goto f
}
func Fn12887(m *base.Module) {
	a := m.M
	var j, k, b, l, e, n, o, c, p, d, q, f, r, s, g, h int32
	var i, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	_, _ = j, v
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182656
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, _consts[124]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = e | 1
	Fn12887(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182657
	o = *(*int32)(unsafe.Add(a, _consts[125]))
	c = Fn5116(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182658
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn5127(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182659
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = Fn5133(m, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = *(*int32)(unsafe.Add(a, _consts[125]))
	g = 0
	h = -1
	i = Fn5102(m, s, g, f, g, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182661
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn5103(m, c, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182662
	w = *(*int32)(unsafe.Add(a, _consts[127]))
	x = Fn15447(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182663
	z = *(*int32)(unsafe.Add(a, _consts[129]))
	A = Fn15447(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182664
	C = *(*int32)(unsafe.Add(a, _consts[131]))
	D = Fn15447(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182665
	F = *(*int32)(unsafe.Add(a, _consts[133]))
	G = Fn15447(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182666
	I = *(*int32)(unsafe.Add(a, _consts[135]))
	J = Fn15447(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182667
	L = *(*int32)(unsafe.Add(a, _consts[137]))
	N = Fn15447(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182668
	P = *(*int32)(unsafe.Add(a, _consts[139]))
	Q = Fn15447(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182669
	S = *(*int32)(unsafe.Add(a, _consts[141]))
	T = Fn15447(m, S)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		*(*int32)(unsafe.Add(a, _consts[142])) = T
		V = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = V
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13335(m *base.Module) {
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162113
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn22911(m, 83096592)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[102]))
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[143])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162115
	e = Fn22911(m, 83096592)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162116
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[144]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[145])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162117
	f = Fn22911(m, 83096592)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[146]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = base.I32_div_s(f-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[147])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162119
	g = Fn22911(m, 83096592)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[148]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[149])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162121
	c = Fn22911(m, 83096592)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162122
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*int32)(unsafe.Add(a, _consts[150]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[151])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162123
	S = Fn25510(m, 83096592)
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
		W = *(*int32)(unsafe.Add(a, _consts[143]))
		X = *(*int32)(unsafe.Add(a, _consts[11]))
		Y = *(*int32)(unsafe.Add(a, _consts[12]))
		Z = base.I32_div_s(i-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(V)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = W
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[152])) = i
		aa = *(*int32)(unsafe.Add(a, _consts[145]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
		ab = *(*int32)(unsafe.Add(a, _consts[147]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
		ac = *(*int32)(unsafe.Add(a, _consts[149]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = ad
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13417(m *base.Module) {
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 154580
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn22911(m, 83100448)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154581
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[153]))
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[154])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 154582
	e = Fn22911(m, 83100448)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[156])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 154584
	f = Fn22911(m, 83100448)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154585
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = *(*int32)(unsafe.Add(a, _consts[157]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = base.I32_div_s(f-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[158])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 154586
	g = Fn22911(m, 83100448)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154587
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	G = *(*int32)(unsafe.Add(a, _consts[159]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = base.I32_div_s(g-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[160])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 154588
	c = Fn22911(m, 83100448)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154589
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	N = *(*int32)(unsafe.Add(a, _consts[161]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[162])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 154590
	S = Fn25510(m, 83100448)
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
		W = *(*int32)(unsafe.Add(a, _consts[154]))
		X = *(*int32)(unsafe.Add(a, _consts[11]))
		Y = *(*int32)(unsafe.Add(a, _consts[12]))
		Z = base.I32_div_s(i-Y, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(X+Z))) = uint8(V)
		h = (i + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(h))) = W
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		*(*int32)(unsafe.Add(a, _consts[163])) = i
		aa = *(*int32)(unsafe.Add(a, _consts[156]))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
		ab = *(*int32)(unsafe.Add(a, _consts[158]))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
		ac = *(*int32)(unsafe.Add(a, _consts[160]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = ad
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn13706(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, s, b, t, e, f, g, u, h, i, v, j, w, x, c, y int32
	var z, d, A, B, C int32
	var l, n, D, o, E, F, p, G float64
	var q, r int64
	k = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 771839982829570
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == k {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179710
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	g = Fn19133(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179711
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179713
	l = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	i = Fn19133(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179714
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179715
	n = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179716
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 92449
	c = Fn22911(m, 83117432)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	o = base.F64_mul(D, base.F64_add(n, n))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(l, l)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179719
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	F = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 92449
	d = Fn22911(m, 83117432)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	p = float64(6)
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(F, p)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(o, p)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 179720
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	G = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = G
	m.G0 = b + 48
	return d
a:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn14207(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, i, j, k, l, n, o, p, q, r, c, v, w int32
	var x, y, z, g, A, B, C, D, h, E, F, G, H, I, J, K int32
	var L, N int32
	var d, e, f float64
	_, _, _, _ = x, B, F, H
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == s {
		goto c
	}
	k = base.I32_trunc_sat_f64_s(d)
d:
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_lt(base.F64_abs(e), float64(2.147483648e+09)) == 0 {
		goto e
	}
	o = base.I32_trunc_sat_f64_s(e)
f:
	f = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_lt(base.F64_abs(f), float64(2.147483648e+09)) == 0 {
		goto g
	}
	r = base.I32_trunc_sat_f64_s(f)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 184362
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184363
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184364
	x = Fn1626(m, c, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184365
	z = *(*int32)(unsafe.Add(a, _consts[164]))
	g = Fn1572(m, c, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184367
	B = Fn1626(m, g, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184368
	D = *(*int32)(unsafe.Add(a, _consts[165]))
	h = Fn1572(m, g, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184370
	F = Fn1626(m, h, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184371
	H = Fn1586(m, h, 41)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = Fn1573(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = L
	m.G0 = b + 32
	return J
c:
	if base.F64_gt(d, float64(0)) != 0 {
		goto i
	}
	i = -2147483648
j:
	if base.F64_ne(d, d) != 0 {
		goto k
	}
	j = i
l:
	k = j
	goto d
i:
	i = 2147483647
	goto j
k:
	j = 0
	goto l
e:
	if base.F64_gt(e, float64(0)) != 0 {
		goto m
	}
	l = -2147483648
n:
	if base.F64_ne(e, e) != 0 {
		goto o
	}
	n = l
p:
	o = n
	goto f
m:
	l = 2147483647
	goto n
o:
	n = 0
	goto p
g:
	if base.F64_gt(f, float64(0)) != 0 {
		goto q
	}
	p = -2147483648
r:
	if base.F64_ne(f, f) != 0 {
		goto s
	}
	q = p
t:
	r = q
	goto h
q:
	p = 2147483647
	goto r
s:
	q = 0
	goto t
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
func Fn14413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, i, j, o, w, x, e, k, y, z, c, l, p int32
	var n, A, q, B, C, d, D, E, F, f, G, H, I, g, J, K int32
	var L, h, N, O, r, P, Q, s, R, S int32
	var T float64
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 108389
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if l1 == t {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j == 0 {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108390
	T = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108392
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if i == o {
		goto b
	}
	w = Fn12935(m, i, base.F32_demote_f64(T))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108394
	if e == 0 {
		goto b
	}
	y = Fn12877(m, e, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108395
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	n = Fn14244(m, l, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		d = c
		goto c
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108397
	if c == q {
		goto b
	}
	B = Fn12916(m, c, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if D == 0 {
		f = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108399
	if d == 0 {
		goto b
	}
	E = Fn12936(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = E
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if G == 0 {
		g = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108401
	if f == 0 {
		goto b
	}
	H = Fn12937(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = H
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	if J == 0 {
		h = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108403
	if g == 0 {
		goto b
	}
	K = Fn13363(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if N == 0 {
		s = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108405
	O = 0
	r = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if h == O {
		goto b
	}
	P = Fn12883(m, h, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = P
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = R
	m.G0 = b + 32
	return s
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
}
func Fn14723(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var n, v, b, w, d, x, y, z, o, A, B, h, C, i, p, D int32
	var q, E, j, k, F, r, G, f, H, I, J, K, g, L, N, O int32
	var P, Q, R, S int32
	var c, e, s, t, u, T, U, V, W, l float64
	n = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 565295005564930
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == n {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		goto h
	}
	if l1 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = y + z<<3
	A = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if A&-2 != 6042 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 131619
	B = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if B&-2 != 6042 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131620
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = l1
j:
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	c = Fn14755(m, l0, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131622
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	e = Fn14755(m, l0, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		t = c
		goto e
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	u = e
k:
	l = u
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = Q
	m.G0 = b + 32
	return l
g:
	Fn22930(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131629
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+136))
	W = m.T0[O].(func(*base.Module, int32) float64)(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = base.F64_add(V, W)
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131624
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	k = Fn14756(m, j, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131625
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if k < r {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G <= k {
		goto g
	}
	T = *(*float64)(unsafe.Add(a, uint32((d+19)&-8+k<<3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131627
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+152))
	U = m.T0[J].(func(*base.Module, int32) float64)(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = base.F64_sub(T, U)
	goto f
i:
	h = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 131620
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = h
	goto j
a:
	return float64(0)
e:
	u = t
	goto k
c:
	if base.F64_le(c, e) != 0 {
		goto l
	}
	s = e
m:
	t = s
	goto e
l:
	s = c
	goto m
}
func Fn15038(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, t, b, u, v, w, x, g, y, z, c, A, k, l, d, e int32
	var n, f, h, o, B, p, C, D, E, i, q, F, r, G, H, I int32
	var J, s, K, L, N, O, P, Q, R, S, T int32
	j = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 54316
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54317
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = Fn25510(m, 83172048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn22907(m, y, g<<1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g < 1 {
		goto d
	}
	k = 15
	l = -4
	d = 0
	e = (c + k) & l
	n = g
	f = (l2 + k) & l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54318
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54319
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54320
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if d == -2147483648 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B <= d {
		goto c
	}
	p = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54321
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 54322
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F <= d+1 {
		goto c
	}
	r = 4
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(e+r))) = q
	s = n + -1
	if s != 0 {
		d = d + 2
		e = e + 8
		n = s
		f = f + r
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 54323
	K = Fn3469(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = base.I32_div_s(l0-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = R
	m.G0 = b + 32
	return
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
a:
	return
}
func Fn15347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, B, b, l, n, o, h, p, q, r, C, D, E, F, s, t int32
	var c, d, g, e, i, G, H, I, J, K, u, L, v, N, O, P int32
	var w, x, y, j, z, A, Q, k, R, S, T, U int32
	var V, W int64
	_, _ = C, V
	f = 0
	B = m.G0
	b = B - 208
	m.G0 = b
	l = b + 188
	n = b + 192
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
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 44090
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	V = Fn15445(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	s = b + 8
	t = b + 4
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	c = b + 180
	d = l
	g = 0
	e = n
e:
	if g != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = 44092
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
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
a:
	P = int32(m.ExcTag)
	W = int64(m.ExcVals[0])
	m.ExcPending = 0
	if P == 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(K)+164))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if g != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	L = 0
	v = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = 44093
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	H = Fn5012(m, i, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[2])) = J
	m.G0 = b + 208
	return H
k:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, u, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	w = int32(W)
	m.G0 = b
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(w+x)))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	z = b + x
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if A == 0 {
		goto c
	}
	if z == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q == z {
		goto l
	}
	k = 0
m:
	if k != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+204))
		S = *(*int32)(unsafe.Add(a, uint32(b)+200))
		T = *(*int32)(unsafe.Add(a, uint32(b)+196))
		o = k
		h = T
		p = S
		q = y
		r = R
		goto d
	}
	Fn95(m, j, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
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
	k = A
	goto m
}
func Fn15575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, p, i, e, q, r, j, f, s, t, u, v, w, c int32
	var x, y, z, A, B, C, D, E, F, d, G, H, I, J, k, K int32
	var l, L, g, n, N, O, P, Q, R, S, T, U, V, W, X int32
	_, _ = q, O
	h = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 453557136392195
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == h {
		goto b
	}
	q = Fn3482(m, e, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105604
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == j {
		goto b
	}
	Fn3964(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 105605
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+224))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 105607
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105608
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+108))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105609
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+104))
	d = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105611
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-1559) < 2 {
		l = d
		goto e
	}
	k = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
e:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105612
	n = Fn1744(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105614
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if g == 0 {
		goto b
	}
	O = Fn3472(m, g, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 105608
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+108))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto d
	}
c:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = W
	m.G0 = b + 32
	return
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
	return
}
func Fn15604(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, i, r, s, f, c, t, d, u, v, w, x, j int32
	var y, z, g, k, A, e, B, l, C, D, E, F, G, h, H, I int32
	var J, K, L, N, O, P, Q, R int32
	var n int64
	_, _, _ = o, H, L
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 57651346014212
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	i = *(*int32)(unsafe.Add(a, _consts[168]))
	if i&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = i | 1
	Fn15448(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13425
	s = 0
	f = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == s {
		goto b
	}
	c = Fn5061(m, f, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 13426
	d = Fn22911(m, 82590736)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13427
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13428
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	v = Fn1709(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 13429
	Fn1571(m, d, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13430
	if c == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13431
	y = Fn5018(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13432
	g = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	k = Fn5021(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13434
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if g == 0 {
		goto b
	}
	e = Fn3383(m, g, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13436
	if e == l {
		h = 0
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-1) < 2 {
		h = e
		goto c
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = F
c:
	H = Fn5008(m, c, d, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13431
	J = Fn5018(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13437
	L = Fn5016(m, c, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13438
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = Fn1573(m, d)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[2])) = Q
		m.G0 = b + 32
		return O
	}
a:
	return 0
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
}
func Fn15732(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, e, p, q, r, g, s, t, u, c, v, w int32
	var x, y, z, A, B, d, C, D, E, F, G, H, f, I, J, K int32
	var L, h, N, O, P, Q, R, S, T, U, V, i, W, X, Y, Z int32
	var aa, ab int32
	var j int64
	_, _ = k, Z
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 31877247270916
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn8986(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7423
	e = Fn22911(m, 83204240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7424
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	q = Fn25522(m, 83204240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = Fn1569(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7425
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7426
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	w = Fn15630(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7427
	C = Fn15626(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7428
	f = Fn22911(m, 83202184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7429
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	J = *(*int32)(unsafe.Add(a, _consts[104]))
	K = *(*int32)(unsafe.Add(a, _consts[171]))
	Fn15624(m, f, 1, J, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 0
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = *(*int32)(unsafe.Add(a, _consts[12]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7430
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Q = Fn15631(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	V = base.I32_div_s(c-U, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(T+V))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7431
	i = Fn15228(m, g, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7432
	Fn9043(m, e, 1, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7434
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	if l1 != 0 {
		goto b
	}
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
b:
	Z = Fn3413(m, l1, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = ab
	m.G0 = b + 32
	return
}
func Fn15751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, n, b, o, p, q, r, s, t, c, u, d, v, e, w, i int32
	var g, x, y, z, A, B, f, C, D, j, E, k, F, G, H, I int32
	var J, K, L, N, O, l, P int32
	_ = G
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75155
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == h {
		c = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if r&-2 == 1456 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75156
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75157
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	u = *(*int32)(unsafe.Add(a, _consts[172]))
	d = Fn15667(m, l3, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75158
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75159
	e = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if w != 0 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75160
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75161
	g = Fn2179(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75163
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[173]))
	z = Fn1714(m, g, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+76))
	f = B
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75165
	C = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if C&1 != 0 {
		goto f
	}
	Fn19322(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75167
	if d == 0 {
		goto b
	}
	j = Fn2190(m, d, 57600, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75168
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn3469(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75170
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if f == 0 {
		goto b
	}
	G = Fn3482(m, f, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75171
	I = Fn8460(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = I
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = P
	m.G0 = b + 32
	return l
a:
	return 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 75164
	L = *(*int32)(unsafe.Add(a, _consts[175]))
	N = Fn8458(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = N
	goto g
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
}
func Fn15778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, n, b, o, k, p, q, r, l, s, t, u, g, v, c, h int32
	var w, d, x, y, z, A, B, C, e, i, D, f, E, F, G, H int32
	var I, J, K int32
	var L, N, O, P float64
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 528856503025668
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == j {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 123135
	p = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if p&1 != 0 {
		goto c
	}
	Fn12398(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123136
	r = 0
	l = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l1 == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123137
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+192))
	g = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 123138
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = Fn22911(m, 83101624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123139
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123140
	N = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13485(m, h, L, N)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123142
	if c == 0 {
		goto b
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+128))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, c, g, y, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123143
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	i = Fn22911(m, 83101624)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123144
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123145
	P = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13485(m, i, O, P)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123147
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+128))
	m.T0[H].(func(*base.Module, int32, int32, int32, int32))(m, e, g, 1, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = J
	m.G0 = b + 32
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
func Fn15946(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, s, b, t, g, c, u, v, w, h, x, i, n, j, y, e int32
	var z, A, B, C, D, k, E, F, f, G, o, H, p, q, I, J int32
	var d, r, K, L, N, O, P, Q, R, S, T, U, V int32
	l = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 556146725224450
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == l {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129489
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129490
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v < w {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 129491
	h = Fn22911(m, 82587408)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129493
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	n = 0
	j = Fn15759(m, i, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129494
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129496
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		k = n
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-1) < 2 {
		k = e
		goto c
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = C
c:
	Fn1605(m, h, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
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
a:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 129502
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+104))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = U
	m.G0 = b + 32
	return S
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129498
	f = Fn3478(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(o+H<<3)+16))
	if uint32(p+-6209) < 4294967068 {
		goto g
	}
	if 191 < uint32(p+-5995) {
		d = f
		r = o
		goto h
	}
g:
	q = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	d = q
	r = J
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 129501
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(r+K<<3)+100))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn16048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, z, d, k, f, c, g, A, l, n int32
	var B, h, o, C, i, D, p, q, E, e, F, G, H, I, J, j int32
	var K, L int32
	var r int64
	var s float64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if l3 != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122959
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122960
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	w = Fn5915(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
e:
	k = 0
	if d == k {
		j = k
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122963
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122964
	c = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = Fn16054(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122965
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122967
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if g == 0 {
		goto b
	}
	n = Fn17976(m, g, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122969
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	o = Fn5530(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122970
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	i = Fn12457(m, o, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122971
	p = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	q = Fn17700(m, c, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122973
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if i == 0 {
		goto b
	}
	e = Fn12499(m, i, n, q, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122974
	G = Fn13752(m, e, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		j = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122975
	s = float64(1)
	I = Fn13745(m, e, s, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = I
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = K
	m.G0 = b + 32
	return j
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122961
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 122962
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	y = Fn5916(m, l2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		d = y
		goto e
	}
a:
	return 0
}
func Fn16105(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var Z, aa, b, ab, c, p, q, r, s, t, u, f, ac, v, ad, w int32
	var x, g, y, z, A, B, h, ae, C, af, D, E, i, F, G, H int32
	var I, j, ag, J, K, ah, L, N, k, O, P, Q, R, l, ai, aj int32
	var S, T, n, U, V, W, X, d, ak, al int32
	var Y, am, an, ao, o, e, ap, aq, ar, as float64
	Z = 0
	aa = m.G0
	b = aa - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if l1 == Z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 188499
	if c == 0 {
		goto c
	}
	p = 16
	q = 188501
	r = 8
e:
	Y = *(*float64)(unsafe.Add(a, uint32(c+r)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	am = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	an = *(*float64)(unsafe.Add(a, uint32(c+p)))
	if l1 != 0 {
		goto f
	}
	s = 16
g:
	ao = *(*float64)(unsafe.Add(a, uint32(l0+s)))
	o = base.F64_sub(am, base.F64_mul(base.F64_sub(l2, an), ao))
	if l1 != 0 {
		goto h
	}
	t = 24
i:
	e = *(*float64)(unsafe.Add(a, uint32(l0+t)))
	if base.F64_gt(e, float64(0)) != 0 {
		goto j
	}
	if base.F64_lt(e, float64(0)) != 0 {
		goto k
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	if base.F64_lt(o, float64(0)) == u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 188503
	f = Fn22907(m, 82492040, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -4503599627370496
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 9218868437227405312
	v = b + 32
	ad = m.G0
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(ad-16)+12)) = v
	if w < 1 {
		goto m
	}
	x = v
	g = (f + 19) & -8
	y = w
n:
	z = (x + 7) & -8
	ap = *(*float64)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(g))) = ap
	A = 8
	B = y + -1
	if B != 0 {
		x = z + A
		g = g + A
		y = B
		goto n
	}
m:
	d = f
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[2])) = ak
	m.G0 = b + 96
	return d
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 188500
	if c == 0 {
		goto c
	}
	p = 8
	q = 188502
	r = 16
	goto e
f:
	s = 24
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 188506
	l = Fn22907(m, 82492040, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(Y, base.F64_div(o, e))
	*(*int64)(unsafe.Add(a, uint32(b))) = -4503599627370496
	aj = m.G0
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(aj-16)+12)) = b
	if S < 1 {
		goto o
	}
	T = b
	n = (l + 19) & -8
	U = S
p:
	V = (T + 7) & -8
	as = *(*float64)(unsafe.Add(a, uint32(V)))
	*(*float64)(unsafe.Add(a, uint32(n))) = as
	W = 8
	X = U + -1
	if X != 0 {
		T = V + W
		n = n + W
		U = X
		goto p
	}
o:
	d = l
	goto b
h:
	t = 16
	goto i
k:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 188505
	j = Fn22907(m, 82492040, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9218868437227405312
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_add(Y, base.F64_div(o, e))
	J = 16
	K = b + J
	ah = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(ah-J)+12)) = K
	if L < 1 {
		goto q
	}
	N = K
	k = (j + 19) & -8
	O = L
r:
	P = (N + 7) & -8
	ar = *(*float64)(unsafe.Add(a, uint32(P)))
	*(*float64)(unsafe.Add(a, uint32(k))) = ar
	Q = 8
	R = O + -1
	if R != 0 {
		N = P + Q
		k = k + Q
		O = R
		goto r
	}
q:
	d = j
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 188504
	h = Fn22907(m, 82492040, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 9218868437227405312
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -4503599627370496
	C = b + 48
	af = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(af-16)+12)) = C
	if D < 1 {
		goto s
	}
	E = C
	i = (h + 19) & -8
	F = D
t:
	G = (E + 7) & -8
	aq = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(i))) = aq
	H = 8
	I = F + -1
	if I != 0 {
		E = G + H
		i = i + H
		F = I
		goto t
	}
s:
	d = h
	goto b
a:
	return 0
}
func Fn16143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, b, C, k, c, D, i, l, j, q, r, E, F, G, H int32
	var I, J, K, L, s, N, O int32
	var P, Q, R, S, T, U, t, d, e, V, u, n, o, v, f, w float64
	var x, g, y, z, h, p float64
	A = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 808738046869507
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == A {
		goto a
	}
	c = Fn13536(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188300
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188302
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if i == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = *(*float64)(unsafe.Add(a, uint32(i)+24))
	Q = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188304
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(j)+32))
	S = *(*float64)(unsafe.Add(a, uint32(j)+16))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if l == q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188305
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188306
	if c == 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	r = 16
	t = T
h:
	d = float64(-0.3333333333333333)
	e = float64(0.3333333333333333)
	V = *(*float64)(unsafe.Add(a, uint32(c+r)))
	u = float64(0.5)
	n = base.F64_mul(base.F64_sub(R, S), u)
	o = base.F64_mul(base.F64_sub(P, Q), u)
	if l != 0 {
		goto i
	}
	v = o
j:
	f = base.F64_div(base.F64_sub(t, V), v)
	if base.F64_ne(e, e) != 0 {
		x = e
		goto e
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	g = f
k:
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
	if base.F64_ne(g, float64(0)) != 0 {
		goto d
	}
	h = g
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, _consts[179]))
	if E == F {
		goto m
	}
	p = float64(1)
n:
	if l == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188309
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = Fn13603(m, c, base.F64_mul(p, base.F64_mul(o, base.F64_convert_i32_s(G))), base.F64_mul(n, h))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	s = H
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = N
	m.G0 = b + 32
	return s
a:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188307
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188308
	if c == 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	r = 8
	t = U
	goto h
i:
	v = n
	goto j
e:
	g = x
	goto k
c:
	if base.F64_le(e, f) != 0 {
		goto q
	}
	w = f
r:
	x = w
	goto e
q:
	w = e
	goto r
f:
	h = z
	goto l
d:
	if base.F64_ge(d, g) != 0 {
		goto s
	}
	y = g
t:
	z = y
	goto f
s:
	y = d
	goto t
m:
	p = base.F64_sqrt(base.F64_sub(float64(1), base.F64_mul(h, h)))
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188310
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = Fn13603(m, c, base.F64_mul(o, h), base.F64_mul(p, base.F64_mul(n, base.F64_convert_i32_s(J))))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	s = K
	goto p
}
func Fn16456(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, j, q, r, g, c, s, d, t, u, e, v, w int32
	var x, y, f, z, A, B, h, C, D, E, F, G, H, I, i, J int32
	var k, K, L int32
	var l int64
	_, _, _ = n, D, F
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 541324793085956
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	j = *(*int32)(unsafe.Add(a, _consts[180]))
	if j&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = j | 1
	Fn16457(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126039
	r = 0
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == r {
		goto b
	}
	c = Fn5061(m, g, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126040
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn22911(m, 82646704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126041
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126042
	e = Fn22911(m, 82646704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126043
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn3419(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 126044
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126045
	x = Fn5018(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126047
	f = Fn5021(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126048
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126049
	A = Fn1702(m, f, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 9 < uint32(A+-48) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126050
	h = Fn21101(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
	k = 0
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = K
	m.G0 = b + 32
	return k
a:
	return 0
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126046
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn22911(m, 83242328)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	k = i
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 126045
	H = Fn5018(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126054
	if e == 0 {
		goto b
	}
	F = Fn3413(m, e, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126052
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if d == 0 {
		goto b
	}
	D = Fn3413(m, d, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, f, t, u, v, c, w, x, y, g, z, A, B int32
	var d, C, k, l, D, e, E, F, G, h, H, i, I, n, J, K int32
	var L, N, O, o, P, Q, R, S, j, T, U int32
	var p int64
	_, _ = t, K
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 645623778902021
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == q {
		goto b
	}
	t = Fn3413(m, f, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 150322
	if l1 == 0 {
		goto b
	}
	v = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, _consts[182]))
	if c == w {
		j = v
		goto c
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[183]))
	if c == y {
		j = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150323
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	g = Fn22911(m, 83442056)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150324
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	A = Fn25510(m, 82575928)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = Fn22907(m, A, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150325
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150326
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = Fn5742(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	e = Fn22911(m, 82569200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150328
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	Fn1584(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150329
	G = *(*int32)(unsafe.Add(a, _consts[184]))
	h = Fn1572(m, e, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150331
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150333
	if i == n {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[185]))
	K = Fn1572(m, i, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	N = Fn1573(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	R = base.I32_div_s(d-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 150335
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	Fn21184(m, g, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = g
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = T
	m.G0 = b + 48
	return j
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
}
func Fn17264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, b, l, f, n, d, o, p, q, r, c, s, t, u, v int32
	var w, x, y, z, A, e, B, h, C, D, E, F, G, g, H, I int32
	var J, K, L, N, O, P, i, Q, R, S int32
	_ = H
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150767
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l2 == j {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150768
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150769
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = Fn16992(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150771
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+224))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150772
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150773
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150774
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	e = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	h = 0
	if e == h {
		g = h
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-6227) {
		g = e
		goto e
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150777
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l0 == 0 {
		goto b
	}
	H = Fn3472(m, l0, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 150773
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+108))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = R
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150778
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	Fn17265(m, l0, l1, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 150779
	i = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn17265(m, l0, l1, i)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto d
	}
a:
	return
}
func Fn17328(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, t, b, u, d, n, e, v, o, p, w, q, r, x, c, y int32
	var z, f, A, B, g, C, h, D, E, i, F, j, G, s, H, k int32
	var I, J, K, L, N, O, P int32
	var Q float64
	_ = J
	l = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 585373977673732
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136295
	if e == 0 {
		goto b
	}
	Q = Fn15477(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136296
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = Fn17329(m, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136297
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = Fn17329(m, q)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136298
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	c = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136299
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136300
	f = Fn1572(m, c, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136302
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[186]))
	g = Fn1572(m, f, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136304
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1982(m, g, Q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136306
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[187]))
	i = Fn1572(m, h, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = Fn1572(m, i, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136310
	if j == s {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[188]))
	k = Fn1572(m, j, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 136312
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == 0 {
		goto b
	}
	J = Fn1572(m, k, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 136313
	L = Fn1573(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	m.G0 = b + 32
	return L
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
	return 0
}
func Fn17382(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, f, g, u, k, v, c, w, l, d, x, e, y int32
	var h, z, i, A, B, C, n, o, D, p, E, j, F, G, H, I int32
	var q int64
	var J, K, L, N float64
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 643179942510597
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == r {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	J = Fn15477(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149755
	k = Fn12062(m, J)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149757
	if l1 == 0 {
		goto b
	}
	c = Fn16962(m, l1, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149759
	if c == l {
		goto b
	}
	d = Fn13004(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149760
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn17271(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149761
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149762
	h = Fn16958(m, e, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149763
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	i = Fn17267(m, l0, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149765
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == 0 {
		goto b
	}
	K = Fn15477(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149766
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	L = Fn17266(m, l0, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149767
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if h == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149768
	N = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = Fn16970(m, L, N)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149769
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = Fn12063(m, K)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149771
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	j = Fn16962(m, c, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149772
	Fn16971(m, e, j, o, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = H
	m.G0 = b + 48
	return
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
	return
}
func Fn17453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, y, e, z, A, f, B, g, o, p, C, h, i, c int32
	var D, E, d, F, G, j, H, I, J, q, k, r, s, K, L, t int32
	var N, u, l, v, O, P, Q, R int32
	var n int64
	_ = w
	w = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 649841436786694
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	e = Fn12482(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151305
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[189]))
	f = Fn12492(m, e, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151306
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151308
	o = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if f == 0 {
		goto b
	}
	p = Fn12490(m, f, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151309
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151310
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151311
	D = Fn25510(m, 83283184)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = Fn22907(m, D, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	J = base.I32_div_s(d-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(j)
	q = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == j {
		t = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151312
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	s = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	K = Fn18009(m, k, s, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = K
c:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	N = 0
	u = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151313
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l == N {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151315
	v = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	if i == 0 {
		goto b
	}
	O = Fn18014(m, i, d, u, 0, v, p)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = Q
		m.G0 = b + 48
		return O
	}
a:
	return 0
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
}
func Fn17663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, f, q, d, r, s, g, t, u, v, w, x, y int32
	var c, z, A, B, C, D, h, E, F, G, H, I, e, J, i, K int32
	var L, j, N, O, P, Q, k, R, S, T, l, U, V int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 125200
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	f = *(*int32)(unsafe.Add(a, _consts[192]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[192])) = f | 1
	Fn17665(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125201
	d = Fn22911(m, 82646704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125202
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3419(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 125203
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125204
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[193]))
	x = Fn2174(m, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125205
	c = Fn22911(m, 82679816)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125206
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	A = *(*int32)(unsafe.Add(a, _consts[194]))
	Fn4241(m, c, l1, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 125207
	C = Fn4244(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125208
	H = Fn4243(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		j = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125209
	e = Fn4244(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125211
	if e == i {
		goto b
	}
	K = Fn2179(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = K
e:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = base.I32_div_s(l0-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	l = j
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = U
	m.G0 = b + 32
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
d:
	k = 0
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	T = base.I32_div_s(l0-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	l = k
	goto f
}
func Fn17891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, b, j, k, l, f, g, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, e, I, c int32
	var J, K, L, N, O, P, Q, R, S int32
	var d, T, U float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177308
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	if k&1 != 0 {
		goto c
	}
	Fn12095(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177309
	f = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = float64(4)
	g = Fn17821(m, d, d, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177310
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn17501(m, l0, l1, l1, f, g, l3, l2, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177311
	p = Fn17491(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177312
	v = Fn17367(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177313
	B = Fn17493(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	G = base.I32_div_s(l0-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177314
	T = Fn17492(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177316
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	U = Fn17892(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177317
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177318
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = Fn12494(m, l2, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177320
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+100))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(base.B2i32(O == Q))
		R = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = R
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
func Fn18113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, x, b, y, z, g, o, d, A, B, C, h, D, i, E, p int32
	var F, G, q, r, c, H, I, J, s, e, K, t, u, j, v, k int32
	var l, L, N, O, w, f, P, Q int32
	n = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if l0 == n {
		f = n
		goto b
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[197]))
	if g == z {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71221
	s = g
f:
	e = Fn5063(m, s, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71222
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u < 1 {
		f = t
		goto b
	}
	j = (e + 15) & -4
	v = u
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71223
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71225
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto c
	}
	l = Fn2179(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71227
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto c
	}
	N = Fn1736(m, l, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	w = v + -1
	if w == 0 {
		f = t
		goto b
	}
	j = j + 4
	v = w
	goto g
c:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = P
	m.G0 = b + 32
	return f
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 71212
	o = 0
	d = Fn5107(m, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71213
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn5109(m, d, 44, 45)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71214
	Fn5109(m, d, 59, 60)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71215
	h = Fn5120(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71216
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn5127(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71217
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = Fn5133(m, h, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71218
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	q = 0
	r = -1
	c = Fn5102(m, G, q, p, q, r, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71219
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn5103(m, h, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, _consts[197])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 71221
	if c == J {
		goto c
	}
	s = c
	goto f
a:
	return 0
d:
	f = 1
	goto b
	goto d
}
func Fn18131(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, d, j, k, r, l, s, e, t, u, c, n, v int32
	var w, f, x, y, z, g, A, B, C, D, E, h, F, G, H, I int32
	var J, i, K, L int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 351169411022849
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == o {
		goto b
	}
	j = d
f:
	k = Fn21045(m, j, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = k + -9
	if 23 < uint32(l) {
		goto d
	}
	if int32(1)<<(uint(l)%32)&8388627 == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81781
	Fn18140(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81763
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		j = i
		goto f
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
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = L
	m.G0 = b + 32
	return
d:
	if k != 47 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81765
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	t = Fn21045(m, e, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if t != 47 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81767
	if c == 0 {
		goto b
	}
	n = c
h:
	v = Fn21045(m, n, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81769
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	x = Fn21045(m, f, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 10 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81770
	Fn18140(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81767
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		n = g
		goto h
	}
	goto b
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81772
	if c == 0 {
		goto b
	}
	A = Fn21045(m, c, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 42 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81773
	Fn18140(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81774
	Fn18140(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81775
	Fn18297(m, l0, 42, 47)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81777
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	F = Fn21045(m, h, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 39 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81778
	Fn18140(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81779
	Fn18140(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81780
	Fn18297(m, l0, 39, 47)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18253(m *base.Module) int32 {
	a := m.M
	var e, f, c, g, h, i, d, j, k, l, n, o, p, b, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U int32
	_ = e
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 186045098360832
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = Fn25510(m, 83300312)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = Fn22907(m, h, 30)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[198]))
		n = *(*int32)(unsafe.Add(a, _consts[11]))
		o = *(*int32)(unsafe.Add(a, _consts[12]))
		p = base.I32_div_s(d-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(k)
		b = (d + 15) & -4
		*(*int32)(unsafe.Add(a, uint32(b))) = l
		q = *(*int32)(unsafe.Add(a, _consts[199]))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
		r = *(*int32)(unsafe.Add(a, _consts[200]))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
		s = *(*int32)(unsafe.Add(a, _consts[201]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		t = *(*int32)(unsafe.Add(a, _consts[202]))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
		u = *(*int32)(unsafe.Add(a, _consts[203]))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
		v = *(*int32)(unsafe.Add(a, _consts[190]))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
		w = *(*int32)(unsafe.Add(a, _consts[204]))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
		x = *(*int32)(unsafe.Add(a, _consts[205]))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
		y = *(*int32)(unsafe.Add(a, _consts[206]))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
		z = *(*int32)(unsafe.Add(a, _consts[207]))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
		A = *(*int32)(unsafe.Add(a, _consts[208]))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
		B = *(*int32)(unsafe.Add(a, _consts[209]))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
		C = *(*int32)(unsafe.Add(a, _consts[210]))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
		D = *(*int32)(unsafe.Add(a, _consts[211]))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
		E = *(*int32)(unsafe.Add(a, _consts[212]))
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
		F = *(*int32)(unsafe.Add(a, _consts[213]))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
		G = *(*int32)(unsafe.Add(a, _consts[214]))
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
		H = *(*int32)(unsafe.Add(a, _consts[215]))
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
		I = *(*int32)(unsafe.Add(a, _consts[216]))
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
		J = *(*int32)(unsafe.Add(a, _consts[217]))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
		K = *(*int32)(unsafe.Add(a, _consts[218]))
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
		L = *(*int32)(unsafe.Add(a, _consts[219]))
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
		N = *(*int32)(unsafe.Add(a, _consts[220]))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
		O = *(*int32)(unsafe.Add(a, _consts[221]))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
		P = *(*int32)(unsafe.Add(a, _consts[222]))
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
		Q = *(*int32)(unsafe.Add(a, _consts[223]))
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
		R = *(*int32)(unsafe.Add(a, _consts[224]))
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
		S = *(*int32)(unsafe.Add(a, _consts[225]))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
		T = *(*int32)(unsafe.Add(a, _consts[226]))
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
		U = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, _consts[2])) = U
		m.G0 = c + 16
		return d
	}
a:
	return 0
}
func Fn18799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, c, q, h, r, s, t, u, d, v, e, w, f int32
	var x, y, z, g, A, i, B, C, D, E, F, G int32
	var j int64
	var H, k, I, J, l float64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 815829037875204
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	H = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	c = Fn22911(m, 83117432)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189951
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	k = float64(18)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = float64(140)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_add(base.F64_add(base.F64_div(base.F64_mul(H, float64(-180)), float64(3.141592653589793)), float64(90)), float64(-70))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189952
	h = Fn12180(m, float64(1.5))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189953
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189954
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+192))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189955
	e = Fn22911(m, 83039216)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189956
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189957
	J = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = float64(-9)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_add(J, l)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(I, l)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189959
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+192))
	g = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 189961
	if g == i {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+120))
	m.T0[D].(func(*base.Module, int32, int32))(m, g, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[2])) = F
		m.G0 = b + 32
		return
	}
a:
	return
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
}
func Fn18898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, u, c, v, d, w, e, x, f, y, i, z, A int32
	var B, g, C, j, D, E, F, h, k, G, H, I int32
	var l int64
	var n, o, p, q float64
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 744270587756549
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173290
	n = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	c = Fn22911(m, 83102656)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173291
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = base.F64_mul(o, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = float64(0)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173292
	d = Fn22911(m, 83102656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173293
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	q = base.F64_mul(n, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = float64(0)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173294
	e = Fn22911(m, 83102656)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173296
	f = Fn22911(m, 83102656)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173297
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = o
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173298
	i = Fn22911(m, 83119808)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173299
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	A = Fn25510(m, 83102656)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = Fn22907(m, A, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	F = base.I32_div_s(g-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(j)
	h = (g + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173300
	k = Fn3469(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173301
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn13870(m, i, k)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = I
		m.G0 = b + 48
		return i
	}
a:
	return 0
}
func Fn19017(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, n, b, o, c, p, d, q, e, r, f, s, g, t, h, u int32
	var v, w, i, x, k, y, z int32
	var A, B, C, D, E, F, l, G float64
	j = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162381
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l0 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162382
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = Fn13591(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162383
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162384
	A = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn13592(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162385
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if base.F64_eq(A, B) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162386
	e = Fn13591(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162387
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162388
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = Fn13592(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162389
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(C, D) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162390
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = Fn13591(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162391
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	E = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162392
	if l1 == 0 {
		goto b
	}
	k = 8
	l = E
e:
	G = *(*float64)(unsafe.Add(a, uint32(l1+k)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 32
	return base.F64_abs(base.F64_sub(l, G))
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
a:
	return float64(0)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162396
	i = Fn13591(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162397
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162398
	if l1 == 0 {
		goto b
	}
	k = 16
	l = F
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 162393
	h = Fn22911(m, 82573472)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162394
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1610(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 162395
	Fn22925(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, r, b, s, d, e, t, f, k, u, v, l, w, n, x, o int32
	var y, z, A, c, B, C, D, g, E, h, F, p, G, H, I, q int32
	var J, i, K, L, N, O int32
	_ = H
	j = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 88785
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88786
	if l2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88787
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	f = (l2 + 15) & -4
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	u = Fn23917(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88789
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w <= l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88790
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn19562(m, e, d, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88791
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y <= o {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = A
	m.G0 = b + 32
	return z
e:
	Fn22925(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88792
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	c = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88793
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn1584(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88794
	D = *(*int32)(unsafe.Add(a, _consts[227]))
	g = Fn1572(m, c, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88796
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88798
	if h == p {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[228]))
	H = Fn1572(m, h, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88799
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	q = Fn1573(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88800
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	i = Fn23465(m, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 88802
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i != 0 {
		goto e
	}
	goto b
a:
	return 0
}
func Fn19687(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, b, q, c, r, e, s, t, u, v, w, x, f, y, z int32
	var g, A, d, B, h, C, D, i, E, j, F, k, G, l, H, I int32
	var J, K, L, N int32
	var n int64
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 49469433315333
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	c = Fn22911(m, 83356840)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11519
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11520
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	e = Fn19197(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11521
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn19363(m, c, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11522
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn19379(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11523
	v = *(*int32)(unsafe.Add(a, _consts[229]))
	Fn19382(m, c, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11524
	Fn19379(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11525
	f = Fn19376(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11526
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn19379(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11527
	g = Fn19367(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11528
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	d = Fn22911(m, 83347544)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11529
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	h = Fn19365(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11530
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	Fn19194(m, d, g, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11531
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	i = Fn19682(m, l0, l1, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11532
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = Fn19912(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	G = 0
	l = *(*int32)(unsafe.Add(a, _consts[230]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 11533
	if l1 == G {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 11534
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+144))
	m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32))(m, l1, f, j, l, k)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = L
		m.G0 = b + 48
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
func Fn19782(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, r, i, s, t, u, f, d, v, w, x int32
	var y, c, z, A, B, C, D, E, F, G, H, e, I, j, J, K int32
	var L, N, O, g, h, P, Q, R, S, T, U, k, V, W, X int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177702
	q = Fn22911(m, 83364688)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177704
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == i {
		goto b
	}
	d = Fn3920(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177706
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+224))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177707
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177708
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
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177709
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+104))
	e = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177710
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	j = 0
	if e == j {
		g = j
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+16))
	if uint32(L+-1) < 2 {
		g = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177712
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	Fn19496(m, h, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177708
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177713
	k = Fn22911(m, 83385480)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l0
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = W
	m.G0 = b + 32
	return k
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
func Fn20766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, s, b, t, u, k, v, w, l, x, y, n, z, c, A, B int32
	var C, d, D, e, E, o, F, f, G, g, H, p, I, h, J, i int32
	var K, q, L, N, O, P, Q, R int32
	var r int64
	_ = L
	j = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 333697484062725
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	u = *(*int32)(unsafe.Add(a, _consts[231]))
	k = Fn15667(m, l2, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77697
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	l = Fn15667(m, l2, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77698
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	y = *(*int32)(unsafe.Add(a, _consts[232]))
	n = Fn15667(m, l2, y, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77699
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77700
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1584(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77701
	C = *(*int32)(unsafe.Add(a, _consts[233]))
	d = Fn1572(m, c, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77703
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto b
	}
	e = Fn1572(m, d, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77705
	if e == o {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[234]))
	f = Fn1572(m, e, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77707
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77709
	if g == p {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[235]))
	h = Fn1572(m, g, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77711
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77713
	if i == q {
		goto b
	}
	L = Fn1586(m, i, 39)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77714
	O = Fn1573(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = Q
	m.G0 = b + 48
	return O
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
}
func Fn21110(m *base.Module) {
	a := m.M
	var l, n, b, o, c, p, e, q, f, g, d, h, i, j, k, r int32
	var s float64
	_ = l
	l = 0
	n = m.G0
	b = n - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 125344325566464
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o
	c = Fn22907(m, 82492040, 23)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b+176))) = 4936209963552724370
	*(*int64)(unsafe.Add(a, uint32(b+168))) = 4921056587992461136
	*(*int64)(unsafe.Add(a, uint32(b+160))) = 4906019910204099648
	*(*int64)(unsafe.Add(a, uint32(b+152))) = 4891288408196988160
	*(*int64)(unsafe.Add(a, uint32(b+144))) = 4876203697187506176
	*(*int64)(unsafe.Add(a, uint32(b+136))) = 4861130398305394688
	*(*int64)(unsafe.Add(a, uint32(b+128))) = 4846369599423283200
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 4831355200913801216
	*(*int64)(unsafe.Add(a, uint32(b+112))) = 4816244402031689728
	*(*int64)(unsafe.Add(a, uint32(b+104))) = 4801453603149578240
	*(*int64)(unsafe.Add(a, uint32(b+96))) = 4786511204640096256
	*(*int64)(unsafe.Add(a, uint32(b+88))) = 4771362005757984768
	*(*int64)(unsafe.Add(a, uint32(b+80))) = 4756540486875873280
	*(*int64)(unsafe.Add(a, uint32(b+72))) = 4741671816366391296
	*(*int64)(unsafe.Add(a, uint32(b+64))) = 4726483295884279808
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 4711630319722168320
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 4696837146684686336
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 4681608360884174848
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 4666723172467343360
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4652007308841189376
	e = 16
	*(*int64)(unsafe.Add(a, uint32(b+e))) = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b))) = 4607182418800017408
	q = m.G0
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(q-e)+12)) = b
	if f < 1 {
	} else {
		g = b
		d = (c + 19) & -8
		h = f
		for {
			i = (g + 7) & -8
			s = *(*float64)(unsafe.Add(a, uint32(i)))
			*(*float64)(unsafe.Add(a, uint32(d))) = s
			j = 8
			k = h + -1
			if k != 0 {
				g = i + j
				d = d + j
				h = k
				continue
			}
			break
			break
		}
	}
	*(*int32)(unsafe.Add(a, _consts[236])) = c
	r = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 208
	return
}
func Fn21371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, l, n, d, o, p, q, c, r, s, t, u, v int32
	var w, e, x, y, f, z, A, g, B, h, C, D, E, F int32
	_, _ = p, z
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 42459
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = Fn21369(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42460
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42461
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = Fn3624(m, d, o+-1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42462
	c = Fn22911(m, 83448696)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[237]))
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42464
	e = Fn21368(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42466
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	Fn21348(m, e, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42468
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	z = Fn3413(m, f, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 42469
	g = Fn21368(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42470
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn21355(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42472
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if g == 0 {
		goto b
	}
	Fn21349(m, g, l1, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = E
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
func Fn21586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, g, o, c, p, h, d, e, f, i, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, j, K, L, N, O, P int32
	_, _, _, _, _, _, _, _, _ = k, r, u, x, A, D, G, I, L
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 93997
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	g = *(*int32)(unsafe.Add(a, _consts[238]))
	if g&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[238])) = g | 1
	Fn21585(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93998
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 93999
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn21517(m, l1, 40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94000
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < 1 {
		goto f
	}
	d = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0+d+12))))
	f = e & 255
	switch f + -8 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto d
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	if uint32(f+-40) < 2 {
		goto m
	}
	if f != 92 {
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94007
	i = Fn21517(m, c, 92)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94009
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	r = Fn21517(m, i, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	j = d + 1
	if h != j {
		d = j
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94011
	K = *(*int32)(unsafe.Add(a, _consts[239]))
	L = Fn21519(m, c, K)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = O
		m.G0 = b + 32
		return
	}
a:
	return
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94010
	I = Fn21517(m, c, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94006
	F = *(*int32)(unsafe.Add(a, _consts[240]))
	G = Fn21519(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94005
	C = *(*int32)(unsafe.Add(a, _consts[241]))
	D = Fn21519(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94004
	z = *(*int32)(unsafe.Add(a, _consts[242]))
	A = Fn21519(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94003
	w = *(*int32)(unsafe.Add(a, _consts[243]))
	x = Fn21519(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 94002
	t = *(*int32)(unsafe.Add(a, _consts[244]))
	u = Fn21519(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, p, b, q, r, s, j, c, t, u, k, l, v, w, x, y int32
	var e, n, f, g, z, d, o, h, A, B int32
	var C, D, E, F, G float32
	i = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 909248871530498
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 898726201655296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	Fn21872(m, l0, i, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[2])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211702
	if l1 == s {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211703
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 212058
	c = Fn22911(m, 83472240)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(u)
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211704
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == l {
		goto a
	}
	C = *(*float32)(unsafe.Add(a, uint32(e)+24))
	*(*float32)(unsafe.Add(a, uint32(l0)+60)) = C
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211705
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 910790764789761
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == n {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = f
	D = *(*float32)(unsafe.Add(a, uint32(g)+8))
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211706
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == z {
		goto a
	}
	E = *(*float32)(unsafe.Add(a, uint32(d)+12))
	*(*float32)(unsafe.Add(a, uint32(l0)+24)) = E
	F = *(*float32)(unsafe.Add(a, uint32(d)+16))
	*(*float32)(unsafe.Add(a, uint32(l0)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 211707
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 910795059757057
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == o {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = A
	G = *(*float32)(unsafe.Add(a, uint32(h)+20))
	*(*float32)(unsafe.Add(a, uint32(l0)+64)) = G
	m.G0 = b + 48
	return
b:
	return
a:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, e, u, i, v, w, j, x, y, f, z int32
	var g, A, k, B, C, l, D, E, c, F, G, h, H, I, n, J int32
	var K, L, N, O int32
	var o int64
	var p float32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 894697522331652
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	d = Fn22911(m, 83472496)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208314
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208316
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if u&255 != 0 {
		goto c
	}
	i = 105
d:
	v = *(*int32)(unsafe.Add(a, _consts[245]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = Fn21894(m, e, i, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208317
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn21862(m, d, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208318
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 83472496)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208320
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if A&255 != 0 {
		goto e
	}
	k = 106
f:
	B = *(*int32)(unsafe.Add(a, _consts[245]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = Fn21894(m, g, k, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208321
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn21862(m, f, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208322
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 83472760)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208323
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21863(m, c, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208324
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	h = Fn22911(m, 83490080)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208325
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	p = float32(0)
	Fn22236(m, h, 0, float32(-0.065), p, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208326
	n = Fn22237(m, h, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208327
	Fn21864(m, c, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 208328
	Fn21864(m, c, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[2])) = N
		m.G0 = b + 32
		return c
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
c:
	i = 73
	goto d
e:
	k = 74
	goto f
}
func Fn22381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, g, v, w, d, h, i, x, e, y, z, j, f int32
	var A, B, k, C, l, D, n, E, o, c, F, G, H, p, I, J int32
	var K, q, L, N, O int32
	var r int64
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 849359847555076
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	g = *(*int32)(unsafe.Add(a, _consts[246]))
	if g&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[246])) = g | 1
	Fn22516(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197758
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197759
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= 1 {
		goto c
	}
	d = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197760
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn2052(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197761
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83485552)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197762
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z <= 2 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197763
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	f = Fn22911(m, 83494752)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B <= 3 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197765
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn22520(m, f, l0, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197766
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn22216(m, e, i, j, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 197767
	if l0 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197768
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Fn22531(m, l0, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197771
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == o {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if H&-2 == 7972 {
		q = c
		goto d
	}
	p = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p != 0 {
		q = p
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
	Fn21884(m, q, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	m.G0 = b + 32
	return N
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
func Fn22382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, t, e, g, h, u, v, w, i, x, c int32
	var y, z, A, j, B, C, D, k, d, E, F, G, l, H, I, J int32
	var n, K, L, N int32
	var O, o float32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197772
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	f = *(*int32)(unsafe.Add(a, _consts[246]))
	if f&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[246])) = f | 1
	Fn22516(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197773
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197774
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= 1 {
		goto c
	}
	e = (l1 + 15) & -4
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197775
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn2052(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v <= 2 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != 0 {
		goto f
	}
	o = float32(1)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197779
	c = Fn22911(m, 83485296)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197780
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	z = int32(*(*uint8)(unsafe.Add(a, _consts[247])))
	if z&1 != 0 {
		goto h
	}
	Fn22139(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197781
	j = *(*int32)(unsafe.Add(a, _consts[248]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	B = *(*int32)(unsafe.Add(a, _consts[249]))
	Fn22216(m, c, h, B, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float32)(unsafe.Add(a, uint32(c)+52)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 197782
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197783
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	Fn22531(m, l0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197786
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == k {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if G&-2 == 7972 {
		n = d
		goto d
	}
	l = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto d
	}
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
	Fn21884(m, n, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = N
	m.G0 = b + 32
	return L
c:
	Fn22930(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197777
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 197778
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	O = Fn2029(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = O
	goto g
}
func Fn22406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, i, s, t, j, d, u, e, v, k, w, l, x int32
	var f, y, c, z, A, B, g, C, h, D, E, F, G, H, I, n int32
	var J, K, L, N int32
	var o int64
	_, _ = p, H
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 845069175226372
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = *(*int32)(unsafe.Add(a, _consts[246]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[246])) = i | 1
	Fn22516(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196759
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196760
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196761
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	d = Fn22553(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196763
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	e = Fn5061(m, d, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196765
	if e == k {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[250]))
	l = Fn5020(m, e, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196766
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	f = Fn22911(m, 83494752)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196767
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196769
	B = *(*int32)(unsafe.Add(a, _consts[251]))
	g = Fn1572(m, c, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196771
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196773
	if h != 0 {
		goto e
	}
b:
	Fn22909(m)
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
	G = *(*int32)(unsafe.Add(a, _consts[252]))
	H = Fn1572(m, h, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 196774
	n = Fn1573(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196775
	Fn22520(m, f, l0, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.G0 = b + 32
	return N
d:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, i, s, t, j, d, u, e, v, k, w, l, x int32
	var f, y, c, z, A, B, g, C, h, D, E, F, G, H, I, n int32
	var J, K, L, N int32
	var o int64
	_, _ = p, H
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 845146484637700
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = *(*int32)(unsafe.Add(a, _consts[246]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[246])) = i | 1
	Fn22516(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196777
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196778
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196779
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	d = Fn22553(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196781
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	e = Fn5061(m, d, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196783
	if e == k {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[250]))
	l = Fn5017(m, e, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196784
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	f = Fn22911(m, 83494752)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196785
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196786
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196787
	B = *(*int32)(unsafe.Add(a, _consts[253]))
	g = Fn1572(m, c, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196789
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196791
	if h != 0 {
		goto e
	}
b:
	Fn22909(m)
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
	G = *(*int32)(unsafe.Add(a, _consts[254]))
	H = Fn1572(m, h, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 196792
	n = Fn1573(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 196793
	Fn22520(m, f, l0, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.G0 = b + 32
	return N
d:
	Fn22930(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23691(m *base.Module, l0 int32) {
	a := m.M
	var q, r, b, s, h, i, c, t, u, v, e, w, n, x, y, z int32
	var A, B, d, j, C, D, k, l, f, E, F, G, H, o, I, p int32
	var J, g, K, L, N, O, P, Q, R, S int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 104633993265155
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24364
	i = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto a
	}
	c = Fn3477(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24365
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24366
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(u < v) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24367
	e = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24368
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	n = 0
	if e == n {
		d = n
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-1) < 2 {
		d = e
		goto c
	}
	A = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24370
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	C = Fn24652(m, j, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C&32 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24371
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24373
	l = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto a
	}
	f = Fn4067(m, l, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24375
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if H&-2 == 738 {
		p = f
		goto g
	}
	o = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	p = o
g:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24376
	if g == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if K <= J {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24377
	L = Fn24662(m, g, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24378
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn23682(m, l0, 14, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24366
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P < Q {
		goto f
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = R
	m.G0 = b + 32
	return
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
b:
	return
}
func Fn23866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, w, b, x, g, l, y, n, e, z, A, B, f, C, D, E int32
	var F, G, H, o, I, h, J, p, K, L, q, N, O, r, c, P int32
	var Q, R, S, T, U, V int32
	var d, i, s, j, t, u, v int64
	_, _, _ = D, G, N
	k = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 37515
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37516
	if l2 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37517
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	n = *(*int32)(unsafe.Add(a, _consts[255]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	e = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37518
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37519
	B = *(*int32)(unsafe.Add(a, _consts[256]))
	f = Fn1572(m, e, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37521
	D = Fn1626(m, f, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37522
	F = *(*int32)(unsafe.Add(a, _consts[257]))
	G = Fn1572(m, f, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37523
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = Fn1573(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37524
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	h = Fn24163(m, n, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37526
	if h == p {
		goto b
	}
	Fn22925(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37527
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37528
	L = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 83975200571393
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	if q == L {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 19553
	N = 0
	O = m.G0
	r = 16
	c = O - r
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 3264175144960
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	d = Fn25633(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[2])) = Q
	m.G0 = c + r
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[2])) = R
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 37530
	i = 1000
	s = base.I64_div_s(d, i)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37531
	j = 1000
	t = 0
	u = base.I64_rem_s(d, j)
	if u != t {
		goto d
	}
	v = t
e:
	S = Fn23761(m, g, s-base.I64_extend_i32_u(base.B2i32(i^d < 0)&base.B2i32(s*i != d)), ((j^d)>>63&v+u)*1000)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[2])) = U
		m.G0 = b + 48
		return S
	}
a:
	return 0
d:
	v = j
	goto e
}
func Fn24105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, h, s, i, t, c, e, u, v, w, x, y, z int32
	var A, j, d, B, C, f, D, E, F, G, H, I, J, k, l, K int32
	var g, L, N, O, P, n, Q, R, o, S, T int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37867
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	h = *(*int32)(unsafe.Add(a, _consts[258]))
	if h&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[258])) = h | 1
	Fn23996(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37868
	i = Fn24221(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 931 {
		goto d
	}
	c = l1
e:
	if 1 <= c {
		goto f
	}
	j = 1
g:
	d = l1 + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37873
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37874
	B = Fn1709(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d < B {
		goto i
	}
	k = 0
j:
	if (j|k)&1 != 0 {
		goto k
	}
	l = 32836
l:
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[259])))
	o = K
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = S
	m.G0 = b + 32
	return o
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37879
	g = Fn24294(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37880
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	N = int32(*(*uint8)(unsafe.Add(a, _consts[260])))
	if N&1 != 0 {
		goto n
	}
	Fn4157(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37882
	P = 0
	n = *(*int32)(unsafe.Add(a, _consts[261]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if g == P {
		goto b
	}
	Q = Fn2186(m, g, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = Q
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37872
	z = Fn24103(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = base.B2i32(z == 0)
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37869
	e = Fn24315(m, l0, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37870
	v = Fn24222(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37871
	x = Fn24104(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = c - v
		goto e
	}
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37878
	I = Fn24103(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = I
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37875
	f = Fn24221(m, l0, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37876
	E = Fn24222(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37877
	G = Fn24104(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = E + d
		goto h
	}
	goto p
k:
	l = 32840
	goto l
}
func Fn24160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, h, v, w, x, e, c, y, z, A, i int32
	var B, j, f, C, D, k, d, E, F, G, l, H, I, n, o, g int32
	var p, J, K, L, N, O, P, Q int32
	var R int64
	_, _ = L, O
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39598
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = int32(*(*uint8)(unsafe.Add(a, _consts[258])))
	if t&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39599
	h = 1
	v = *(*int32)(unsafe.Add(a, _consts[262]))
	Fn24093(m, l2, h, h, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39600
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x <= 0 {
		goto c
	}
	e = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39603
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if 4294967293 < uint32(A+-2533) {
		j = c
		goto e
	}
	i = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
e:
	f = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39604
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	R = int64(*(*int32)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39605
	Fn24161(m, R+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39606
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39607
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Fn23669(m, l1, 8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39608
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39610
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if 4294967293 < uint32(G+-2533) {
		n = k
		o = d
		goto f
	}
	l = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = I
	o = l
f:
	g = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39611
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if n <= 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39613
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if g != 0 {
		goto g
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
g:
	L = Fn3413(m, g, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = P
	Q = *(*int32)(unsafe.Add(a, _consts[263]))
	m.G0 = b + 32
	return Q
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
func Fn24580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, i, s, t, g, j, e, u, v, w, x, y, z int32
	var c, h, k, f, A, B, d, C, l, D, E, n, F, G, H, o int32
	var I, J, K, L int32
	var N int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40118
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	i = 1
	s = *(*int32)(unsafe.Add(a, _consts[264]))
	Fn24093(m, l2, i, i, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40119
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40120
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g <= 0 {
		goto c
	}
	j = (l2 + 15) & -4
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40121
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto f
	}
	c = 0
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40122
	if h <= 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40123
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	f = Fn24168(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40124
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40125
	if l1 == 0 {
		goto b
	}
	N = int64(*(*int32)(unsafe.Add(a, uint32(f)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40126
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	Fn23673(m, l1, N)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 40128
	d = Fn3477(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40129
	if d == l {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40130
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D < E {
		goto h
	}
	o = 89435044
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = I
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	m.G0 = b + 32
	return J
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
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
f:
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-2657) {
		c = e
		h = g
		goto d
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = x
	h = z
	goto d
e:
	o = 89435048
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40131
	n = Fn3478(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40132
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 40133
	G = Fn24467(m, c, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto g
	}
	goto e
	goto e
}
func Fn25410(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, B, C, D, Z, l, n, f, aY, E, b, F, aa, G, H, ab int32
	var I, ac, ad, r, ae, af, ag, ah, ai, aj, ak, al, J, s, aZ, am int32
	var a0, K, t, a1, a2, L, N, an, ao, ap, aq, ar, e, as, c, at int32
	var au, av, a3, g, h, a4, i, j, a5, O, u, aw, ax, P, a6, ay int32
	var o, p, k, a7, Q, d, R, az, S, T, aA, U, aB, aC, v, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, V, w, a8, aL, a9, W, q, ba, aM int32
	var aN, x, bb, bc, bd, be, bf, aO, aP, y, z int32
	var X, aQ, aR, aS, aT, Y, aU, aV, aW, aX int64
	_ = a5
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B < A {
		goto i
	}
	C = B
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C <= D {
		L = A
		N = B
		goto k
	}
	if D != 0 {
		goto l
	}
	Z = 8
m:
	l = Z
n:
	if l < C {
		l = l << 1
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l << 4
	if f != 0 {
		goto o
	}
	Fn88(m, n)
	a = m.M
	t = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = a2
	N = a1
k:
	if L < 1 {
		goto a
	}
	if N < 1 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	ao = 4
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = ap + L<<(uint(ao)%32)
	ar = ap
	e = an
p:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = ar
q:
	at = c + 8
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as <= au {
		goto r
	}
	av = c + 16
	if uint32(av) < uint32(aq) {
		c = av
		goto q
	}
a:
	return
i:
	C = A
	goto j
l:
	Z = D
	goto m
o:
	if n == 0 {
		aY = Fn83(m, f)
		a = m.M
		t = aY
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(n+-8)))
	E = base.I32_wrap_i64(X)
	b = int32(1) << (uint(E) % 32)
	F = int32(int64(b) + int64(f))
	aa = F + 4
	if uint32(aa) < uint32(F) {
		goto s
	}
	G = aa
t:
	if uint32(b) < uint32(G) {
		goto u
	}
	H = b
v:
	ab = n - b
	I = base.I32_wrap_i64(int64(uint64(X) >> 5))
	ac = int32(int64(b) + int64(I))
	ad = ac + 4
	if uint32(b) < uint32(ad) {
		goto w
	}
	r = b
x:
	if 32768 < uint32(r) {
		goto y
	}
	ae = base.I32_clz(H + -1)
	if ae == 0 {
		goto c
	}
	aQ = 1
	af = 32
	aR = 65535
	if base.I32_wrap_i64(aQ<<(uint(base.I64_extend_i32_u(af-base.I32_clz(r+-1))&aR)%64)) != base.I32_wrap_i64(aQ<<(uint(base.I64_extend_i32_u(af-ae)&aR)%64)) {
		goto c
	}
z:
	K = int32(int64(ab) + int64(b))
A:
	*(*int64)(unsafe.Add(a, uint32(K+-8))) = X&31 | base.I64_extend_i32_u(f)<<5
	t = K
	goto b
s:
	G = -1
	goto t
u:
	H = G
	goto v
c:
	ak = Fn84(m, F, E)
	a = m.M
	if ak == 0 {
		goto B
	}
	al = int32(int64(ak) + int64(b))
	if uint32(f) < uint32(I) {
		goto C
	}
	J = I
D:
	if J == 0 {
		goto E
	}
	s = 0
F:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+s))))
	*(*uint8)(unsafe.Add(a, uint32(al+s))) = uint8(aZ)
	am = s + 1
	if uint32(am) < uint32(J) {
		s = am
		goto F
	}
E:
	Fn86(m, ab, ac, E)
	a = m.M
	K = al
	goto A
y:
	aS = 1
	ag = 32
	ah = 65539
	ai = 16
	aj = -1
	aT = 65535
	if base.I32_wrap_i64(aS<<(uint(base.I64_extend_i32_u(ag-base.I32_clz(int32(uint32(r+ah)>>(uint(ai)%32))+aj))&aT)%64)) == base.I32_wrap_i64(aS<<(uint(base.I64_extend_i32_u(ag-base.I32_clz(int32(uint32(H+ah)>>(uint(ai)%32))+aj))&aT)%64)) {
		goto z
	}
	goto c
w:
	r = ad
	goto x
B:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[265])) = 48
	t = a0
	goto b
C:
	J = f
	goto D
r:
	if au != as {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = a3 + g
	a4 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i <= g {
		goto G
	}
	if h < i {
		goto f
	}
G:
	j = a4 + i
	if g <= i {
		goto g
	}
	if g <= j {
		goto g
	}
	y = c + 16
	z = e
h:
	if uint32(aq) <= uint32(y) {
		goto a
	}
	if uint32(z) < uint32(an+N<<(uint(ao)%32)) {
		ar = y
		e = z
		goto p
	}
	goto a
f:
	y = c
	z = e + 16
	goto h
g:
	a5 = base.B2i32(j < h)
	if j < h {
		goto H
	}
	O = h
I:
	if i < g {
		goto J
	}
	u = i
K:
	if O == u {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = aw + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P < ax {
		goto M
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = a6
	aN = aw
N:
	x = aM + aN<<4
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = O - u
	*(*int32)(unsafe.Add(a, uint32(x))) = u
	bb = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bb
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	be = base.I32_div_u_s(bc*bd, int32(255))
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bf + 1
L:
	if j < h {
		goto O
	}
	aO = 0
P:
	if j < h {
		goto Q
	}
	aP = 16
R:
	y = c + aO
	z = e + aP
	goto h
H:
	O = j
	goto I
J:
	u = g
	goto K
M:
	if P != 0 {
		goto S
	}
	ay = 8
T:
	o = ay
U:
	if o < ax {
		o = o << 1
		goto U
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = o << 4
	if k != 0 {
		goto V
	}
	Fn88(m, p)
	a = m.M
	q = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = q
	aN = ba
	goto N
S:
	ay = P
	goto T
V:
	if p == 0 {
		a7 = Fn83(m, k)
		a = m.M
		q = a7
		goto d
	}
	Y = *(*int64)(unsafe.Add(a, uint32(p+-8)))
	Q = base.I32_wrap_i64(Y)
	d = int32(1) << (uint(Q) % 32)
	R = int32(int64(d) + int64(k))
	az = R + 4
	if uint32(az) < uint32(R) {
		goto W
	}
	S = az
X:
	if uint32(d) < uint32(S) {
		goto Y
	}
	T = d
Z:
	aA = p - d
	U = base.I32_wrap_i64(int64(uint64(Y) >> 5))
	aB = int32(int64(d) + int64(U))
	aC = aB + 4
	if uint32(d) < uint32(aC) {
		goto aa
	}
	v = d
ab:
	if 32768 < uint32(v) {
		goto ac
	}
	aD = base.I32_clz(T + -1)
	if aD == 0 {
		goto e
	}
	aU = 1
	aE = 32
	aV = 65535
	if base.I32_wrap_i64(aU<<(uint(base.I64_extend_i32_u(aE-base.I32_clz(v+-1))&aV)%64)) != base.I32_wrap_i64(aU<<(uint(base.I64_extend_i32_u(aE-aD)&aV)%64)) {
		goto e
	}
ad:
	W = int32(int64(aA) + int64(d))
ae:
	*(*int64)(unsafe.Add(a, uint32(W+-8))) = Y&31 | base.I64_extend_i32_u(k)<<5
	q = W
	goto d
W:
	S = -1
	goto X
Y:
	T = S
	goto Z
e:
	aJ = Fn84(m, R, Q)
	a = m.M
	if aJ == 0 {
		goto af
	}
	aK = int32(int64(aJ) + int64(d))
	if uint32(k) < uint32(U) {
		goto ag
	}
	V = U
ah:
	if V == 0 {
		goto ai
	}
	w = 0
aj:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(p+w))))
	*(*uint8)(unsafe.Add(a, uint32(aK+w))) = uint8(a8)
	aL = w + 1
	if uint32(aL) < uint32(V) {
		w = aL
		goto aj
	}
ai:
	Fn86(m, aA, aB, Q)
	a = m.M
	W = aK
	goto ae
ac:
	aW = 1
	aF = 32
	aG = 65539
	aH = 16
	aI = -1
	aX = 65535
	if base.I32_wrap_i64(aW<<(uint(base.I64_extend_i32_u(aF-base.I32_clz(int32(uint32(v+aG)>>(uint(aH)%32))+aI))&aX)%64)) == base.I32_wrap_i64(aW<<(uint(base.I64_extend_i32_u(aF-base.I32_clz(int32(uint32(T+aG)>>(uint(aH)%32))+aI))&aX)%64)) {
		goto ad
	}
	goto e
aa:
	v = aC
	goto ab
af:
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[265])) = 48
	q = a9
	goto d
ag:
	V = k
	goto ah
O:
	aO = 16
	goto P
Q:
	aP = 0
	goto R
}
