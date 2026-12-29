package p128

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p127"
	"math"
	"unsafe"
)

func Fn220(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, h, i, c, p, j, q, r, s, t, u, v, f int32
	var w, x, y, d, z, A, B, e, C, D, E, F, g, G, H, I int32
	var k, J, K, L, N int32
	_, _ = D, H
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 < l {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h-i <= l1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55997
	if c == 0 {
		goto b
	}
	j = h + (l1 ^ -1)
e:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+104))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	m.G0 = b + 32
	return t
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 56000
	f = Fn22911(m, 82571680)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56002
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56003
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56004
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	e = Fn1572(m, d, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56006
	D = Fn1626(m, e, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56007
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	g = Fn1572(m, e, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56009
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	H = Fn1626(m, g, x-y)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56010
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn1573(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56011
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1605(m, f, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 56012
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55999
	if c == 0 {
		goto b
	}
	j = i + l1
	goto e
a:
	return 0
}
func Fn543(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, c, s, t, u, v, w, g, x, h, y int32
	var z, A, B, i, C, j, d, e, D, E, F, G, H, I, J, K int32
	var k, L, l, f, N, O, P int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112493
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if q&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112494
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112495
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch s {
	case 0:
		goto e
	case 1:
		goto f
	case 2, 3:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112501
	e = Fn22911(m, 82591976)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112502
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn1605(m, e, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112503
	Fn22925(m, e)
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
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	m.G0 = b + 32
	return O
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112505
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(J+H<<3)+16))
	if uint32(K+-5331) < 2 {
		l = l0
		goto h
	}
	k = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
h:
	f = l + 56
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112499
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(A+y<<3)+16))
	if uint32(B+-5335) < 2 {
		j = l0
		goto i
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
	j = i
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112500
	d = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	f = d + 24
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112497
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(v+t<<3)+16))
	if uint32(w+-5333) < 2 {
		h = l0
		goto j
	}
	g = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
j:
	f = h + 24
	goto c
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var p, q, b, r, s, t, f, c, l, d, e, u, g, v, w, h int32
	var x, y, i, n, o, z, A, B, C int32
	var j, D, k, E float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 114697
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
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
	j = float64(0)
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114699
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	l = 15
	d = (c + l) & -4
	e = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114700
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114701
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if v == 0 {
		k = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114702
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114703
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l2>>(uint(f<<3)%32)&l != x {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114704
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= e {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114705
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(i)+16))
	k = base.F64_add(j, D)
g:
	n = f + 1
	if n != 4 {
		j = k
		f = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114707
	o = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	E = Fn688(m, l1, o, float64(1), float64(0))
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = A
		m.G0 = b + 32
		return base.F64_mul(E, base.F64_mul(k, float64(10)))
	}
b:
	return float64(0)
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 114699
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = d + 4
	e = e + 1
	goto f
c:
	Fn22930(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, f, j, c, k, d, l, e, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 116619
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	if f&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = f | 1
	Fn820(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116620
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116621
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	c = Fn1247(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116622
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 82545344)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116623
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116624
	e = Fn22911(m, 82544248)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116625
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	switch l1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 116630
	p = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if p&1 != 0 {
		goto i
	}
	Fn25009(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116631
	F = *(*float64)(unsafe.Add(a, uint32(d)+16))
	r = Fn24976(m, F)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116632
	G = *(*float64)(unsafe.Add(a, uint32(d)+24))
	t = Fn24976(m, G)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116633
	v = Fn1225(m, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return v
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116629
	Fn1220(m, d, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116628
	if c == 0 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = D
	E = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = E
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116627
	if c == 0 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = B
	C = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_neg(C)
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 116626
	if c == 0 {
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = z
	A = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_neg(A)
	goto c
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, b, l, n, h, c, o, p, q, r, s, d, t, e, u int32
	var v, w, x, y, i, z, A, B, f, C, D, E, F, G, H, I int32
	var j, J, K, L, N, O int32
	_ = H
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120975
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l2 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120976
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n <= 0 {
		goto c
	}
	h = (l2 + 15) & -4
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120977
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto f
	}
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120978
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t <= 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if w&-2 == 738 {
		goto g
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120981
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if i&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = i | 1
	Fn820(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120982
	A = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if A&1 != 0 {
		goto i
	}
	Fn25031(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120983
	f = Fn24893(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120984
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if D == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120985
	E = Fn24885(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 120986
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = Fn24794(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 120987
	J = Fn2054(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return J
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
f:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-5333) < 2 {
		d = c
		goto d
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = r
		goto d
	}
a:
	return 0
}
func Fn1026(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, c, p, q, h, r, i, s, f, e, g int32
	var t, u, v, w, x, y, d, z, A, B, C, D, E, F, G, H int32
	var I, J, K int32
	var L float64
	_, _ = j, L
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 139666
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if n&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139667
	c = Fn22911(m, 82553744)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139668
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1349(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139669
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn24796(m, h, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139670
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn24796(m, i, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139672
	e = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = Fn22911(m, 82553480)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139673
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1343(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139674
	if e == 0 {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(e-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139675
	Fn24806(m, d, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139676
	Fn24808(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	if base.F64_gt(l2, base.F64_convert_i32_s(B)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139679
	C = Fn24976(m, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn24954(m, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139680
	Fn24969(m, d, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139681
	G = Fn922(m, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return G
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139677
	L = Fn1027(m, l2)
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
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1056(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var l, n, b, o, c, p, q, r, d, s, t, g, e, j, u, v int32
	var f, h, w, x, k, i, y, z, A, B, C int32
	var D, E, F, G, H, I float64
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 118603
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l0 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118604
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	c = Fn1454(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118605
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	q = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if q&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118606
	d = Fn22911(m, 82560744)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118607
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1451(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch l1 + -1 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 118618
	z = Fn1454(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return z
b:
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn1455(m, d, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118613
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118614
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118615
	G = *(*float64)(unsafe.Add(a, uint32(f)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(f)+24))
	I = *(*float64)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 118616
	w = Fn1049(m, G, l2, I, H)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 118617
	i = w
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118608
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118609
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 118610
	D = *(*float64)(unsafe.Add(a, uint32(g)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == j {
		goto b
	}
	E = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 118611
	F = *(*float64)(unsafe.Add(a, uint32(e)+24))
	u = Fn1049(m, D, F, E, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 118612
	i = u
	goto c
}
func Fn1273(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, b, v, w, x, y, c, z, e, g, A, B, d, C, l int32
	var n, f, h, i, D, o, E, F, G, H, I, p, q, J, K, L int32
	var N, j, O, P, Q, R, r, k, S, T, U int32
	var s int64
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 657817191055365
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153161
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l1 <= z {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l1 <= g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	A = Fn25510(m, 82547648)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = Fn22907(m, A, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g < 1 {
		j = d
		goto c
	}
	l = 15
	n = -4
	f = 0
	h = (d + l) & n
	i = (e + l) & n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153164
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D <= f {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153165
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E <= f {
		goto d
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = base.I32_div_s(d-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	p = 4
	q = f + 1
	if g != q {
		f = q
		h = h + p
		i = i + p
		goto i
	}
	j = d
c:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153169
	k = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l1
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 48
	return
a:
	return
d:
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 153168
	J = Fn25510(m, 82547648)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn22907(m, J, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = L
	goto c
}
func Fn1541(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, i, r, j, s, k, t, l, u, c, v, w, x int32
	var d, y, z, A, B, f, C, g, D, n, E, e, F, G, H, I int32
	var h, J, K, L, N, O, P, Q int32
	_, _, _ = z, G, K
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 521116971958276
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = Fn1583(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121333
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = Fn1583(m, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121334
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121335
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121336
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	d = Fn1572(m, c, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121337
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121338
	z = Fn1626(m, d, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121339
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	f = Fn1572(m, d, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121341
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121343
	if g == n {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[14]))
	e = Fn1572(m, g, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121344
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121345
	G = Fn1626(m, e, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121346
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	h = Fn1572(m, e, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 121348
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto b
	}
	K = Fn1572(m, h, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 121349
	N = Fn1573(m, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = P
		m.G0 = b + 32
		return N
	}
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
}
func Fn1793(m *base.Module, l0 int32) {
	a := m.M
	var l, r, b, s, e, d, f, t, u, v, c, n, g, h, i, w int32
	var x, o, y, p, z, q, j, A, B, k, C, D, E, F, G, H int32
	l = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 6373731467268
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == l {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1485
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d <= t {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1486
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	u = Fn22907(m, 82491784, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
d:
	if d < 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	n = 0
	g = n
	h = n
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1487
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1488
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if w <= h {
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32((i+13)&-2+g))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1489
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if c == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1490
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y <= h {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+g))) = uint16(x)
	p = h + 1
	if d != p {
		g = g + 2
		h = p
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 1491
	Fn1693(m, l0, c, 0, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1492
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == q {
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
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
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 1493
	k = Fn22911(m, 82571680)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1494
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn1605(m, k, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1495
	Fn22925(m, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, D, b, E, c, F, g, h, d, i, j, k, G, H, I, l int32
	var p, e, q, r, s, n, f, o, J, K, t, u, L, N, O int32
	var v, w, P, Q, x, y, z, A, R, B int64
	C = 0
	v = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 58228
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	c = Fn22907(m, 82492552, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if l3 < 1 {
		z = v
		e = C
		goto d
	}
	g = 15
	h = -4
	w = 0
	d = 0
	i = (c + g) & h
	j = (l2 + g) & h
	k = (l0 + g) & h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58229
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58230
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G <= d {
		goto a
	}
	P = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58231
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58232
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H <= d {
		goto a
	}
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58233
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I <= d {
		goto a
	}
	x = P - Q + w
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(x)
	l = 4
	y = x >> 32
	p = d + 1
	if l3 != p {
		w = y
		d = p
		i = i + l
		j = j + l
		k = k + l
		goto e
	}
	z = y
	e = l3
d:
	if l1 <= e {
		goto f
	}
	q = 15
	r = -4
	s = e << 2
	n = (l0+q)&r + s
	A = z
	f = e
	o = (c+q)&r + s
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58234
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58235
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J <= f {
		goto a
	}
	R = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 58236
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K <= f {
		goto a
	}
	B = A + R
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(B)
	t = 4
	u = f + 1
	if l1 != u {
		n = n + t
		A = B >> 32
		f = u
		o = o + t
		goto g
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return c
b:
	return 0
c:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22930(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, q, b, r, d, s, e, t, g, c, h, i, u, v, w, x int32
	var y, j, z, A, B, k, C, D, E, l, n, o, F, G, H, I int32
	var p, J, K, L, N int32
	var O int64
	_, _, _, _, _, _, _ = u, x, A, C, F, H, J
	f = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160517
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160518
	d = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	O = Fn3693(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160520
	if d == 0 {
		goto b
	}
	e = Fn3996(m, d, O)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = base.I32_div_s(e, int32(60000))
	if uint32(e+59999) < 119999 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if 59999 < e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160521
	if l2 == 0 {
		goto b
	}
	c = 0 - g
	h = 45
	i = 160522
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	u = Fn1586(m, l2, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160525
	w = base.I32_div_u_s(c, int32(600))
	x = Fn1626(m, l2, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160526
	j = base.I32_div_u_s(c, int32(60))
	z = base.I32_rem_u_s(j, int32(10))
	A = Fn1626(m, l2, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < 3 {
		l = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160527
	C = Fn1586(m, l2, 58)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = E
g:
	if l < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160528
	n = c - j*60
	o = base.I32_div_u_s(n&255, int32(10))
	F = Fn1626(m, l2, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160529
	H = Fn1626(m, l2, (n-o*10)&255)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160530
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if l2 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160531
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	J = Fn1586(m, l2, 90)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160523
	if l2 == 0 {
		goto b
	}
	c = g
	h = 43
	i = 160524
	goto f
}
func Fn2877(m *base.Module, l0 int64) int32 {
	a := m.M
	var z, A, b, B, j, k, C, l, D, E, f, F, G, g, n, o int32
	var H, I, J, h, K, p, L, q, N, O, P, Q int32
	var R, r, s, t, u, v, d, e, S, T, U, i, w, c, V, W int64
	var X, x, y int64
	_, _ = z, R
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54560
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	if k&j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = k | 1
	Fn2870(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54561
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	if l&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = l | 1
	Fn2850(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54563
	E = 0
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == E {
		goto b
	}
	R = Fn2871(m, f, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = l0 + 719468
	if -1 < r {
		v = 0
		d = r
		goto e
	}
	s = 146097
	t = base.I64_div_u_s(-719469-l0, s)
	u = -400
	v = t*u + u
	d = l0 + t*s + 865565
e:
	e = d*400 + 591
	S = base.I64_div_s(e, int64(-584388))
	T = base.I64_div_s(e, int64(14609700))
	U = base.I64_div_s(e, int64(-58438800))
	i = base.I64_div_s(e, int64(146097))
	w = S + d + T + U + i*-365
	if -1 < w {
		x = i
		y = w
		goto f
	}
	c = i + -1
	V = base.I64_div_s(c, int64(-4))
	W = base.I64_div_s(c, int64(100))
	X = base.I64_div_s(c, int64(-400))
	x = c
	y = V + d + c*-365 + W + X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54565
	G = 0
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == G {
		goto b
	}
	n = base.I32_wrap_i64(y)
	o = n*5 + 2
	H = base.I32_div_s(o, int32(1530))
	I = Fn2878(m, g, x+v+base.I64_extend_i32_s(H))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54566
	h = Fn22911(m, 82622720)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	p = base.I32_div_s(o, int32(153))
	L = base.I32_rem_s(p+2, int32(12))
	q = 1
	N = base.I32_div_s(p*306+5, int32(-10))
	Fn2874(m, h, I, L+q, n+N+q)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = P
		m.G0 = b + 32
		return h
	}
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
}
func Fn2939(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, b, y, i, z, A, B, C, j, k, D, l, E, F, d int32
	var G, H, e, I, n, o, J, f, K, L, N, O int32
	var P, c, g, p, q, h, r, s, t, Q, R, u, v int64
	_, _, _, _ = w, B, Q, R
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 52941
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = i | 1
	Fn2921(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52942
	A = *(*int32)(unsafe.Add(a, _consts[22]))
	B = Fn4162(m, l2, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52943
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52944
	P = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	c = l0 + P
	g = base.I64_extend_i32_s(int32(86400))
	p = base.I64_div_s(c, g)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52945
	q = 0
	h = base.I64_extend_i32_s(int32(86400))
	r = base.I64_rem_s(c, h)
	if r != q {
		goto d
	}
	s = q
e:
	j = base.I32_wrap_i64((c^h)>>63&s + r)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52946
	k = Fn2877(m, p-base.I64_extend_i32_u(base.B2i32(c^g < 0)&base.B2i32(p*g != c)))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52947
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	if l&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = l | 1
	Fn2850(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52949
	F = 0
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == F {
		goto b
	}
	t = base.I64_extend_i32_s(j)
	Q = Fn2871(m, d, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52951
	H = 0
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == H {
		goto b
	}
	R = Fn2871(m, e, base.I64_extend_i32_s(l1))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52952
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = base.I32_div_s(j, int32(3600))
	u = t - base.I64_extend_i32_u(n)*15461882265600>>32
	v = base.I64_div_s(u, int64(60))
	o = Fn2940(m, n, base.I32_wrap_i64(v), base.I32_wrap_i64(v*4294967236+u), l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52953
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	f = Fn22911(m, 82623760)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 52954
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2922(m, f, k, o)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 32
		return f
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
d:
	s = h
	goto e
}
func Fn3001(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, s, t, f, u, k, c, h, d, v, e int32
	var w, l, x, y, z, A, B, i, C, D, j, E, F, G, H, I int32
	var J, g, K, L, N, O, P, Q int32
	_ = O
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 55142
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = Fn22911(m, 82625312)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55143
	s = Fn25510(m, 82624016)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = Fn22907(m, s, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55144
	if f == 0 {
		goto c
	}
	k = 0
	c = f
	h = k
	d = k
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55145
	e = Fn22911(m, 82624016)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55147
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x <= d {
		goto b
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = base.I32_div_s(c-A, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(z+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4+h))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55144
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i != 0 {
		c = i
		h = h + 4
		d = d + 1
		goto d
	}
c:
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55148
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= 0 {
		goto b
	}
	j = (c + 15) & -4
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, _consts[27])) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55149
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F <= 12 {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(j)+48))
	*(*int32)(unsafe.Add(a, _consts[28])) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 55150
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I <= G {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, _consts[29])) = J
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 55151
	g = Fn22911(m, 82624016)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 999999999
	L = 59
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(L)
	N = 15127
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(N)
	O = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = g
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return
}
func Fn3205(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, i, e, r, s, t, j, u, v, w, f, k, x int32
	var d, y, z, A, g, B, c, C, l, D, E, F, G, H, I, J int32
	var K, L, N, h, O, n, P, Q, R, S, T, U int32
	_, _, _, _, _, _ = D, F, H, J, L, P
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 239521736163332
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	e = Fn1583(m, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j != 0 {
		f = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55769
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = Fn2054(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55770
	k = Fn1583(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55771
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	d = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55772
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55773
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	g = Fn1572(m, d, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55775
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	c = Fn1572(m, g, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55776
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55777
	D = Fn1586(m, c, 44)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55778
	F = Fn1626(m, c, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55779
	H = Fn1586(m, c, 44)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55780
	J = Fn1626(m, c, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55781
	L = Fn1586(m, c, 44)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55782
	h = Fn1572(m, c, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55784
	if h == n {
		goto b
	}
	P = Fn1586(m, h, 41)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 55785
	R = Fn1573(m, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = T
		m.G0 = b + 32
		return R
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
func Fn3266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, q, b, r, s, t, c, u, v, e, w, x, d, i, y, j int32
	var z, A, B, f, C, D, E, F, k, G, l, H, I, n, J, K int32
	var L, g, N, O, P, Q, o, R, p, S, T, U, V int32
	h = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56161
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l1 == h {
		e = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if base.B2i32(uint32(c+-1497) < 6794)&base.B2i32(uint32(c+-1509) < 4294967294)&(base.B2i32(uint32(c+-3969) < 4294964840)&base.B2i32(uint32(c+-4347) < 4294966920))&base.B2i32(uint32(c+-6365) < 4294965282)&(base.B2i32(uint32(c+-7025) < 4294966638)&base.B2i32(uint32(c+-8289) < 4294966034)) != 0 {
		e = l1
		goto c
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56162
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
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
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if base.B2i32(uint32(d+-1497) < 6794)&base.B2i32(uint32(d+-1509) < 4294967294)&(base.B2i32(uint32(d+-3969) < 4294964840)&base.B2i32(uint32(d+-4347) < 4294966920))&base.B2i32(uint32(d+-6365) < 4294965282)&(base.B2i32(uint32(d+-7025) < 4294966638)&base.B2i32(uint32(d+-8289) < 4294966034)) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	j = l2
f:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+116))
	f = m.T0[B].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56167
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-1) < 2 {
		l = f
		goto g
	}
	k = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
g:
	H = Fn1709(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56169
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if e == n {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+116))
	g = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56172
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if uint32(Q+-1) < 2 {
		p = g
		goto h
	}
	o = Fn25607(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = o
h:
	S = Fn1709(m, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return H - S
e:
	i = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = i
	goto f
}
func Fn3439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, w, j, x, y, z, k, A, B, l, e, C, n, c int32
	var o, D, E, F, G, H, I, J, K, L, p, f, N, O, q, g int32
	var P, Q, r, h, R, S, s, t, i, T, U, d, V, W int32
	_ = u
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if l1 == l0 {
		d = 1
		goto d
	}
	j = 0
	if l1 == j {
		d = j
		goto d
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = y + z<<3
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(A+-7789) < 4294967294 {
		d = x
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 192960
	B = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(B+-7789) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192961
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	c = l1
	o = l
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != D {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if E != F {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G != H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if I != J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if K != L {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192963
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	N = Fn2979(m, f, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192965
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	P = Fn3042(m, g, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192967
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto c
	}
	R = Fn3042(m, h, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192969
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == s {
		goto c
	}
	T = Fn3042(m, i, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		d = 1
		goto d
	}
a:
	d = 0
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 192961
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if e == 0 {
		goto c
	}
	c = e
	o = n
	goto f
b:
	return 0
}
func Fn3553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, f, n, o, p, g, q, r, s, h, t, u, c int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, d, J int32
	var K, L, N, O, P, Q, R, S, T, i, U, V, W, X, Y, Z int32
	var aa, e, ab int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l0 == l1 {
		goto c
	}
	f = 0
	if l1 == f {
		e = f
		goto b
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(g+-888) < 43)&base.B2i32(uint32(g+-927) < 4294967293) == 0 {
		e = n
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 7953
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(s+q<<3)+16))
	if base.B2i32(uint32(h+-888) < 43)&base.B2i32(uint32(h+-927) < 4294967293) != 0 {
		c = l1
		goto e
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7954
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+116))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7955
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7956
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+116))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if y != E {
		e = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7957
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+224))
	d = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 7958
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7959
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+108))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7960
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+104))
	i = m.T0[T].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7961
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<3)+128))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto f
	}
	e = Q
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = ab
	m.G0 = b + 32
	return e
c:
	e = 1
	goto b
a:
	return 0
d:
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
func Fn3892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, n, C, D, o, E, F, p, i, G, q, g, r int32
	var H, d, e, h, j, I, s, t, u, f, k, l, J, K, L, N int32
	var v, w, x, y, O, P, Q, R, S, T, c, U, V, W int32
	_ = z
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	n = 1
	if l1 == l0 {
		c = n
		goto a
	}
	if l1 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = C + D<<3
	E = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if E&-2 != 900 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9200
	F = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if F&-2 != 900 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9201
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	g = l1
	r = p
f:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if r != H {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == e {
		c = n
		goto a
	}
	h = 0
	if d == h {
		c = h
		goto a
	}
	if e == 0 {
		c = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != I {
		c = h
		goto a
	}
	s = 1
	if j < s {
		c = s
		goto a
	}
	t = 15
	u = -4
	f = 0
	k = (e + t) & u
	l = (d + t) & u
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9202
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J <= f {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9203
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L <= f {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if K != N {
		x = f
		goto i
	}
	v = 4
	w = f + 1
	if j != w {
		f = w
		k = k + v
		l = l + v
		goto h
	}
	x = -1
i:
	c = int32(uint32(x) >> 31)
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return c
d:
	Fn22930(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9206
	S = Fn3553(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = S
	goto a
e:
	i = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9201
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if i == 0 {
		goto j
	}
	g = i
	r = q
	goto f
b:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9204
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	O = Fn3589(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		c = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9205
	Q = Fn3589(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	c = base.B2i32(Q == 0)
	goto a
}
func Fn3895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, j, y, z, k, h, A, l, n, i, B int32
	var c, o, C, p, d, e, D, q, E, f, F, G, H, I, r, s int32
	var J, K, L, g, N, O, P int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == t {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = w + x<<3
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if y&-2 != 900 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9219
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if z&-2 != 900 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9220
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	n = k
	i = l1
h:
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if n != B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9221
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto d
	}
	o = 1
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C < o {
		g = o
		goto a
	}
	p = 0
	d = p
	e = p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9222
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= d {
		goto e
	}
	q = (c+15)&-4 + e
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9223
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9224
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if F <= d {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32((f+15)&-4+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H <= d {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if G|E != I {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9221
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = d + r
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J <= s {
		g = r
		goto a
	}
	d = s
	e = e + 4
	goto i
e:
	Fn22930(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return g
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9226
	K = Fn3481(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = K
	goto a
g:
	h = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9220
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if h == 0 {
		goto d
	}
	n = l
	i = h
	goto h
b:
	return 0
f:
	g = 0
	goto a
	goto f
}
func Fn3942(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, p, q, r, f, g, c, d, s, e, i, t, u int32
	var v, w, j, x, y, z, k, A, B, C, D, E, F, G, H, I int32
	var J, h, K, L, N, O, P int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56709
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	Fn3941(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56710
	q = Fn3940(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56711
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56712
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56713
	if d < 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= d {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56714
	if e == i {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	j = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return
a:
	return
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56715
	h = Fn22911(m, 82670264)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56716
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1610(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56717
	Fn22925(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
g:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(l0-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	goto f
}
func Fn3943(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, r, s, f, g, t, h, c, k, e, l, i, n, u int32
	var v, w, x, y, z, A, B, C, D, o, E, d, F, G, H, j int32
	var I, J, K, L, N int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56718
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	Fn3941(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56719
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56720
	c = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56721
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = (k + -1) & t
	if e < 0 {
		goto c
	}
	if k <= e {
		goto c
	}
	l = (c+15)&-4 + e<<2
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56722
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56723
	n = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= e {
		goto c
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l))) = n
f:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56724
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == o {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H + -1
	m.G0 = b + 32
	return
a:
	return
c:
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56725
	j = Fn22911(m, 82587408)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56727
	Fn22925(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(g-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	goto f
}
func Fn3997(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, z, b, n, o, p, d, A, B, q, i, r, g, e, f, C int32
	var D, E, F, s, G, c, j, H, I, J, K, L, N, O, P, Q int32
	var R, t, u, S, T, U, v, w, k, x, y, V, l, W, X int32
	var Y int64
	h = 0
	z = m.G0
	b = z - 208
	m.G0 = b
	n = -1
	o = h
	p = h
	d = h
f:
	if n == 1 {
		g = o
		e = p
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 180
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	i = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	r = b + 8
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	g = A
	e = b + 184
g:
	if g != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 15260
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	f = Fn1574(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 15261
	if f != 0 {
		goto j
	}
	c = 0
	j = d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 15262
	if c == 0 {
		u = j
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	Q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 208
	return c
k:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto k
a:
	U = int32(m.ExcTag)
	Y = int64(m.ExcVals[0])
	m.ExcPending = 0
	if U == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	Fn95(m, t, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = u
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
i:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(R)+164))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if g != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 15262
	u = d
	goto c
j:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967291 < uint32(F+-1749) {
		c = f
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	s = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = s
	j = s
	goto b
l:
	v = int32(Y)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 8
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y == 0 {
		goto e
	}
	if x == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == x {
		goto o
	}
	l = 0
p:
	if l != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(b)+204))
		n = l
		o = w
		p = e
		d = W
		goto f
	}
	Fn95(m, k, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l = y
	goto p
}
func Fn4027(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, p, q, r, f, g, c, d, s, e, i, t, u int32
	var v, w, j, x, y, z, k, A, B, C, D, E, F, G, H, I int32
	var J, h, K, L, N, O, P int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 58053
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	Fn4026(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58054
	q = Fn4025(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58055
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58056
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58057
	if d < 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= d {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58058
	if e == i {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	j = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return
a:
	return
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58059
	h = Fn22911(m, 82670264)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58060
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1610(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58061
	Fn22925(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(l0-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
g:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(l0-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	goto f
}
func Fn4028(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, r, s, f, g, t, h, c, k, e, l, i, n, u int32
	var v, w, x, y, z, A, B, C, D, o, E, d, F, G, H, j int32
	var I, J, K, L, N int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58062
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	Fn4026(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58063
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58064
	c = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58065
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = (k + -1) & t
	if e < 0 {
		goto c
	}
	if k <= e {
		goto c
	}
	l = (c+15)&-4 + e<<2
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58066
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58067
	n = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= e {
		goto c
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l))) = n
f:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58068
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == o {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H + -1
	m.G0 = b + 32
	return
a:
	return
c:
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58069
	j = Fn22911(m, 82587408)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58070
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1610(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58071
	Fn22925(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(g-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	goto f
}
func Fn4866(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, t, u, f, v, w, l, n, c, o, i, g, x, y int32
	var z, A, p, B, d, C, D, E, h, F, G, j, H, I, k, J int32
	var e, K, L, N, O, P, q, Q, R, S, T int32
	_ = H
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == r {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4099
	Fn4679(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if n < 1 {
		goto d
	}
	c = 0
e:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4101
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == o {
		goto b
	}
	g = Fn3618(m, i, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4103
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if uint32(A+-971) < 154 {
		d = g
		goto f
	}
	p = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	d = p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4104
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+140))
	h = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	e = d
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if K != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4109
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+100))
	m.T0[O].(func(*base.Module, int32))(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	q = c + 1
	if n != q {
		c = q
		goto e
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4110
	Fn4679(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return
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
g:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4106
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto b
	}
	H = Fn3624(m, j, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4108
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	Fn3622(m, k, c, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = h
	goto h
}
func Fn4881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, f, l, x, y, z, c, A, n, B, g, o, C int32
	var D, E, p, F, d, q, r, h, i, s, G, t, H, I, J, K int32
	var L, N, O, u, e, j, P, Q int32
	k = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14908
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if l3 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14910
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+136))
	c = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= c {
		goto e
	}
	j = -1
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return j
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn4880(m, l0, c, l, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14913
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	if n < 0 {
		goto f
	}
	o = n
g:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+184))
	p = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c, o, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14914
	if p < c {
		goto h
	}
	d = p
i:
	if d < 1 {
		goto j
	}
	q = d
k:
	r = -1
	h = q + r
	if h < l1 {
		e = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14915
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14917
	if i == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	t = 3
	H = *(*int32)(unsafe.Add(a, uint32(s+G<<(uint(t)%32))+100))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14918
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(s+I<<(uint(t)%32))+104))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l2, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = m.T0[H].(func(*base.Module, int32, int32) int32)(m, i, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		q = h
		goto k
	}
	e = h
d:
	if e < l1 {
		j = l1
		goto c
	}
	j = e + base.B2i32(e < d)
	goto c
a:
	return 0
f:
	o = l
	goto g
j:
	if d != 0 {
		goto l
	}
	u = 0
m:
	e = u
	goto d
h:
	d = c
	goto i
l:
	u = -1
	goto m
}
func Fn5015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, p, q, r, e, s, t, u, v, w int32
	var f, x, y, g, z, c, A, B, C, D, E, h, F, G, H, i int32
	var I, J, K, L int32
	_, _, _ = j, C, G
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l2 < l1 {
		goto b
	}
	if l2|l1 < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3541
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+100))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3543
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < l2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3545
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto c
	}
	Fn5005(m, f, 0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return l0
c:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3546
	g = Fn22911(m, 82571680)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3548
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3549
	C = Fn1626(m, c, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3550
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	h = Fn1572(m, c, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3552
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto c
	}
	G = Fn1626(m, h, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3553
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn1573(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3554
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1605(m, g, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3555
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, g)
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
}
func Fn5306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, h, o, p, q, r, s, t, d, u, v, w, x int32
	var y, e, z, A, f, B, C, g, D, E, i, F, c, G, H, I int32
	var J, K, j, L, N int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14928
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l3 == k {
		goto b
	}
	h = 32
	o = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if o <= l1 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14929
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14930
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+104))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
d:
	if l1 == 0 {
		e = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14931
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14932
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l2, l1+-1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if z != 0 {
		f = 0
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	f = A
f:
	if d == 32 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14933
	B = Fn5307(m, b, d, l1, f, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	g = 0
g:
	if e == 32 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14934
	D = Fn5307(m, b, e, l1+-1, f, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		i = g
		goto i
	}
h:
	i = g ^ 1
i:
	F = int32(*(*int8)(unsafe.Add(a, uint32(l0)+24)))
	if i != F {
		j = -1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14936
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+116))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = J
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return j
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
c:
	g = 1
	goto g
}
func Fn5381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, c, i, e, u, v, w, f, x, k, y int32
	var z, A, j, B, C, D, E, F, g, l, G, H, I, n, J, h int32
	var K, L, N, o, O, p, P, Q int32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95759
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	d = Fn22911(m, 82743368)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95760
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = i
f:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+108))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	p = 0
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return p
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
c:
	p = 1
	goto h
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+224))
	f = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == k {
		goto b
	}
	j = f
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95766
	if g == l {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+104))
	n = m.T0[I].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95767
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95769
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+100))
	o = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(o)
	if o&255 != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn5627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, C, b, l, n, o, i, p, q, r, D, E, F, s, e, G int32
	var H, I, t, u, c, d, h, f, J, K, L, N, O, P, Q, v int32
	var R, w, S, T, U, x, y, z, j, A, B, V, k, W, X, Y int32
	var Z int32
	var aa, ab int64
	_, _ = D, aa
	g = 0
	C = m.G0
	b = C - 208
	m.G0 = b
	l = b + 188
	n = b + 192
	o = -1
	i = g
	p = g
	q = g
	r = g
d:
	if o == 1 {
		c = i
		d = p
		h = q
		f = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 59177
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	F = m.G0
	s = 16
	e = F - s
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 3264175144960
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	aa = Fn25633(m)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = e + s
	I = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	t = b + 8
	u = b + 4
	if u == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	c = b + 180
	d = l
	h = 0
	f = n
e:
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 59178
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+100))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 208
	return N
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto h
b:
	goto i
a:
	U = int32(m.ExcTag)
	ab = int64(m.ExcVals[0])
	m.ExcPending = 0
	if U == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(Q)+164))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if h != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	R = 0
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = R
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = 59179
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	Fn22925(m, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	Fn95(m, v, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
j:
	x = int32(ab)
	m.G0 = b
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(x+y)))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	A = b + y
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if B == 0 {
		goto c
	}
	if A == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V == A {
		goto m
	}
	k = 0
n:
	if k != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(b)+204))
		X = *(*int32)(unsafe.Add(a, uint32(b)+200))
		Y = *(*int32)(unsafe.Add(a, uint32(b)+196))
		o = k
		i = Y
		p = X
		q = z
		r = W
		goto d
	}
	Fn95(m, j, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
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
	k = B
	goto n
}
func Fn6700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, s, b, t, e, u, v, w, x, f, y, z, A, B, j, C int32
	var D int32
	var c, g, n, o, h, E, F, G, H, d, i, p, q, k, I, J float64
	var r, K, L, N, O, P float64
	_ = z
	l = 0
	s = m.G0
	b = s - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190865
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if l1 == l {
		goto f
	}
	c = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	g = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_ne(c, c) != 0 {
		o = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto b
	}
	h = g
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190867
	E = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	F = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	G = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	H = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	d = base.F64_add(base.F64_sub(h, G), H)
	i = base.F64_add(F, base.F64_sub(h, E))
	if base.F64_ne(d, d) != 0 {
		q = d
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
	k = i
h:
	I = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	J = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	r = base.F64_add(I, J)
	K = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	if base.F64_eq(K, float64(2.2250738585072014e-308)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190869
	e = Fn22911(m, 82797704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190870
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	L = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	N = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	O = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 819660148703232
	Fn13485(m, e, k, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_add(O, N)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = L
	j = e
j:
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = h
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 64
	return j
f:
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = o
	goto g
b:
	if base.F64_ge(c, g) != 0 {
		goto k
	}
	n = g
l:
	o = n
	goto d
k:
	n = c
	goto l
e:
	k = q
	goto h
c:
	if base.F64_ge(d, i) != 0 {
		goto m
	}
	p = i
n:
	q = p
	goto e
m:
	p = d
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190871
	f = Fn22911(m, 82797704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190872
	P = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819591429226496
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 48
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 819660148703232
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	Fn13485(m, f, k, r)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4503599627370496
		*(*float64)(unsafe.Add(a, uint32(f)+32)) = P
		j = f
		goto j
	}
a:
	return 0
}
func Fn6908(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var l, n, b, o, g, p, h, q, e, r, s, i, f, t, u, v int32
	var w, j, x, y, z, k, A, B, C, D int32
	var E, F, c, d, G, H float64
	_ = u
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == l {
		c = l1
		d = l2
		goto d
	}
	E = *(*float64)(unsafe.Add(a, uint32(g)+16))
	F = *(*float64)(unsafe.Add(a, uint32(g)+8))
	c = base.F64_sub(l1, F)
	d = base.F64_sub(l2, E)
d:
	if base.F64_ne(c, c) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	if base.F64_ne(d, d) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193575
	p = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 831552913145857
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4
	if h == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193576
	e = Fn6909(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193577
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ne(G, c) != 0 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_eq(H, d) != 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193578
	Fn6910(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193579
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	f = Fn22911(m, 83102656)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193580
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193582
	if i == 0 {
		goto b
	}
	u = Fn3413(m, i, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 48
	return
b:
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193586
	k = Fn22911(m, 82573472)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193587
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn1610(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193588
	Fn22925(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193583
	j = Fn22911(m, 82573472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193584
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn1610(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 193585
	Fn22925(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn6951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, b, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, c, A, B, C, D, E, F, G, H, I, d, J, K, L int32
	var N, g, O, h, P, i, Q, R, S, e, T, U int32
	f = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182147
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182148
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+116))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182149
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+128))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		e = r
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182150
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+224))
	c = m.T0[z].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182151
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182152
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+108))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	e = 1
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 48
	return e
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
	e = R
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182153
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+104))
	d = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 182156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if 4294967293 < uint32(N+-7203) {
		h = d
		goto h
	}
	g = Fn25607(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = g
h:
	P = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 782311113097216
	if l0 == P {
		goto b
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S <= Q {
		goto f
	}
	goto d
	goto d
}
func Fn7968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, h, c, q, r, s, t, f, u, d, v int32
	var w, x, e, y, i, z, A, B, C, D, g, E, F, G, j, H int32
	var I, J, K, L int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99355
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if o&1 != 0 {
		goto e
	}
	Fn2562(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99356
	h = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = Fn16361(m, l1, 1, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99357
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	r = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if r&1 != 0 {
		goto f
	}
	Fn5656(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99358
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	f = Fn7969(m, l0, base.B2i32(l3 == t))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99360
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	d = Fn3477(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99361
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99362
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(w < x) == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99363
	e = Fn3478(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99364
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	i = 0
	if e == i {
		g = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-1) < 2 {
		g = e
		goto c
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99365
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99366
	Fn1794(m, c, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99362
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F < G {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99368
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
d:
	Fn1792(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	I = Fn7755(m)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 32
		return I
	}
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
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99368
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if c == j {
		goto b
	}
	goto d
	goto d
}
func Fn8085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, d, c, z, e, A, l, n, B, f int32
	var C, g, h, D, o, p, E, q, i, F, r, G, H, j, I, J int32
	var K, k, L, N int32
	var s int64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 710366115921924
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if w&1 != 0 {
		goto d
	}
	Fn18312(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165396
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == y {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165398
	if c == 0 {
		goto b
	}
	e = Fn17649(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165399
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165400
	n = Fn18001(m, d, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165402
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if e == 0 {
		goto b
	}
	f = Fn17680(m, e, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165404
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn17649(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165405
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = Fn18003(m, d, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165407
	if h == q {
		goto b
	}
	i = Fn17680(m, h, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		k = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165408
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	G = Fn17659(m, f, i, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = G
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return k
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165410
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	j = Fn17649(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165412
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	J = Fn17680(m, j, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = J
	goto c
}
func Fn8086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, d, c, z, e, A, l, n, B, f int32
	var C, g, h, D, o, p, E, q, i, F, r, G, H, j, I, J int32
	var K, k, L, N int32
	var s int64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 710520734744580
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if w&1 != 0 {
		goto d
	}
	Fn18312(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165432
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == y {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165434
	if c == 0 {
		goto b
	}
	e = Fn17649(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165435
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165436
	n = Fn18001(m, d, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165438
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if e == 0 {
		goto b
	}
	f = Fn17680(m, e, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165440
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn17649(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165441
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = Fn18003(m, d, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165443
	if h == q {
		goto b
	}
	i = Fn17680(m, h, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		k = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165444
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	G = Fn17659(m, f, i, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = G
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return k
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165446
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	j = Fn17649(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165448
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	J = Fn17680(m, j, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = J
	goto c
}
func Fn8088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, d, c, z, e, A, l, n, B, f int32
	var C, g, h, D, o, p, E, q, i, F, r, G, H, j, I, J int32
	var K, k, L, N int32
	var s int64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 710598044155908
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if w&1 != 0 {
		goto d
	}
	Fn18312(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165450
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == y {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165452
	if c == 0 {
		goto b
	}
	e = Fn17649(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165453
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165454
	n = Fn18001(m, d, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165456
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if e == 0 {
		goto b
	}
	f = Fn17680(m, e, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165458
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn17649(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165459
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = Fn18003(m, d, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165461
	if h == q {
		goto b
	}
	i = Fn17680(m, h, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		k = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165462
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	G = Fn17659(m, f, i, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = G
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return k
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165464
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	j = Fn17649(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165466
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	J = Fn17680(m, j, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = J
	goto c
}
func Fn8089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, y, d, c, z, e, A, l, n, B, f int32
	var C, g, h, D, o, p, E, q, i, F, r, G, H, j, I, J int32
	var K, k, L, N int32
	var s int64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 710443425333252
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if w&1 != 0 {
		goto d
	}
	Fn18312(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165414
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == y {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165416
	if c == 0 {
		goto b
	}
	e = Fn17649(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165417
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165418
	n = Fn18001(m, d, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165420
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if e == 0 {
		goto b
	}
	f = Fn17680(m, e, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165422
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn17649(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165423
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	p = Fn18003(m, d, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165425
	if h == q {
		goto b
	}
	i = Fn17680(m, h, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		k = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165426
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	G = Fn17659(m, f, i, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = G
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return k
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
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165428
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	j = Fn17649(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 165430
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto b
	}
	J = Fn17680(m, j, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = J
	goto c
}
func Fn8140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var p, q, b, r, g, s, t, u, v, c, w, h, x, y, z, A int32
	var d, B, f, C, i, D, j, E, k, F, G, H, e, I, l, J int32
	var K, L, N, O, P int32
	var n int64
	var o float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 786842303594500
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	g = Fn13622(m, l5, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183202
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183203
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+192))
	c = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 183204
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183205
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	h = Fn12321(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183207
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+192))
	d = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183208
	o = base.F64_mul(l5, float64(0.5))
	f = Fn12063(m, base.F64_sub(l3, o))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183209
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	i = Fn12062(m, base.F64_sub(l4, o))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183211
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if f == 0 {
		goto b
	}
	j = Fn12026(m, f, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183213
	if d == k {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+192))
	e = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 183215
	if e == l {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+120))
	m.T0[L].(func(*base.Module, int32, int32))(m, e, g)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 32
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
func Fn8617(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44943
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44956
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(f+g<<3)+144))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	m.G0 = b + 32
	return i
}
func Fn8727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, c, d, u, e, v, l, f, w, n, x, y, z int32
	var A, g, h, B, i, C, o, j, D, p, E, F, q, G, H, I int32
	var k, J, K int32
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 267855635415043
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if l0 == r {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62366
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62367
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = Fn20799(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	e = Fn19197(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62370
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if c == 0 {
		goto a
	}
	f = Fn15345(m, c, l, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62374
	if f == n {
		goto a
	}
	x = Fn15595(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62375
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	z = Fn20800(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62376
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn21021(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62378
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto a
	}
	i = Fn19197(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62379
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62381
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if g == 0 {
		goto a
	}
	j = Fn15345(m, g, o, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62383
	if j == p {
		goto a
	}
	E = Fn15595(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto f
	}
	q = 89438012
g:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	k = G
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return k
a:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	I = *(*int32)(unsafe.Add(a, _consts[44]))
	k = I
	goto c
e:
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	k = H
	goto c
f:
	q = 89438004
	goto g
}
func Fn9022(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, f, c, s, t, u, e, v, w, x, y, j, z int32
	var k, d, A, B, C, D, l, E, F, g, h, G, H, I, i, J int32
	var n, K, L, N, O, o, P, Q int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 51964809314307
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == p {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12101
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(t < u) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12102
	e = Fn3478(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12104
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-1403) < 2 {
		k = e
		goto f
	}
	j = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
f:
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12105
	A = Fn21128(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12106
	C = Fn21131(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12107
	l = *(*int32)(unsafe.Add(a, _consts[46]))
	if l&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = l | 1
	Fn9011(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12109
	F = 0
	g = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == F {
		goto b
	}
	h = Fn5061(m, g, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12111
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	H = Fn5022(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn5754(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12114
	if i == n {
		goto b
	}
	K = Fn1709(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	o = 0
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return o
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
	o = 1
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12101
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if N < O {
		goto e
	}
	goto d
	goto d
}
func Fn9123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, s, b, t, u, v, w, x, y, c, f, g, z, h, A, k int32
	var l, B, n, i, C, j, D, d, E, o, F, p, q, G, H, I int32
	var J, K int32
	var r int64
	e = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 358453675556869
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if l1 == e {
		c = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-1439) < 12 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83460
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83461
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	g = Fn20799(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83463
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		goto b
	}
	h = Fn19197(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83464
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if f == 0 {
		goto b
	}
	l = Fn15613(m, f, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83467
	n = 1
	i = Fn20803(m, l2, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83469
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto b
	}
	j = Fn21010(m, i, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83471
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	d = Fn20804(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83472
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83473
	o = Fn20805(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83474
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn21034(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 83476
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if p == 0 {
		goto b
	}
	H = Fn9112(m, b, q, c, l, o)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 48
		return H
	}
a:
	return 0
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
func Fn9239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, s, b, t, u, v, w, x, y, c, d, e, z, f, A, k int32
	var l, B, n, g, C, h, D, i, E, o, F, p, q, G, H, I int32
	var J, K int32
	var r int64
	j = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 355700601520132
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if l1 == j {
		c = j
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if w&-2 == 1436 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82819
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82820
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = Fn20799(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82822
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn19197(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82823
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82825
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if d == 0 {
		goto b
	}
	l = Fn15613(m, d, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82826
	n = 1
	g = Fn20803(m, l2, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82828
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	h = Fn20804(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82830
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	i = Fn21010(m, h, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82832
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	o = Fn20805(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82833
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82834
	q = Fn16620(m, c, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82836
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if p == 0 {
		goto b
	}
	H = Fn9229(m, b, c, l, q)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return H
	}
a:
	return 0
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
func Fn9283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, s, b, t, u, v, w, x, y, c, d, e, z, f, A, k int32
	var l, B, n, g, C, h, D, i, E, o, F, p, q, G, H, I int32
	var J, K int32
	var r int64
	j = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 355537392762884
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if l1 == j {
		c = j
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if w&-2 == 1436 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82781
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82782
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = Fn20799(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82784
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	f = Fn19197(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82785
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82787
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if d == 0 {
		goto b
	}
	l = Fn15613(m, d, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82788
	n = 1
	g = Fn20803(m, l2, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82790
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82792
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	i = Fn20804(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82794
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	o = Fn20805(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82795
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82796
	q = Fn16620(m, c, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 82798
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if p == 0 {
		goto b
	}
	H = Fn9273(m, b, c, l, q)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return H
	}
a:
	return 0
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
func Fn9593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, u, b, v, w, x, y, d, k, e, z, l, n, A, o, p int32
	var q, f, B, g, r, C, D, E, F, c, G, h, H, I, J, K int32
	var L, i, N, O int32
	var s, t int64
	j = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 763958717841413
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177874
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	x = Fn1714(m, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177875
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177876
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	e = Fn12457(m, k, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177878
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	A = 0
	o = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if e == A {
		goto b
	}
	q = 0
	f = Fn12502(m, e, n, p, l, l2, o, q, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g != 0 {
		goto e
	}
	r = b + 32
	t = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(r))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177879
	C = Fn13745(m, f, float64(5), float64(2))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = C
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
	return i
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
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177881
	c = Fn22911(m, 82919112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177882
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+24))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	i = c
	goto c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177880
	E = Fn13746(m, f, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = E
	goto c
}
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var l, n, b, o, g, p, c, q, d, r, s, t, u, e, v, w int32
	var x, y, z, h, A, B, C, D, f, E, i, F, G, H, I, J int32
	var K int32
	var j, k float64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 135343
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	j = float64(-4)
	g = Fn13684(m, base.F64_add(l2, j), base.F64_add(l3, j))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135345
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	c = Fn13685(m, g, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 135346
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135347
	d = Fn22911(m, 83039216)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135348
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = float64(4)
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135349
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135350
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+192))
	e = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135352
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+120))
	m.T0[y].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135353
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = Fn12062(m, float64(0))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135354
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+192))
	f = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 135356
	if f == i {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+120))
	m.T0[H].(func(*base.Module, int32, int32))(m, f, c)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return
	}
a:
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
}
func Fn10321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, i, g, h, j, k, u, l, v, w, n, c, x, d int32
	var y, e, z, f, A, o, B, C, D, p, q, E int32
	var F, G, r, H float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == s {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162916
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162917
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn12457(m, j, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 162918
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	v = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if v&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162919
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	c = Fn7005(m, k, l, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162920
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162921
	d = Fn7008(m, c, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162922
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162923
	e = Fn22911(m, 83102656)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162924
	G = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = base.F64_mul(F, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = G
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162925
	f = Fn22911(m, 83102656)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162926
	H = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_add(H, float64(20))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 162927
	o = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn7006(m, c, o, e, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	p = c
	q = C
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	m.G0 = b + 32
	return p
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
c:
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	p = D
	q = i
	goto e
a:
	return 0
}
func Fn10743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, s, b, t, c, u, d, l, e, v, f, g, h, w, x, y int32
	var z, n, i, A, j, o, p, B, C, q, r, D, E, F, G, H int32
	k = 0
	s = m.G0
	b = s - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 557435215413252
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 440113888755713
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 12
	if d == u {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129789
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	e = Fn12457(m, l, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129790
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129792
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	h = Fn17649(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 129793
	x = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if x&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129795
	z = 0
	n = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if h == z {
		goto a
	}
	i = Fn17680(m, h, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129796
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129798
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if i == 0 {
		goto a
	}
	p = Fn17976(m, i, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129799
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	q = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = Fn22911(m, 83110744)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129801
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if e == 0 {
		goto a
	}
	E = Fn12499(m, e, p, q, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 64
	return E
a:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn11163(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var o, p, b, q, h, r, s, t, i, c, u, v, w, x, j, d int32
	var y, z, A, B, k, e, C, D, E, F, f, G, H, I, J, g int32
	var K, L, N int32
	var O, P, Q, R, l, n float64
	_ = s
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160685
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = Fn11116(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160687
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	s = Fn17957(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160689
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	O = m.T0[w].(func(*base.Module, int32, int32) float64)(m, c, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160691
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	P = m.T0[A].(func(*base.Module, int32, int32) float64)(m, d, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160693
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	Q = m.T0[E].(func(*base.Module, int32, int32) float64)(m, e, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 160694
	f = Fn11164(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160696
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+152))
	g = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 160697
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	R = *(*float64)(unsafe.Add(a, uint32(g)+8))
	l = *(*float64)(unsafe.Add(a, uint32(g)+16))
	m.G0 = b + 32
	if base.F64_gt(base.F64_sub(base.F64_add(base.F64_add(P, Q), float64(-6)), base.F64_add(O, float64(6))), R) != 0 {
		goto c
	}
	n = l
d:
	return n
a:
	return float64(0)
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
c:
	n = base.F64_add(l, float64(2))
	goto d
}
func Fn11189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64) {
	a := m.M
	var n, o, b, p, g, q, c, r, h, s, d, t, i, u, v, e int32
	var w, f, x, y, z, A, j, B, k, C, D, E, F, G, H int32
	var I, J, K, L, l float64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160560
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	g = Fn11190(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160562
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	c = Fn17957(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160563
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = Fn11190(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160565
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	d = Fn18004(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160566
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160567
	if c == 0 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+32))
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	K = *(*float64)(unsafe.Add(a, uint32(d)+8))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160568
	if l2 == i {
		goto b
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160570
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = Fn11191(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160571
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn22911(m, 83039216)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160572
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if v == u {
		goto c
	}
	l = float64(0)
d:
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_add(K, J)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(base.F64_add(I, L), l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160573
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160574
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+192))
	j = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160576
	if e == k {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+148))
	m.T0[E].(func(*base.Module, int32, int32))(m, e, j)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 32
		return
	}
a:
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
c:
	l = l3
	goto d
}
func Fn11500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, o, b, p, q, r, s, t, u, d, v, w, x, f, y, i int32
	var c, z, A, B, j, C, g, k, D, h, E, F, G, H, l, I int32
	var J, K, L int32
	var n int64
	_ = E
	e = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 551821693157381
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if l3 == e {
		d = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-1) < 2 {
		d = l3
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128482
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if l2 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128484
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
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if base.B2i32(uint32(x+-7049) < 2) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128484
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	i = l2
f:
	c = Fn10682(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128486
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	A = Fn10685(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128487
	j = Fn10686(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128489
	g = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	k = Fn11777(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128490
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128492
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		goto b
	}
	E = Fn3462(m, h, k, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128486
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	G = Fn10685(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128493
	I = Fn8460(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 48
	return I
e:
	f = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128484
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	i = f
	goto f
}
func Fn11509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, k, b, l, n, o, p, q, r, c, f, d, s, t, u, v int32
	var w, x, h, e, i, y, z, A, B, C, D, E, F, j, G, H int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127101
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l3 == g {
		c = g
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 3960 {
		c = l3
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127102
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 != l2 {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127106
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127108
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn10721(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127110
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+116))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto d
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127111
	e = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == h {
		goto b
	}
	i = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = base.I32_div_s(e-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127112
	B = Fn8460(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return j
a:
	return 0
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
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127113
	D = *(*int32)(unsafe.Add(a, _consts[57]))
	E = Fn8458(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
	goto e
}
func Fn11592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, p, b, q, r, s, t, u, v, c, w, x, y, z, A, d int32
	var f, B, h, C, D, E, g, F, i, j, G, H, I, J, K, L int32
	var N, k, O, P, Q, l, R, S int32
	var n, o int64
	e = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 549553950425092
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if l2 == e {
		c = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-6021) < 8 {
		c = l2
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127954
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		d = e
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 3960 {
		d = l3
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127955
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127956
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = Fn10774(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127957
	h = Fn11775(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127959
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if f == 0 {
		goto b
	}
	D = Fn2927(m, f, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127960
	g = Fn11777(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127962
	if g == i {
		goto b
	}
	j = Fn11789(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127964
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+152))
	m.T0[J].(func(*base.Module, int32, int32))(m, c, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 127965
	L = Fn8460(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = L
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return l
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
	k = b + 16
	o = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127966
	O = *(*int32)(unsafe.Add(a, _consts[58]))
	P = Fn8458(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = P
	goto f
}
func Fn11859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, j, k, l, n, o, p, c, q, r, s, t, u int32
	var v, w, x, y, d, z, A, B, e, C, D, E, F, f, G, H int32
	var I, J, K int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 == g {
		goto b
	}
	if l2 < 1 {
		goto c
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44227
	o = Fn22907(m, 82491784, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = -1
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44228
	Fn11959(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44229
	Fn11960(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44230
	Fn11961(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44231
	Fn11960(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if x == 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44233
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	d = Fn11962(m, l0, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44235
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto e
	}
	Fn22925(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44239
	f = Fn22911(m, 82572704)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44240
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	H = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn1605(m, f, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44241
	Fn22925(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44236
	e = Fn22911(m, 82573472)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44237
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn1605(m, e, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44238
	Fn22925(m, e)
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
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = B
	m.G0 = b + 32
	return
}
func Fn12520(m *base.Module, l0 int32) {
	a := m.M
	var q, r, b, s, g, c, t, e, u, v, w, x, l, y, n, z int32
	var d, A, B, C, h, o, p, D, i, E, F, G, j, H, I, J int32
	var f, K, L, N, k, O, P int32
	_, _ = B, L
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 762554263535617
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == q {
		goto a
	}
	c = g
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = c
f:
	p = o
g:
	D = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if D < 2 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177553
	i = Fn12519(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177554
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = *(*int32)(unsafe.Add(a, _consts[62]))
	if F == G {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177555
	j = Fn12519(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	J = *(*int32)(unsafe.Add(a, _consts[63]))
	if I != J {
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177557
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177558
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = Fn3624(m, f, K+-1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177552
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k != 0 {
		p = k
		goto g
	}
a:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177552
	if d == 0 {
		goto a
	}
	o = d
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177547
	e = Fn3618(m, c, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177549
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if 4294967293 < uint32(x+-7067) {
		n = e
		goto j
	}
	l = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	n = l
j:
	z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	A = *(*int32)(unsafe.Add(a, _consts[63]))
	if z != A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177551
	if d == 0 {
		goto a
	}
	B = Fn3624(m, d, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177546
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h != 0 {
		c = h
		goto d
	}
	goto a
b:
	return
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return
}
func Fn12560(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, f, g, x, d, y, p, z, e, A, q, B, r int32
	var c, h, C, D, E, i, j, s, F, G, H, t, I, k, l, n int32
	var J, K, L, N, o, O, P int32
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 694483326861315
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == u {
		goto b
	}
	g = Fn4073(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161699
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	d = Fn4107(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161700
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161701
	p = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if base.B2i32(z != p) == 0 {
		o = p
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161703
	e = Fn4100(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161704
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	r = B << 3
	c = *(*int32)(unsafe.Add(a, uint32(q+r)+16))
	if uint32(c+-2042) < 4721 {
		goto c
	}
	if uint32(c+-6765) < 456 {
		goto c
	}
	if uint32(c+-7223) < 4294961929 {
		goto c
	}
	if c&8190 == 1858 {
		goto c
	}
	if uint32(c+-1894) < 38 {
		goto c
	}
	if 105 < uint32(c+-1934) {
		i = e
		j = q
		s = r
		goto g
	}
c:
	h = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h
	j = E
	s = D << 3
g:
	F = *(*int32)(unsafe.Add(a, uint32(j+s)+16))
	if uint32(F+-1863) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161706
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(j+G<<3)+16))
	if 4294967293 < uint32(H+-1863) {
		k = i
		goto h
	}
	t = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	k = t
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161708
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	n = Fn2179(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161710
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if n == 0 {
		goto b
	}
	K = Fn1708(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		o = k
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 161701
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if N != 0 {
		goto f
	}
	o = 0
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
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
}
func Fn12567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, p, b, q, h, d, r, s, t, u, c, v, w, x, y, z int32
	var A, i, B, C, D, e, E, F, G, H, n, I, f, g, j, k int32
	var J, K, L, N, O, P, o, Q, R int32
	var S, T, U, V float64
	l = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 694951478296580
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == l {
		goto b
	}
	d = Fn4076(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161808
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+224))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161809
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161810
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+108))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		o = l1
		goto c
	}
	i = l1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161811
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+104))
	e = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161813
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if 4294967293 < uint32(H+-6497) {
		f = e
		goto e
	}
	n = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	f = n
e:
	S = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161814
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(g)+16))
	U = *(*float64)(unsafe.Add(a, uint32(f)+16))
	V = *(*float64)(unsafe.Add(a, uint32(g)+8))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161816
	if i == j {
		goto b
	}
	k = Fn13481(m, i, base.F64_add(S, V), base.F64_add(U, T))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161810
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+108))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		i = k
		goto d
	}
	o = k
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return o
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
func Fn12667(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, b, x, g, c, y, z, A, B, n, C, o, D, p, h int32
	var E, F, i, j, d, e, G, f, H, I, J, K, q, L, r, N int32
	var s, k, t, u, l, O, P int32
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 790982652067841
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == v {
		goto a
	}
	c = Fn3618(m, g, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184168
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if 4294967293 < uint32(B+-7429) {
		o = c
		goto c
	}
	n = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	o = n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	D = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 186732
	if h == D {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184169
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == E {
		goto a
	}
	j = i
	d = 1
	e = F
d:
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if G <= d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184170
	f = Fn3618(m, j, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184173
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if 4294967293 < uint32(K+-7429) {
		r = f
		goto f
	}
	q = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if q == 0 {
		goto a
	}
	r = q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	N = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	k = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 186732
	if k == N {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	t = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 184174
	if t < e {
		goto g
	}
	u = t
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184169
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l != 0 {
		j = l
		d = d + 1
		e = u
		goto d
	}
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
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 48
	return e
b:
	return 0
g:
	u = e
	goto h
}
func Fn12688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, B, b, C, i, d, D, E, F, f, G, o, H, p, e, j int32
	var I, J, K, q, r, s, L, g, N, O, P, k, Q, R, S, T int32
	var t, u, v, c, h, w, x, l, U, y, z, A float64
	n = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 829757616816130
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == n {
		goto b
	}
	d = Fn3477(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193194
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193195
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if E < F {
		goto f
	}
	t = float64(0)
	z = t
	A = t
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193201
	k = Fn22911(m, 83101624)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193202
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn13485(m, k, A, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return k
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
f:
	u = float64(0)
	v = u
	c = u
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193196
	f = Fn3478(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193199
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	p = H << 3
	e = *(*int32)(unsafe.Add(a, uint32(o+p)+16))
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
		q = f
		r = o
		s = p
		goto i
	}
c:
	j = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	q = j
	r = K
	s = J << 3
i:
	L = *(*int32)(unsafe.Add(a, uint32(r+s)+152))
	g = m.T0[L].(func(*base.Module, int32, int32) int32)(m, q, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_ne(c, c) != 0 {
		x = c
		goto e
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
	l = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193195
	U = *(*float64)(unsafe.Add(a, uint32(g)+16))
	y = base.F64_add(v, U)
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if O < P {
		v = y
		c = l
		goto h
	}
	z = y
	A = l
	goto g
e:
	l = x
	goto j
d:
	if base.F64_ge(c, h) != 0 {
		goto k
	}
	w = h
l:
	x = w
	goto e
k:
	w = c
	goto l
}
func Fn12743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, n, b, o, e, c, p, q, r, d, i, s, t, u, j, v int32
	var w, x, k, y, z, A, B, C, D, f, E, l, F, G, H, g int32
	var I, J, K, L int32
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 795135885443076
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == h {
		goto b
	}
	c = Fn15345(m, e, l2, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 185133
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185134
	q = Fn15346(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185135
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185136
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	d = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = Fn15347(m, c, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185137
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185138
	t = Fn12877(m, d, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = base.I32_div_s(l4-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185139
	k = Fn15347(m, c, 3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185140
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn12876(m, l4, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = base.I32_div_s(l4-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 185141
	f = Fn15347(m, c, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185143
	if f == l {
		goto b
	}
	F = Fn1709(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return F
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185144
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	g = Fn22911(m, 82587408)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185145
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn1610(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 185146
	Fn22925(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12804(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, h, q, i, r, d, s, t, e, u, v, f, w int32
	var g, x, j, y, z, k, A, c, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	var l int64
	_, _ = y, C
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 792945452122116
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if l0 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184623
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	h = Fn13402(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184624
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn13402(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184625
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184626
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184627
	e = Fn1572(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184629
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[64]))
	f = Fn1572(m, e, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184631
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn1572(m, f, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184633
	if g == j {
		goto b
	}
	y = Fn1586(m, g, 12313)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184634
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	k = Fn1573(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184635
	c = Fn22911(m, 83072288)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 184636
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 793121545781248
	E = Fn398(m, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	K = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 48
	return c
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
}
func Fn13164(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, r, b, s, t, u, v, w, x, c, y, f, e, g, z, A int32
	var B, h, i, j, k, l, n, o, C, D, E, F int32
	var p, q float64
	d = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109816
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l6 == d {
		c = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l6)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-5919) {
		c = l6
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109818
	if l5 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 672123727118337
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	e = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109819
	g = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	z = Fn13132(m, g, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 109820
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109821
	Fn19241(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109822
	if base.F64_lt(base.F64_abs(l2), float64(2.147483648e+09)) == 0 {
		goto d
	}
	j = base.I32_trunc_sat_f64_s(l2)
e:
	if base.F64_lt(base.F64_abs(l3), float64(2.147483648e+09)) == 0 {
		goto f
	}
	n = base.I32_trunc_sat_f64_s(l3)
g:
	p = float64(1)
	q = float64(0)
	o = Fn13165(m, base.F64_convert_i32_s(j), base.F64_convert_i32_s(n), p, p, q, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 109823
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	Fn19244(m, c, o)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 48
		return
	}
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
	if base.F64_gt(l2, float64(0)) != 0 {
		goto h
	}
	h = -2147483648
i:
	if base.F64_ne(l2, l2) != 0 {
		goto j
	}
	i = h
k:
	j = i
	goto e
h:
	h = 2147483647
	goto i
j:
	i = 0
	goto k
f:
	if base.F64_gt(l3, float64(0)) != 0 {
		goto l
	}
	k = -2147483648
m:
	if base.F64_ne(l3, l3) != 0 {
		goto n
	}
	l = k
o:
	n = l
	goto g
l:
	k = 2147483647
	goto m
n:
	l = 0
	goto o
}
func Fn13297(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, c, r, s, t, e, u, v, w, i, x, f, y int32
	var d, z, A, B, g, C, D, E, j, k, F, G, h, H, I, J int32
	var l, K, n, L, N int32
	_, _, _ = o, v, D
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 106760
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106761
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106762
	t = *(*int32)(unsafe.Add(a, _consts[65]))
	e = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106764
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	v = Fn1572(m, e, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106765
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = Fn1573(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106766
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	f = Fn19209(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106767
	d = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106768
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106769
	B = *(*int32)(unsafe.Add(a, _consts[66]))
	g = Fn1572(m, d, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106771
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	D = Fn1572(m, g, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106772
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn1573(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106773
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	Fn21082(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = j
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return n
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106774
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	h = Fn22911(m, 82575928)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106775
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	I = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if I&1 != 0 {
		goto e
	}
	Fn2562(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 106776
	l = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	Fn2164(m, h, f, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = h
	goto d
}
func Fn13324(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, r, d, s, t, u, k, v, c, e, w, g, x, l int32
	var f, y, z, A, B, n, C, o, h, D, E, F, G, i, H, I int32
	var J, K, j, L, N, O, P, Q int32
	_ = H
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 444958611865603
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == p {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967293 < uint32(u+-5089) {
		c = d
		goto d
	}
	k = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	c = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103601
	e = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103602
	g = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103603
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	f = Fn3618(m, e, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103605
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if 4294967293 < uint32(B+-5559) {
		o = f
		goto e
	}
	n = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
e:
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103607
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[67]))
	E = Fn1714(m, h, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103608
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn13302(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103610
	i = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	H = Fn3624(m, i, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103611
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn13303(m, c)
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
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 103612
	j = Fn22911(m, 82587408)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103613
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	N = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn1605(m, j, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 103614
	Fn22925(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, l, n, o, p, q, r, s, t int32
	var d, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, c, L, N int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 88323
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[69]))
	if f&e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = f | 1
	Fn13368(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[70]))
	if l0 == k {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[72]))
	if l0 == l {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	if l0 == n {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[74]))
	if l0 == o {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, _consts[75]))
	if l0 == p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	if l0 == q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88324
	r = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if r&1 != 0 {
		goto i
	}
	Fn18312(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88326
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == t {
		goto j
	}
	u = Fn18232(m, d, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return c
a:
	return 0
j:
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88331
	I = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if I&1 != 0 {
		goto k
	}
	Fn18312(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	K = *(*int32)(unsafe.Add(a, _consts[71]))
	c = K
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88330
	F = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if F&1 != 0 {
		goto l
	}
	Fn18312(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	H = *(*int32)(unsafe.Add(a, _consts[78]))
	c = H
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88329
	C = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if C&1 != 0 {
		goto m
	}
	Fn18312(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
m:
	E = *(*int32)(unsafe.Add(a, _consts[79]))
	c = E
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88328
	z = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if z&1 != 0 {
		goto n
	}
	Fn18312(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
n:
	B = *(*int32)(unsafe.Add(a, _consts[80]))
	c = B
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88327
	w = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if w&1 != 0 {
		goto o
	}
	Fn18312(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
o:
	y = *(*int32)(unsafe.Add(a, _consts[81]))
	c = y
	goto b
}
func Fn14082(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32) {
	a := m.M
	var p, q, b, r, g, s, t, u, h, v, c, i, w, x, y, z int32
	var d, A, j, k, B, C, D, E, e, F, l, G, H, I, J, f int32
	var K, n, L, N, O, P, Q, R int32
	var o int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 902269549674500
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	g = Fn12007(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210077
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn14083(m, l0, g, base.F64_promote_f32(l1), base.F64_promote_f32(l2), base.F64_promote_f32(l3), base.F64_promote_f32(l4))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210078
	Fn14062(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210079
	h = Fn14084(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210080
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = Fn12394(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210082
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+192))
	d = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210084
	if h == j {
		goto b
	}
	k = Fn12321(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210086
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+192))
	e = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210087
	l = Fn12180(m, float64(0))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210089
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if e == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+192))
	f = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 210091
	if f == n {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+120))
	m.T0[O].(func(*base.Module, int32, int32))(m, f, g)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return
	}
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
func Fn14199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, q, b, r, f, g, c, s, t, u, d, e, v, w, x, y int32
	var k, z, h, A, B, C, D, l, E, i, F, n, o, G, H, I int32
	var J, p, K, L, N, O, P int32
	var Q float64
	j = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 530179352952836
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123444
	g = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	c = Fn3477(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123445
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123446
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(t < u) == 0 {
		goto c
	}
	d = l1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123447
	e = Fn3478(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123449
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 1896 {
		h = e
		goto e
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
	h = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123450
	Fn14187(m, h, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123451
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123452
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+184))
	l = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123453
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	i = Fn13616(m, h, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123454
	if i == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123455
	Q = *(*float64)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = Fn12062(m, Q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123456
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+192))
	p = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 123446
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L < N {
		d = p
		goto d
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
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
}
func Fn14294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, l, b, n, o, p, c, q, r, s, t, f, j, u, d, v int32
	var w, g, x, y, z, A, B, C, D, E, F, G, H, I, e, k int32
	var J, K, L, N, h, O int32
	_, _, _ = y, A, H
	i = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l0 == i {
		h = i
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 105736
	o = Fn1732(m, l0, 92)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto e
	}
	h = l0
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105737
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105738
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105739
	s = Fn1709(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 1 {
		goto f
	}
	f = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105740
	j = Fn1702(m, l0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 92 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105741
	d = f + 1
	v = Fn1709(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105742
	g = Fn1702(m, l0, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	switch g + -69 {
	case 0:
		goto h
	case 1, 4, 5, 6, 7, 8:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 9:
		goto l
	default:
	}
	if g == 84 {
		goto m
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105743
	y = Fn1586(m, c, 92)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105744
	A = Fn1586(m, c, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105739
	k = e + 1
	J = Fn1709(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k < J {
		f = k
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105751
	L = Fn1573(m, c)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		h = L
		goto c
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105750
	H = Fn1586(m, c, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = f
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105749
	Fn14295(m, c, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = d
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105748
	Fn14295(m, c, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = d
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105747
	Fn14295(m, c, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = d
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105746
	Fn14295(m, c, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = d
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 105745
	Fn14295(m, c, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = d
	goto b
}
func Fn14305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, s, t, u, c, v, e, w, f, g, x, h, y int32
	var z, A, B, i, C, D, E, F, d, G, j, k, l, H, n, I int32
	var J, K, L, N, O int32
	var o int64
	var P, Q float64
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 518011710603268
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l1 == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120610
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+184))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120611
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn14304(m, l0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120612
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120614
	P = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = Fn12854(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120616
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	Q = m.T0[A].(func(*base.Module, int32, int32, int32) float64)(m, c, g, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120617
	i = Fn12062(m, base.F64_sub(P, Q))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120618
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+192))
	d = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120619
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = Fn13790(m, k, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 120621
	if d == n {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+120))
	m.T0[K].(func(*base.Module, int32, int32))(m, d, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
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
a:
	return
}
func Fn15125(m *base.Module, l0 int32) {
	a := m.M
	var l, w, b, x, n, y, c, o, z, p, d, f, A, g, B, q int32
	var C, D, E, r, h, F, s, e, i, G, j, H, t, I, J, K int32
	var u, k, L, N, O int32
	var v float64
	_, _ = D, J
	l = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == l {
		c = l
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c = base.B2i32(0 < y)
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if z < 1 {
		goto d
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	if c&base.F64_gt(v, float64(0)) != 1 {
		goto h
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90438
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == p {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90440
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[82]))
	g = Fn21519(m, f, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90442
	if g == q {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	D = Fn21517(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return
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
i:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90449
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == u {
		goto a
	}
	Fn21605(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto c
e:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90443
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == s {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90445
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	j = Fn21519(m, i, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90447
	if j == t {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+28))
	J = Fn21517(m, j, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
j:
	if base.F64_gt(v, float64(0)) != 0 {
		goto i
	}
	goto e
f:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90451
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == r {
		goto a
	}
	Fn21607(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
h:
	if c == 0 {
		goto j
	}
	goto f
d:
	if c == 0 {
		goto e
	}
	goto f
b:
	return
}
func Fn15298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, x, b, y, g, z, A, n, d, B, h, c, o, C, i, j int32
	var k, p, D, e, E, q, F, G, r, H, f, I, s, J, t, u int32
	var v, K, L, N, O, w, P, Q int32
	l = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 449751795367940
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == l {
		goto b
	}
	z = Fn15289(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if z == n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104717
	d = Fn15299(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104718
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104720
	o = Fn2171(m, d, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104729
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	u = l0
	v = d
e:
	K = Fn15300(m, u, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = K
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return w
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104730
	N = Fn15300(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = N
	goto f
d:
	i = l0
	j = d
	k = o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104721
	p = Fn1706(m, j, 0, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104723
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if i == 0 {
		goto b
	}
	e = Fn15300(m, i, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104724
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104726
	F = Fn1709(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = Fn1703(m, j, F+k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104727
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	f = Fn15299(m, l0, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104720
	s = Fn2171(m, f, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if s != -1 {
		i = e
		j = f
		k = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104729
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if e == t {
		goto b
	}
	u = e
	v = f
	goto e
}
func Fn15714(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, d, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, e, A, B, C, D, E, F, c, G, f, H int32
	var I, J, K, L, N, O int32
	_ = v
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 681602719940611
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l0 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158699
	Fn21047(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158700
	Fn21047(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158701
	Fn21047(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158702
	d = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158703
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158704
	p = Fn21045(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158705
	r = Fn21045(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 62 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158711
	t = Fn21045(m, l0, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn1586(m, d, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158712
	Fn21047(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158704
	y = Fn21045(m, l0, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 158713
	e = Fn22911(m, 83205520)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158714
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	B = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn1605(m, e, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158715
	Fn22925(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158706
	Fn21047(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 158707
	c = Fn22911(m, 83205264)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158708
	f = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	H = Fn1573(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return c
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
}
func Fn16107(m *base.Module, l0 int32) float64 {
	a := m.M
	var n, o, b, p, d, q, r, s, c, t, u, v, w, x, y, z int32
	var A, B, e, C, D, E, F, h, G, f, g, H, i, I, J, K int32
	var L, N, O, P, Q, R int32
	var j, S, k, l float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181253
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l0 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181254
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181256
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+224))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181257
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181258
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+108))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	l = float64(0)
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return l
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
	return float64(0)
c:
	j = float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181259
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+104))
	e = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181261
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-6265) < 2 {
		f = e
		goto f
	}
	h = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	f = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181262
	g = Fn13573(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181263
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	i = Fn13574(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 181265
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if g == 0 {
		goto b
	}
	S = Fn13602(m, g, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 181258
	k = base.F64_add(j, S)
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+108))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		j = k
		goto e
	}
	l = k
	goto d
}
func Fn16294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, b, s, h, t, c, u, v, d, e, w, i, j, k, x int32
	var y, z, l, f, g, A, n, o, B, C, D, E, F int32
	var p int64
	var G, H, I float64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 768915110100996
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	h = Fn16272(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179028
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	c = Fn16273(m, l0, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179029
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 179030
	if l1 == 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179031
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn16096(m, l1, l2, G)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179033
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	e = Fn5906(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179034
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179035
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179036
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = Fn13631(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179038
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	H = Fn13640(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn16295(m, l0, l1, i, k, base.F64_add(H, float64(3.141592653589793)), l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179040
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == l {
		goto b
	}
	g = Fn5906(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179041
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179042
	o = Fn13636(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179043
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	I = Fn13639(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 179044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn16295(m, l0, l1, n, o, I, l3)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 32
		return
	}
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
}
func Fn16512(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, h, v, i, j, w, k, l, x, n, o, y, c int32
	var z, A, d, B, C, D, f, E, p, F, g, G, e, H, q, I int32
	var J, K, L, N, O, P, Q int32
	var r int64
	_, _, _ = C, I, K
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 540989785636869
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	h = Fn1568(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125960
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	j = Fn1583(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125961
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = Fn1583(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125962
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = Fn1583(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125963
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	c = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125964
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn1584(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125965
	d = Fn1572(m, c, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125967
	C = Fn1586(m, d, 32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125968
	f = Fn1572(m, d, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125970
	if f == p {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[86]))
	g = Fn1572(m, f, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	e = Fn1572(m, g, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125973
	if e == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125974
	I = Fn1586(m, e, 32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125975
	K = Fn1572(m, e, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125976
	N = Fn1573(m, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = P
		m.G0 = b + 48
		return N
	}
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
}
func Fn16583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, c, v, f, w, g, x, y, h, i, d, z, A int32
	var e, B, C, D, E, F, j, G, H, k, l, I, n, o, J, p int32
	var q, K, L int32
	var r int64
	_, _ = s, E
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 448549204525060
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	c = Fn22911(m, 83043768)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104437
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn12127(m, c, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104438
	g = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	x = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn12130(m, c, g, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104439
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104440
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104441
	e = Fn1572(m, d, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto b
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
b:
	D = *(*int32)(unsafe.Add(a, _consts[90]))
	E = Fn1572(m, e, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104444
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn1573(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104445
	Fn12130(m, c, i, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104446
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	Fn12130(m, c, l, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104447
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	Fn12130(m, c, o, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104448
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn12130(m, c, q, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return c
}
func Fn16699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, o, b, p, q, r, s, t, u, c, v, h, w, x, y, i int32
	var z, j, A, d, B, C, D, e, E, f, F, k, G, H, l, I int32
	var J, K, L, N, n, O, P int32
	_ = G
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62024
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l1 == g {
		c = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if s&-2 == 1436 {
		c = l1
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62025
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62026
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	h = Fn15667(m, l3, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62027
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	x = Fn21101(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62028
	z = *(*int32)(unsafe.Add(a, _consts[94]))
	j = Fn15667(m, l3, z, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62029
	d = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62030
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1584(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62031
	D = *(*int32)(unsafe.Add(a, _consts[95]))
	e = Fn1572(m, d, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62033
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62035
	if f == k {
		goto b
	}
	G = Fn1586(m, f, 34)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62036
	l = Fn1573(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62037
	J = Fn8458(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = J
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return n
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62038
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62039
	L = Fn8460(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = L
	goto e
}
func Fn16714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, p, b, q, r, s, t, u, v, c, w, f, x, k, g, d int32
	var h, l, n, o, y, z, A, B, C, i, j, D, E, F, G, H int32
	e = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62599
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if l1 == e {
		c = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 1436 {
		c = l1
		goto c
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62600
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	w = *(*int32)(unsafe.Add(a, _consts[96]))
	f = Fn15667(m, l3, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62602
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if c == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62603
	g = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62604
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62605
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62606
	l = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l == 1 {
		goto e
	}
	o = l + -2
f:
	Fn16458(m, d, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 62613
	E = Fn8460(m)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = G
		m.G0 = b + 32
		return E
	}
b:
	return 0
a:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62607
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = Fn1702(m, f, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62608
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	B = Fn5747(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62609
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62610
	i = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 62612
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto a
	}
	Fn16458(m, j, B+-97)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto g
e:
	o = n
	goto f
}
func Fn16821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, o, p, e, q, r, s, t int32
	var u, v, w, f, x, y, z, A, B, C, D, d, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T int32
	_, _, _, _, _, _, _, _, _ = g, n, r, u, y, B, I, K, O
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62803
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62804
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62805
	l = *(*int32)(unsafe.Add(a, _consts[97]))
	n = Fn1723(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62806
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62807
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[98]))
	e = Fn15667(m, l2, p, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62808
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = Fn1723(m, c, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[99]))
	u = Fn1723(m, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62810
	w = *(*int32)(unsafe.Add(a, _consts[100]))
	f = Fn15667(m, l2, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62811
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	y = Fn1723(m, c, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[101]))
	B = Fn1723(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62813
	D = *(*int32)(unsafe.Add(a, _consts[102]))
	d = Fn15667(m, l2, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62814
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	F = Fn1708(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62815
	H = *(*int32)(unsafe.Add(a, _consts[103]))
	I = Fn1723(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 62816
	K = Fn1723(m, c, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62817
	N = *(*int32)(unsafe.Add(a, _consts[104]))
	O = Fn1723(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 62818
	Q = Fn1573(m, c)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = S
		m.G0 = b + 32
		return Q
	}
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
}
func Fn17100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, j, k, d, c, e, B, l, n, o, p, q, r, C int32
	var D, E, f, g, s, F, h, t, u, G, v, H, I, J, K, L int32
	var N, w, x, O int32
	var i, y int64
	var P float64
	_ = z
	z = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		w = j
		x = k
		goto c
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148540
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148541
	c = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148542
	e = Fn22911(m, 83263904)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)+40))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148543
	C = int32(*(*int8)(unsafe.Add(a, uint32(c)+48)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn16896(m, e, l, n, o, p, q, r, 1, P, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148545
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if f == 0 {
		goto b
	}
	s = Fn16409(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148547
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if h == 0 {
		goto b
	}
	u = Fn16418(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148549
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if g == 0 {
		goto b
	}
	v = Fn18015(m, g, s, e, t, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = base.I32_div_s(l0-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = N
	x = v
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	m.G0 = b + 48
	return x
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
func Fn17438(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, d, v, w, h, c, x, y, z, f, A, l, B int32
	var n, C, i, D, E, F, e, g, j, G, H, I, o, J, p, K int32
	var L, N, k, q, O, P, Q, R, S, r, T, U, V, W, X, Y int32
	_, _ = s, T
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 136257
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	d = Fn22911(m, 82646704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136258
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136260
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	c = Fn3477(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136261
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136262
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(y < z) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136263
	f = Fn3478(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136264
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B << 3
	C = *(*int32)(unsafe.Add(a, uint32(l+n)+16))
	if 4294967247 < uint32(C+-6457) {
		e = f
		g = l
		j = n
		goto f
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
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	e = i
	g = F
	j = E << 3
f:
	G = *(*int32)(unsafe.Add(a, uint32(g+j)+16))
	if uint32(G+-6443) < 4294967292 {
		k = g
		q = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136267
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(g+H<<3)+16))
	if 4294967291 < uint32(I+-6443) {
		p = e
		goto h
	}
	o = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = o
h:
	Fn17284(m, p, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	k = N
	q = L << 3
g:
	O = *(*int32)(unsafe.Add(a, uint32(k+q)+16))
	if uint32(O+-6455) < 4294967294 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136268
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(k+P<<3)+16))
	if 4294967293 < uint32(Q+-6455) {
		r = e
		goto i
	}
	R = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = R
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136270
	if d == 0 {
		goto b
	}
	T = Fn3413(m, d, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 136262
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if V < W {
		goto e
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	m.G0 = b + 32
	return d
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
func Fn17966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, r, s, b, t, u, v, e, f, w, x, g, y, z, A, c int32
	var h, B, i, j, C, k, D, E, F, G, H, I, J, K, L, N int32
	var O int32
	var d int64
	var l, n, o, p float64
	_ = r
	q = l4
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 799834579664902
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if u&1 != 0 {
		goto b
	}
	Fn12095(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186227
	e = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	l = float64(0)
	n = float64(3)
	f = Fn17821(m, l, n, l, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186228
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn17501(m, l0, l1, l2, e, f, l5, l3, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186229
	g = Fn17489(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186230
	z = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if z&1 != 0 {
		goto c
	}
	Fn10057(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186231
	c = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	o = float64(0)
	h = Fn13749(m, o, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186233
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	p = float64(0)
	j = Fn13749(m, p, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186235
	k = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if c != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+128))
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, h, i, j, g, k)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 48
	return
}
func Fn17974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, g, h, u, i, d, v, w, x, y, z int32
	var A, f, j, e, B, C, D, E, k, F, G, H, l, n, o, I int32
	var J, K, L, N, O int32
	var p int64
	_, _ = q, G
	q = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199797583642628
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	c = Fn18266(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46520
	g = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = Fn12308(m, l2, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h != 0 {
		f = h
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46521
	i = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn17681(m, l0, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46523
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+100))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46524
	j = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	e = Fn17681(m, l0, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46526
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+100))
	k = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46527
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	l = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	n = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 199840533315586
	o = Fn18267(m, l0, n, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46528
	K = Fn13358(m, c, f, k, o)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 64
		return K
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
func Fn18143(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, o, h, c, p, q, r, e, s, t, u, v, k, w int32
	var f, x, i, d, y, z, A, g, B, C, D, E, F, G, j, H int32
	var I, J, K, L, N, O, P int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 81850
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81852
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto b
	}
	c = Fn3477(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81853
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81854
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(q < r) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81855
	e = Fn3478(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81857
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if 4294967293 < uint32(v+-4393) {
		f = e
		goto g
	}
	k = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	f = k
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if x == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81860
	i = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	d = Fn3477(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81861
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81862
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(z < A) == 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81863
	g = Fn3478(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81865
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		goto j
	}
	j = 0
d:
	Fn18301(m, l0, j, l2, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81862
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I < J {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81854
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L < N {
		goto f
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 81866
	Fn18301(m, l0, f, l2, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
j:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if 4294967293 < uint32(E+-4393) {
		j = g
		goto d
	}
	F = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = F
	goto d
}
func Fn18634(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, b, x, c, y, z, A, j, B, C, D, k, E, l, f int32
	var F, G, H, I, h, J, n, K, e, L, o, N, O, P, p, Q int32
	var R, S, T, U, i, V, W int32
	var X, d, Y, g, q, r, s, t float64
	var u int64
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == v {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if base.B2i32(A&-2 == 1964) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168285
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if D&-2 == 1964 {
		l = c
		goto h
	}
	k = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
h:
	f = Fn18635(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168287
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+152))
	h = m.T0[I].(func(*base.Module, int32, int32) int32)(m, f, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168288
	if h == n {
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 168289
	d = float64(0)
	Y = Fn18473(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = base.F64_sub(X, Y)
	if base.F64_ne(d, d) != 0 {
		r = d
		goto e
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
	s = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168290
	e = Fn22911(m, 83320176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	t = base.F64_mul(s, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = u
	i = e
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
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
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, _consts[115]))
	if o == N {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[116]))
	if o == O {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[117]))
	i = P
	goto f
a:
	return 0
e:
	s = r
	goto i
c:
	if base.F64_ge(d, g) != 0 {
		goto j
	}
	q = g
k:
	r = q
	goto e
j:
	q = d
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 168293
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if c == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+132))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = T
	goto f
}
func Fn18787(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, h, s, t, u, v, c, w, f, i, g, x, y int32
	var z, A, d, B, j, C, D, E, F, G, H, I, e, J, k, K int32
	var L, N, O, P, Q int32
	var l int64
	var n, o float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 816206994997252
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	h = Fn12396(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190039
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190040
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+192))
	c = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(f)+16))
	o = *(*float64)(unsafe.Add(a, uint32(f)+24))
	if base.F64_gt(base.F64_sqrt(base.F64_add(base.F64_mul(n, n), base.F64_mul(o, o))), float64(2)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190041
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	g = Fn12025(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190042
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190043
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+192))
	d = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190045
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+120))
	m.T0[E].(func(*base.Module, int32, int32))(m, d, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190046
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+192))
	e = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 190048
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if e == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+120))
	m.T0[N].(func(*base.Module, int32, int32))(m, e, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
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
func Fn18907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, v, d, e, w, x, y, f, z, g, h, i, A int32
	var j, B, k, l, C, n, D, E, F, G, c, H, o, p, I, J int32
	var K, L, q, N, O, P, Q, R, S int32
	var r int64
	_ = s
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 736251883814916
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn18404(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171424
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171425
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	x = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if x&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171426
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if f == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171428
	h = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	i = Fn9364(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171430
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if g == 0 {
		goto b
	}
	j = Fn18232(m, g, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171432
	if e == k {
		goto b
	}
	l = Fn17680(m, e, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 171433
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171434
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	D = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if D&1 != 0 {
		goto d
	}
	Fn5900(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171435
	G = *(*int32)(unsafe.Add(a, _consts[120]))
	c = Fn22911(m, 83334680)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 171436
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if n == G {
		goto e
	}
	q = 20
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = base.I32_div_s(l0-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return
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
e:
	q = 12
	goto f
}
func Fn19280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, i, u, v, w, x, y, d, e, z, j, k, A int32
	var l, n, B, c, C, D, f, E, F, g, G, H, I, o, J, p int32
	var K, L, h, N, O int32
	var q int64
	_, _ = r, H
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 429831737049092
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	i = *(*int32)(unsafe.Add(a, _consts[121]))
	if i&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = i | 1
	Fn18917(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[122]))
	if l0 == v {
		h = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100079
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100080
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	w = Fn1732(m, l1, 60)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		h = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100082
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == y {
		goto b
	}
	e = Fn5061(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100083
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = Fn5024(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100084
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = Fn5024(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100085
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100086
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100087
	f = Fn1572(m, c, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100089
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[124]))
	g = Fn1572(m, f, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100091
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	H = Fn1572(m, g, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100092
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	o = Fn1573(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100094
	if e == p {
		goto b
	}
	K = Fn5020(m, e, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return h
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
func Fn20091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, k, b, l, n, o, p, c, q, r, s, t, u, v, w, x int32
	var y, d, z, A, B, C, h, D, i, E, F, G, H, e, I, J int32
	var K, f, L, j, N, O int32
	g = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14390
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l4 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14391
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+224))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14392
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14393
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+108))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14394
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	d = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14397
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-1777) {
		i = d
		goto e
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
e:
	E = Fn20092(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14398
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	e = Fn22911(m, 83387520)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	j = e
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
	return j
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14399
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	f = Fn22911(m, 83387520)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
	j = f
	goto f
}
func Fn20099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, k, b, l, n, o, p, c, q, r, s, t, u, v, w, x int32
	var y, d, z, A, B, C, h, D, i, E, F, G, H, e, I, J int32
	var K, f, L, j, N, O int32
	g = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14404
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l4 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14405
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+224))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14406
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14407
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+108))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14408
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	d = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14411
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-1777) {
		i = d
		goto e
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
e:
	E = Fn20092(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14412
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	e = Fn22911(m, 83387520)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
	j = e
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
	return j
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14413
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	f = Fn22911(m, 83387520)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	j = f
	goto f
}
func Fn20106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, k, b, l, n, o, p, c, q, r, s, t, u, v, w, x int32
	var y, d, z, A, B, C, h, D, i, E, F, G, H, e, I, J int32
	var K, f, L, j, N, O int32
	g = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14418
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l4 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14419
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+224))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14420
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14421
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+108))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14422
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	d = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14425
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-1777) {
		i = d
		goto e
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
e:
	E = Fn20092(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14426
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	e = Fn22911(m, 83387520)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	j = e
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
	return j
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14427
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	f = Fn22911(m, 83387520)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
	j = f
	goto f
}
func Fn20127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, k, b, l, n, o, p, c, q, r, s, t, u, v, w, x int32
	var y, d, z, A, B, C, h, D, i, E, F, G, H, e, I, J int32
	var K, f, L, j, N, O int32
	g = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14455
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l4 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14456
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+224))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14457
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14458
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+108))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14459
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	d = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14462
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-1777) {
		i = d
		goto e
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
e:
	E = Fn20092(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 14463
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	e = Fn22911(m, 83387520)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
	j = e
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
	return j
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14464
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 15360
	f = Fn22911(m, 83387520)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	j = f
	goto f
}
func Fn20479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, e, t, c, u, f, i, v, w, x, j, g, y int32
	var z, A, k, d, B, l, C, D, E, F, G, h, H, n, o, I int32
	var J, K, L, N int32
	var p int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 692133979750404
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	e = Fn22911(m, 83042152)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161151
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn20478(m, l0, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161152
	i = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	v = Fn12308(m, f, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161154
	x = 0
	j = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == x {
		goto b
	}
	y = Fn12308(m, g, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161160
	Fn12081(m, e, c, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 161161
	if l2 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161162
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	o = Fn18269(m, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161163
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	J = Fn12084(m, e, o)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = L
		m.G0 = b + 32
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161155
	A = 0
	k = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if l2 == A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161156
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	d = Fn17681(m, l2, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161157
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 161159
	l = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+100))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = F
	goto d
}
func Fn20574(m *base.Module) {
	a := m.M
	var h, i, b, j, k, c, l, d, n, o, p, e, q, r, f, s int32
	var t, g, u, v, w, x int32
	_ = w
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106529
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, _consts[127]))
	c = Fn4277(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106530
	d = Fn22911(m, 82654792)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106531
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3903(m, d, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[129])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106532
	e = Fn22911(m, 83418680)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106533
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn20679(m, e, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106534
	f = Fn22911(m, 83418680)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106535
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn20679(m, f, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106536
	g = Fn22911(m, 83418680)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106537
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn20679(m, g, 0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 0
		*(*int32)(unsafe.Add(a, _consts[132])) = g
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = x
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn20679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 457285168005120
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[133]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = c | 1
	Fn20574(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn20740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, p, b, q, r, s, t, u, v, c, w, f, x, g, y, d int32
	var z, A, B, h, C, i, D, j, E, F, k, G, H, I, l, J int32
	var K, n, L, N int32
	var o int64
	_ = E
	e = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 334062556282885
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if l1 == e {
		c = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 1466 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77781
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77782
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	w = *(*int32)(unsafe.Add(a, _consts[134]))
	f = Fn15667(m, l3, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77783
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77784
	g = Fn20624(m, c, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77785
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	d = Fn22911(m, 82569200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77786
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn1584(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77787
	B = *(*int32)(unsafe.Add(a, _consts[135]))
	h = Fn1572(m, d, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto b
	}
	i = Fn1572(m, h, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77791
	if i == j {
		goto b
	}
	E = Fn1586(m, i, 34)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 77792
	k = Fn1573(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77793
	H = Fn8458(m, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = H
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 48
	return n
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
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 77795
	l = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if l0 == 0 {
		goto b
	}
	J = Fn20733(m, b, c, l3, g, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = J
	goto e
}
func Fn20928(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var l, n, b, o, p, d, q, i, r, j, g, s, e, t, u, v int32
	var w, x, c, y, z, A, B, C, f, D, E, F, G, H, I, J int32
	var h, k float64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 180482
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn20902(m, l0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180483
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	h = base.F64_convert_i32_s(p)
	i = Fn13684(m, l2, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180484
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180485
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	g = Fn12086(m, d, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180487
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	e = Fn12079(m, g, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180489
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+120))
	m.T0[w].(func(*base.Module, int32, int32))(m, e, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180490
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = Fn12007(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180491
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180492
	k = float64(0)
	Fn12013(m, c, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180493
	Fn12015(m, c, l2, float64(0))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180494
	Fn12015(m, c, l2, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180495
	Fn12015(m, c, float64(0), h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180496
	f = Fn12079(m, d, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180498
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+120))
	m.T0[G].(func(*base.Module, int32, int32))(m, f, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return
	}
a:
	return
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
}
func Fn20972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, c, q, r, j, s, t, k, u, e, v, w int32
	var x, y, z, A, B, C, D, E, g, f, F, G, h, H, I, J int32
	var K, L, N, d, O, P, Q int32
	var i int64
	_, _ = l, I
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 818358773612550
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, _consts[136]))
	c = Fn20973(m, b, l1, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190540
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	r = *(*int32)(unsafe.Add(a, _consts[137]))
	j = Fn20973(m, b, l1, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190541
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	t = *(*int32)(unsafe.Add(a, _consts[138]))
	k = Fn20973(m, b, l1, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190542
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	e = Fn22911(m, 83432464)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	x = Fn1952(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190544
	z = *(*int32)(unsafe.Add(a, _consts[140]))
	A = Fn1952(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190545
	C = *(*int32)(unsafe.Add(a, _consts[141]))
	D = Fn1952(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190546
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	f = Fn22911(m, 82569200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190547
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	Fn1584(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190548
	h = Fn1572(m, f, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190550
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h == 0 {
		goto d
	}
	I = Fn1572(m, h, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190551
	K = Fn1573(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190552
	Fn20974(m, e, d, j, k)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = P
		m.G0 = b + 48
		return e
	}
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = *(*int32)(unsafe.Add(a, _consts[142]))
	d = N
	goto b
}
func Fn21022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, d, q, i, r, j, s, c, t, u, v, e, w int32
	var x, y, z, k, A, l, f, B, g, C, D, E, F, G, H, h int32
	var I, J, K, L, N, O, P int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44732
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	d = Fn22911(m, 82646704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44733
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn3617(m, d, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44734
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l1 == j {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[143]))
	if l1 != s {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44736
	if d == 0 {
		goto b
	}
	c = Fn3477(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44737
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44738
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(u < v) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44739
	e = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44742
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-1403) < 2 {
		l = e
		goto e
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
	l = k
e:
	f = Fn19197(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44743
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44745
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[101]))
	D = Fn1952(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44746
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn3502(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44738
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G < H {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44747
	h = Fn22911(m, 83434128)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[9]))
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		N = base.I32_div_s(h-L, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
		O = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 32
		return h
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
func Fn21561(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, q, b, r, g, h, s, c, t, u, e, v, o, w, x, y int32
	var z, A, d, i, B, C, j, k, f, D, E, F, G, H, I, l int32
	var J, K, L, N, O int32
	var p int64
	_ = J
	n = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 403263069356037
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if l1 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if g == 0 {
		goto b
	}
	h = Fn4073(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93896
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	c = Fn4107(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93897
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93898
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(u != 0) == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93900
	e = Fn4100(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93901
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	o = 0
	if e == o {
		d = o
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if y&-2 == 3902 {
		d = e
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93903
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto b
	}
	B = Fn3917(m, i, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93905
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if j == 0 {
		goto b
	}
	f = Fn4067(m, j, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93906
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f != 0 {
		goto h
	}
	l = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93908
	if k == 0 {
		goto b
	}
	J = Fn4068(m, k, d, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93898
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if L != 0 {
		goto f
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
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
a:
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if uint32(G+-3901) < 48 {
		l = f
		goto d
	}
	H = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = H
	goto d
}
func Fn21763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, b, q, d, r, s, c, t, u, v, w, g, h, f, x int32
	var y, z, i, A, B, j, C, D, E, e, F, G, H, k, I, l int32
	var n, J, K, L, N, O, P int32
	_, _, _ = v, y, A
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91611
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	d = Fn21764(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91612
	c = Fn22911(m, 83456744)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91613
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21512(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91614
	v = Fn21517(m, c, 60)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91615
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g < 1 {
		goto d
	}
	h = g
	f = d + 12
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91617
	x = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	y = Fn21523(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = h + -1
	if i != 0 {
		h = i
		f = f + 1
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91618
	A = Fn21517(m, c, 62)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91619
	j = Fn21525(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91620
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if l2 == 0 {
		goto b
	}
	l = 91621
	n = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+112))
	m.T0[L].(func(*base.Module, int32, int32))(m, l2, n)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 32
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91622
	D = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if D&1 != 0 {
		goto g
	}
	Fn21625(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91623
	e = Fn22911(m, 83456744)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn21512(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91625
	Fn21586(m, d, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91626
	k = Fn21525(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91627
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if l2 == 0 {
		goto b
	}
	l = 91628
	n = k
	goto f
}
func Fn21836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, q, b, r, s, t, u, i, e, v, w, x, y, z, A, B int32
	var k, j, l, C, f, D, E, F, G, H, I, J, n, K, c, L int32
	var g, N, O, P, o, Q, p, R, d, S, T, U int32
	h = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l2 == h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 170028
	s = *(*int32)(unsafe.Add(a, _consts[145]))
	t = Fn1714(m, l2, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170030
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto c
	}
	e = Fn3383(m, i, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170031
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	w = Fn25510(m, 82571160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		d = h
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = Fn25509(m, w, y+z<<3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	c = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170036
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= 1 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32((c+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170038
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if P&-2 == 738 {
		p = g
		goto h
	}
	o = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	p = o
h:
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d = R
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return d
g:
	Fn22930(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	n = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		d = 0
		goto b
	}
	c = n
	goto e
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170032
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	l = Fn2054(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170034
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if j == 0 {
		goto c
	}
	f = Fn3383(m, j, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170035
	E = Fn25510(m, 82571160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		d = k
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = Fn25509(m, E, G+H<<3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		c = f
		goto e
	}
	goto d
a:
	return 0
}
func Fn21838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, p, b, q, r, s, t, i, e, u, v, w, x, y, z, A int32
	var k, j, l, B, f, C, D, E, F, G, H, I, n, J, d, o int32
	var K, g, L, N, O, P, Q, c, R, S, T int32
	h = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if l2 == h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 170376
	r = *(*int32)(unsafe.Add(a, _consts[145]))
	s = Fn1714(m, l2, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170378
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto c
	}
	e = Fn3383(m, i, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170379
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	v = Fn25510(m, 82571160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		c = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = Fn25509(m, v, x+y<<3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	d = e
e:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170384
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K <= 3 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32((d+15)&-4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170385
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		c = o
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+32))
	if O == 83717680 {
		c = g
		goto b
	}
	P = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return c
g:
	Fn22930(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	n = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n == 0 {
		c = 0
		goto b
	}
	d = n
	goto e
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170380
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	l = Fn2054(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170382
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if j == 0 {
		goto c
	}
	f = Fn3383(m, j, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170383
	D = Fn25510(m, 82571160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		c = k
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = Fn25509(m, D, F+G<<3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		d = f
		goto e
	}
	goto d
a:
	return 0
}
func Fn21851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, k, b, l, n, o, p, q, r, s, g, t, u, d, v, h int32
	var w, e, i, x, y, z, A, B, C, D, E, F, G, H, j, I int32
	var J, K, L, N, O, P, f, Q, R, S, T int32
	c = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	l = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 207158
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	if l1 == c {
		e = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = r + s<<3
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if t&-2 != 8120 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207159
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if u&-2 != 8120 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = l1
e:
	w = *(*int32)(unsafe.Add(a, uint32(h)+32))
	e = w
b:
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if l2 == i {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if base.B2i32(uint32(C+-8059) < 2) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207164
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if uint32(F+-8059) < 2 {
		j = l2
		goto f
	}
	G = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = G
f:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = base.I32_div_s(l0-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(I)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207161
	f = Fn22911(m, 83471432)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	R = *(*int32)(unsafe.Add(a, _consts[146]))
	Fn1605(m, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207163
	Fn22925(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	d = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 207160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto g
	}
	h = d
	goto e
a:
	return
}
func Fn22311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, i, q, c, r, s, j, k, t, d, u, v, l int32
	var w, e, f, g, x, y, z, A, B, C, h, D, E, F int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 196930
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	i = *(*int32)(unsafe.Add(a, _consts[147]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = i | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196931
	c = Fn22911(m, 83494752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196932
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196933
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s <= 1 {
		goto b
	}
	j = (l1 + 15) & -4
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196934
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	Fn22521(m, c, l0, k, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83494752)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v <= 2 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196937
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	Fn22521(m, d, l0, l, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f != 0 {
		goto f
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 196940
	g = Fn22911(m, 83492960)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196941
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	y = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn1605(m, g, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196942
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
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196938
	h = Fn22911(m, 83483888)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 196939
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22105(m, h, e, f, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 32
	return h
b:
	Fn22930(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, i, s, t, j, c, d, u, e, v, k, w, x int32
	var f, l, g, y, z, A, B, C, h, D, E, F int32
	var n, o int64
	_ = p
	p = 0
	q = m.G0
	b = q - 64
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 846207341559812
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	i = *(*int32)(unsafe.Add(a, _consts[147]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = i | 1
	Fn22516(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197024
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197025
	t = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 835611657240577
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if c == t {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197026
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn22911(m, 83494752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197027
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	k = Fn22527(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197028
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn22521(m, e, l0, k, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
	l = b + 28
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197031
	g = Fn22911(m, 83492960)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197032
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	z = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn1605(m, g, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197033
	Fn22925(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197029
	h = Fn22911(m, 83483888)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	Fn22105(m, h, d, f, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 64
	return h
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, i, s, t, j, c, d, u, e, v, k, w, x int32
	var f, l, g, y, z, A, B, C, h, D, E, F int32
	var n, o int64
	_ = p
	p = 0
	q = m.G0
	b = q - 64
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 846396320120836
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	i = *(*int32)(unsafe.Add(a, _consts[147]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = i | 1
	Fn22516(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197068
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197069
	t = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 835611657240577
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if c == t {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197070
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	e = Fn22911(m, 83494752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	k = Fn22527(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197072
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	Fn22521(m, e, l0, k, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
	l = b + 28
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197075
	g = Fn22911(m, 83492960)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197076
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	z = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn1605(m, g, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197077
	Fn22925(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197073
	h = Fn22911(m, 83483888)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 197074
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	Fn22105(m, h, d, f, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	m.G0 = b + 64
	return h
b:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, f, q, c, r, d, s, t, g, h, u, i, e int32
	var v, w, j, x, k, y, z, A, B, C, D, E, F, G, H int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 847775004622852
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = *(*int32)(unsafe.Add(a, _consts[147]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = f | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197389
	c = Fn22911(m, 83498080)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197390
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197391
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197392
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= 1 {
		goto b
	}
	g = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197393
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22521(m, d, l0, h, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197394
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn22911(m, 83494752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197395
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w <= 2 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197396
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn22520(m, e, l0, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197397
		k = *(*int32)(unsafe.Add(a, uint32(e)+20))
		y = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
		z = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 892614463193088
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		C = *(*int32)(unsafe.Add(a, _consts[10]))
		D = base.I32_div_s(c-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
		E = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
		F = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = F
		m.G0 = b + 48
		return c
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
func Fn22350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, f, r, c, s, d, t, u, g, h, v, i, e int32
	var w, x, j, y, k, z, A, l, B, C, D, E, F, G int32
	var n int64
	_ = o
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 847817954295812
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	f = *(*int32)(unsafe.Add(a, _consts[147]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = f | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197399
	c = Fn22911(m, 83498080)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197400
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn22911(m, 83494752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197401
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197402
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u <= 1 {
		goto b
	}
	g = (l1 + 15) & -4
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197403
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn22521(m, d, l0, h, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197404
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn22911(m, 83494752)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x <= 2 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197406
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn22520(m, e, l0, j)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197407
		k = *(*int32)(unsafe.Add(a, uint32(e)+20))
		z = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 892614463193088
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
		l = 0
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		C = *(*int32)(unsafe.Add(a, _consts[10]))
		D = base.I32_div_s(c-C, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(l)
		*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = E
		m.G0 = b + 48
		return c
	}
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
func Fn22470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, g, t, c, u, v, h, w, x, d, y, z, A int32
	var B, i, C, D, e, E, F, j, G, k, l, H, f, I, n, J int32
	var K int32
	var o, p float32
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198758
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	g = *(*int32)(unsafe.Add(a, _consts[147]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = g | 1
	Fn22516(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198759
	c = Fn22911(m, 83493472)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198760
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	v = *(*int32)(unsafe.Add(a, _consts[149]))
	h = Fn22523(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198761
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn22288(m, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198762
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = Fn22911(m, 83490080)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198763
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = float32(0)
	Fn22236(m, d, 5, float32(4), o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198764
	Fn22522(m, c, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198765
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	B = *(*int32)(unsafe.Add(a, _consts[149]))
	i = Fn22523(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198766
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn22522(m, c, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198767
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn22911(m, 83499616)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	F = *(*int32)(unsafe.Add(a, _consts[150]))
	j = Fn22523(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198769
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	k = 5
	p = float32(-3.4)
	l = 0
	Fn22551(m, e, j, c, k, p, l, c, k, p, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 198770
	f = Fn22911(m, 83498336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 198771
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	n = 3
	Fn22541(m, f, n, n, e)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = K
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, d, r, e, s, t, i, u, v, f, w, g, x int32
	var y, j, z, A, c, B, C, h, D, E, k, F, G, H, I, J int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 894968105271300
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	d = Fn22911(m, 83472496)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208377
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208379
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[151]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = Fn21858(m, e, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208380
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn21862(m, d, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208381
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = Fn22911(m, 83472496)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208383
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[152]))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = Fn21894(m, g, 116, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208384
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn21862(m, f, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208385
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 83472760)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208386
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn21863(m, c, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208387
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn22911(m, 83490080)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208388
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	n = float32(0)
	Fn22236(m, h, 0, float32(-0.3), n, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208389
	k = Fn22237(m, h, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 208390
	Fn21864(m, c, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 208391
	Fn21864(m, c, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return c
	}
a:
	return 0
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
}
func Fn23508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, h, q, e, i, j, r, s, t, u, v, c, w int32
	var x, y, z, d, A, B, C, k, D, f, E, F, G, H, I, J int32
	var l, K, g, L, N, O, P int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34669
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	h = *(*int32)(unsafe.Add(a, _consts[153]))
	if h&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = h | 1
	Fn23481(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34670
	if l2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if e <= 0 {
		goto d
	}
	i = (l2 + 15) & -4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if base.B2i32(uint32(t+-2495) < 2) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34672
	u = Fn25510(m, 82571160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = Fn22907(m, u, e+-1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34673
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1608(m, l2, 1, c, 0, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34674
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z <= 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34676
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-2495) < 2 {
		f = d
		goto f
	}
	k = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	f = k
f:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = base.I32_div_s(f-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	J = *(*int32)(unsafe.Add(a, _consts[156]))
	m.G0 = b + 32
	return J
a:
	return 0
g:
	Fn22925(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34677
	l = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	K = *(*int32)(unsafe.Add(a, _consts[155]))
	g = Fn24163(m, l, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 34679
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn23699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, u, v, w, x, f, c, l, y, z int32
	var g, A, B, h, i, C, D, j, n, E, d, F, G, H, I, k int32
	var J, K, L, N, O, e, P, Q int32
	_, _ = H, K
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if r == o {
		e = l1
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 24556
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24557
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	s = *(*int32)(unsafe.Add(a, _consts[157]))
	t = Fn1952(m, l1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24558
	v = *(*int32)(unsafe.Add(a, _consts[157]))
	w = Fn2169(m, l1, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		e = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24560
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	c = 0
	l = f
e:
	y = Fn1709(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24562
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	A = Fn1702(m, g, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 95 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24560
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		c = c + 1
		l = h
		goto e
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
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	m.G0 = b + 32
	return e
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24564
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	C = Fn1709(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == c {
		e = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24566
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	n = Fn1703(m, j, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24567
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	d = Fn22911(m, 82569200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24568
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1584(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24569
	H = Fn1586(m, d, 95)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24570
	k = Fn1572(m, d, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24572
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto b
	}
	K = Fn1572(m, k, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 24573
	N = Fn1573(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
	goto c
}
func Fn24333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, v, w, x, e, y, d, f, g, z, j int32
	var k, A, B, c, C, D, l, E, F, G, H, h, n, i, I, J int32
	var K, o, L, N, O int32
	var p int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 132830453563396
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = Fn24332(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30928
	if l0 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 30929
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
	Fn22930(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return o
c:
	K = *(*int32)(unsafe.Add(a, _consts[158]))
	o = K
	goto d
a:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-2551) < 4294967294 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30929
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	d = l0
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30931
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	g = Fn24626(m, f, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30932
	if l2 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30933
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = Fn25510(m, 82571160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = Fn22907(m, A, k+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30934
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= 0 {
		goto f
	}
	l = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30935
	Fn1608(m, l2, l, c, 1, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30936
	if h == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30938
	i = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto b
	}
	I = Fn23919(m, i, g, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = I
	goto d
g:
	e = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30929
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	d = e
	goto h
}
func Fn24456(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, u, v, w, x, y, z, A, h, i int32
	var B, c, C, D, E, d, F, e, G, j, H, I, k, J, f, K int32
	var l, L, N, O, P, Q, g, R, S int32
	var n int64
	_ = H
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if l0 == o {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 738 {
		g = l0
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if w&-2 == 750 {
		g = l0
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if uint32(z+-2153) < 2 {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30759
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	h = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = Fn24180(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30760
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30761
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30762
	E = *(*int32)(unsafe.Add(a, _consts[159]))
	d = Fn1572(m, c, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30764
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	e = Fn1572(m, d, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30766
	if e == j {
		goto c
	}
	H = Fn1586(m, e, 39)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30767
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	k = Fn1573(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30768
	f = Fn24163(m, h, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30770
	if f == l {
		goto c
	}
	Fn22925(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return g
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 30772
	N = Fn24357(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn2054(m, N)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		g = P
		goto b
	}
a:
	return 0
}
func Fn25381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, f, H, b, g, w, x, c, y, d, I, J, K, L, z, A int32
	var N, O, P int64
	var e, h, B, i, C, j, k, l, D, n, o, E, p, q, r, F float32
	var s, t, G, u, Q float32
	v = l3 * 20
	f = Fn84(m, v+88, 4)
	a = m.M
	if f == 0 {
		H = 0
		*(*int32)(unsafe.Add(a, _consts[160])) = 48
		b = H
	} else {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(v+72)<<5 | 4
		b = f + 16
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967297
	if l4 == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4575657221408423936
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1065353216
	} else {
		g = b + 16
		N = *(*int64)(unsafe.Add(a, uint32(l4)+16))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = N
		O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
		P = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(g))) = P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	w = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if l3 < 1 {
	} else {
		x = w
		c = 0
		y = l3
		e = float32(0)
		for {
			d = l2 + c
			h = *(*float32)(unsafe.Add(a, uint32(d)))
			if base.F32_lt(h, float32(0)) != 0 {
				if base.F32_gt(e, float32(0)) != 0 {
					j = e
				} else {
					j = float32(0)
				}
			} else {
				B = float32(1)
				if base.F32_gt(h, B) != 0 {
					i = B
				} else {
					i = h
				}
				if base.F32_gt(e, i) != 0 {
					C = e
				} else {
					C = i
				}
				j = C
			}
			*(*float32)(unsafe.Add(a, uint32(x+c))) = j
			k = float32(0)
			l = *(*float32)(unsafe.Add(a, uint32(d+4)))
			if base.F32_lt(l, k) != 0 {
				n = k
			} else {
				D = float32(1)
				if base.F32_gt(l, D) != 0 {
					n = D
				} else {
					n = l
				}
			}
			I = *(*int32)(unsafe.Add(a, uint32(b)+40))
			*(*float32)(unsafe.Add(a, uint32(I+c+4))) = n
			o = *(*float32)(unsafe.Add(a, uint32(d+8)))
			if base.F32_lt(o, float32(0)) != 0 {
				p = k
			} else {
				E = float32(1)
				if base.F32_gt(o, E) != 0 {
					p = E
				} else {
					p = o
				}
			}
			J = *(*int32)(unsafe.Add(a, uint32(b)+40))
			*(*float32)(unsafe.Add(a, uint32(J+c+8))) = p
			q = float32(0)
			r = *(*float32)(unsafe.Add(a, uint32(d+12)))
			if base.F32_lt(r, q) != 0 {
				s = q
			} else {
				F = float32(1)
				if base.F32_gt(r, F) != 0 {
					s = F
				} else {
					s = r
				}
			}
			K = *(*int32)(unsafe.Add(a, uint32(b)+40))
			*(*float32)(unsafe.Add(a, uint32(K+c+12))) = s
			t = *(*float32)(unsafe.Add(a, uint32(d+16)))
			if base.F32_lt(t, float32(0)) != 0 {
				u = q
			} else {
				G = float32(1)
				if base.F32_gt(t, G) != 0 {
					u = G
				} else {
					u = t
				}
			}
			L = *(*int32)(unsafe.Add(a, uint32(b)+40))
			*(*float32)(unsafe.Add(a, uint32(L+c+16))) = u
			z = *(*int32)(unsafe.Add(a, uint32(b)+40))
			Q = *(*float32)(unsafe.Add(a, uint32(z+c)))
			A = y + -1
			if A != 0 {
				x = z
				c = c + 20
				y = A
				e = Q
				continue
			}
			break
			break
		}
	}
	return b
}
func Fn25469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, A, k, l, B, n, C, D, b, p, c, q, d, f, E, F int32
	var G, g, H, I, r, h, s, o, t, J, u, v, K, L, i, N int32
	var w, x, O, y, P, Q, R, S, j, e, T int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161])))
	if 15 < z {
		goto f
	}
	Fn25470(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	k = 68805531
	l = Fn25476(m, l0, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 15 < uint32(l) {
		e = k
		goto b
	}
	n = 0
	base.MemoryFill(m, l1, n, int32(128))
	if l == n {
		b = n
		goto g
	}
	C = Fn25478(m, l0, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = C
g:
	p = l0 + l5*72
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	if c^b < 0 {
		goto d
	}
	if c&b < 0 {
		goto h
	}
	q = base.B2i32(b^2147483647 < c)
i:
	if q == 0 {
		goto d
	}
	e = 68805801
b:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[163])) = e
	return T
a:
	return 0
d:
	d = c + b
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162]))) = d
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l6))))
	if f == 0 {
		goto c
	}
	if -1 < d {
		goto j
	}
	E = base.I32_div_u_s(int32(32768), f)
	if 0-E <= d {
		goto c
	}
k:
	e = 68805772
	goto b
h:
	q = base.B2i32(c < -2147483648-b)
	goto i
c:
	G = f * d
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(G)
	g = 1
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161])))
	if 15 < H {
		goto m
	}
	Fn25470(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[164])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l4+int32(uint32(r)>>22)&1022))))
	if h == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161])))
	o = h & 15
	if s < o {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = s - o
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[164]))) = r << (uint(o) % 32)
	t = int32(uint32(h)>>4)&15 + g
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[165]))))
	u = 1
	v = J << (uint(u) % 32)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l6+v))))
	L = K * int32(uint32(base.I32_extend16_s(h))>>8)
	*(*uint16)(unsafe.Add(a, uint32(l1+v))) = uint16(L)
	j = t + u
e:
	if j < 64 {
		g = j
		goto l
	}
o:
	return 1
j:
	F = base.I32_div_u_s(int32(32767), f)
	if uint32(F) < uint32(d) {
		goto k
	}
	goto c
n:
	i = Fn25476(m, l0, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i < 0 {
		e = k
		goto b
	}
	w = i & 15
	if w != 0 {
		goto p
	}
	if i != 240 {
		goto o
	}
	j = g + 16
	goto e
p:
	x = int32(uint32(i)>>4) + g
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[165]))))
	y = O << 1
	P = Fn25478(m, l0, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l6+y))))
	S = P * R
	*(*uint16)(unsafe.Add(a, uint32(l1+y))) = uint16(S)
	j = x + 1
	goto e
}
func Fn25535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	if l2 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	}
	if l3 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	}
	if l4 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	}
	if l5 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 82483420
	}
	return
}
